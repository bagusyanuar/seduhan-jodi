package eventbus

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
)

type relayOutboxRow struct {
	ID          string    `gorm:"column:id"`
	EventType   string    `gorm:"column:event_type"`
	AggregateID string    `gorm:"column:aggregate_id"`
	CreatedAt   time.Time `gorm:"column:created_at"`
}

func (b *Bus) relayLoop(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}

		fullBatch, err := b.relayBatch(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			b.log.Error("eventbus: relay round failed", zap.Error(err))
			if !sleepWithContext(ctx, b.cfg.PollInterval) {
				return
			}
			continue
		}

		if fullBatch {
			continue
		}

		if !sleepWithContext(ctx, b.cfg.PollInterval) {
			return
		}
	}
}

func (b *Bus) relayBatch(ctx context.Context) (bool, error) {
	if ctx.Err() != nil {
		return false, nil
	}

	batchSize := b.cfg.BatchSize
	if batchSize <= 0 {
		batchSize = 100
	}

	var fullBatch bool
	err := b.tx.Execute(context.WithoutCancel(ctx), func(txCtx context.Context) error {
		txDB := trx.GetDB(txCtx, b.db)

		var locked bool
		if err := txDB.Raw("SELECT pg_try_advisory_xact_lock(hashtext('platform.outbox_relay'))").Scan(&locked).Error; err != nil {
			return fmt.Errorf("eventbus: relay advisory lock: %w", err)
		}
		if !locked {
			return nil
		}

		var rows []relayOutboxRow
		if err := txDB.Raw(
			`SELECT id, event_type, aggregate_id, created_at
			 FROM platform.outbox
			 WHERE published_at IS NULL
			 ORDER BY created_at, id
			 LIMIT ?
			 FOR UPDATE SKIP LOCKED`,
			batchSize,
		).Scan(&rows).Error; err != nil {
			return fmt.Errorf("eventbus: relay select outbox: %w", err)
		}
		if len(rows) == 0 {
			return nil
		}

		type pendingDelivery struct {
			eventID        string
			consumer       string
			aggregateID    string
			eventCreatedAt time.Time
		}

		var deliveries []pendingDelivery
		publishedIDs := make([]string, 0, len(rows))
		for _, r := range rows {
			publishedIDs = append(publishedIDs, r.ID)
			for _, consumer := range b.consumersFor(r.EventType) {
				deliveries = append(deliveries, pendingDelivery{
					eventID:        r.ID,
					consumer:       consumer,
					aggregateID:    r.AggregateID,
					eventCreatedAt: r.CreatedAt,
				})
			}
		}

		if len(deliveries) > 0 {
			const chunkSize = 500
			for start := 0; start < len(deliveries); start += chunkSize {
				end := start + chunkSize
				if end > len(deliveries) {
					end = len(deliveries)
				}
				chunk := deliveries[start:end]

				placeholders := make([]string, 0, len(chunk))
				args := make([]any, 0, len(chunk)*4)
				for _, d := range chunk {
					placeholders = append(placeholders, "(?, ?, ?, ?, 'pending', 0, now(), now())")
					args = append(args, d.eventID, d.consumer, d.aggregateID, d.eventCreatedAt)
				}

				query := fmt.Sprintf(
					`INSERT INTO platform.event_deliveries
					 (event_id, consumer, aggregate_id, event_created_at, status, attempts, next_attempt_at, updated_at)
					 VALUES %s
					 ON CONFLICT (event_id, consumer) DO NOTHING`,
					strings.Join(placeholders, ", "),
				)
				if err := txDB.Exec(query, args...).Error; err != nil {
					return fmt.Errorf("eventbus: relay insert deliveries: %w", err)
				}
			}
		}

		if err := txDB.Exec("UPDATE platform.outbox SET published_at = now() WHERE id IN ?", publishedIDs).Error; err != nil {
			return fmt.Errorf("eventbus: relay mark published: %w", err)
		}

		fullBatch = len(rows) == batchSize
		return nil
	})
	if err != nil {
		return false, err
	}
	return fullBatch, nil
}
