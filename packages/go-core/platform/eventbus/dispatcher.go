package eventbus

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/outbox"
)

type claimedDelivery struct {
	EventID        string    `gorm:"column:event_id"`
	Consumer       string    `gorm:"column:consumer"`
	AggregateID    string    `gorm:"column:aggregate_id"`
	EventCreatedAt time.Time `gorm:"column:event_created_at"`
}

type dispatchOutboxRow struct {
	ID            string    `gorm:"column:id"`
	Type          string    `gorm:"column:event_type"`
	Version       int       `gorm:"column:version"`
	CompanyID     string    `gorm:"column:company_id"`
	OutletID      *string   `gorm:"column:outlet_id"`
	AggregateType string    `gorm:"column:aggregate_type"`
	AggregateID   string    `gorm:"column:aggregate_id"`
	Payload       string    `gorm:"column:payload"`
	OccurredAt    time.Time `gorm:"column:occurred_at"`
}

func (b *Bus) dispatcherLoop(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}

		claimed, err := b.dispatchOne(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			b.log.Error("eventbus: dispatch round failed", zap.Error(err))
			if !sleepWithContext(ctx, b.cfg.PollInterval) {
				return
			}
			continue
		}

		if claimed {
			continue
		}

		if !sleepWithContext(ctx, b.cfg.PollInterval) {
			return
		}
	}
}

func (b *Bus) dispatchOne(ctx context.Context) (bool, error) {
	if ctx.Err() != nil {
		return false, nil
	}

	var delivery claimedDelivery
	var wasClaimed bool
	var eventType string

	txErr := b.tx.Execute(context.WithoutCancel(ctx), func(txCtx context.Context) error {
		txDB := trx.GetDB(txCtx, b.db)

		var rows []claimedDelivery
		if err := txDB.Raw(
			`SELECT d.event_id, d.consumer, d.aggregate_id, d.event_created_at
			 FROM platform.event_deliveries d
			 WHERE d.status = 'pending'
			   AND d.next_attempt_at <= now()
			   AND NOT EXISTS (
			       SELECT 1
			       FROM platform.event_deliveries p
			       WHERE p.consumer = d.consumer
			         AND p.aggregate_id = d.aggregate_id
			         AND p.status <> 'done'
			         AND (p.event_created_at, p.event_id) < (d.event_created_at, d.event_id)
			   )
			 ORDER BY d.event_created_at, d.event_id
			 LIMIT 1
			 FOR UPDATE SKIP LOCKED`,
		).Scan(&rows).Error; err != nil {
			return fmt.Errorf("eventbus: claim delivery: %w", err)
		}
		if len(rows) == 0 {
			return nil
		}

		delivery = rows[0]
		wasClaimed = true

		var evRow dispatchOutboxRow
		if err := txDB.Raw(
			`SELECT id, event_type, version, company_id, outlet_id, aggregate_type, aggregate_id, payload, occurred_at
			 FROM platform.outbox
			 WHERE id = ?`,
			delivery.EventID,
		).Take(&evRow).Error; err != nil {
			return fmt.Errorf("eventbus: load outbox event %s: %w", delivery.EventID, err)
		}
		eventType = evRow.Type

		res := txDB.Exec(
			"INSERT INTO platform.processed_events (consumer, event_id) VALUES (?, ?) ON CONFLICT (consumer, event_id) DO NOTHING",
			delivery.Consumer, delivery.EventID,
		)
		if res.Error != nil {
			return fmt.Errorf("eventbus: mark processed: %w", res.Error)
		}

		if res.RowsAffected > 0 {
			h, ok := b.handlerFor(evRow.Type, delivery.Consumer)
			if !ok {
				return fmt.Errorf("eventbus: no handler registered for (%s, %s)", evRow.Type, delivery.Consumer)
			}

			ev := outbox.Event{
				ID:            evRow.ID,
				Type:          evRow.Type,
				Version:       evRow.Version,
				CompanyID:     evRow.CompanyID,
				AggregateType: evRow.AggregateType,
				AggregateID:   evRow.AggregateID,
				OccurredAt:    evRow.OccurredAt,
				Payload:       json.RawMessage(evRow.Payload),
			}
			if evRow.OutletID != nil {
				ev.OutletID = *evRow.OutletID
			}

			if err := callHandlerSafely(txCtx, h, ev); err != nil {
				return err
			}
		}

		if err := txDB.Exec(
			"UPDATE platform.event_deliveries SET status = 'done', updated_at = now() WHERE event_id = ? AND consumer = ?",
			delivery.EventID, delivery.Consumer,
		).Error; err != nil {
			return fmt.Errorf("eventbus: mark delivery done: %w", err)
		}

		return nil
	})

	if txErr != nil {
		if !wasClaimed {
			return false, txErr
		}
		if recErr := b.recordFailure(ctx, delivery, eventType, txErr); recErr != nil {
			return true, recErr
		}
		return true, nil
	}

	return wasClaimed, nil
}

func (b *Bus) recordFailure(ctx context.Context, delivery claimedDelivery, eventType string, cause error) error {
	failCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	maxAttempts := b.cfg.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = 1
	}
	errMsg := cause.Error()

	var newAttempts int
	err := b.tx.Execute(failCtx, func(txCtx context.Context) error {
		txDB := trx.GetDB(txCtx, b.db)
		if err := txDB.Raw(
			`UPDATE platform.event_deliveries
			 SET attempts = attempts + 1, last_error = ?, updated_at = now()
			 WHERE event_id = ? AND consumer = ?
			 RETURNING attempts`,
			errMsg, delivery.EventID, delivery.Consumer,
		).Scan(&newAttempts).Error; err != nil {
			return err
		}

		if newAttempts >= maxAttempts {
			return txDB.Exec(
				`UPDATE platform.event_deliveries
				 SET status = 'dead', updated_at = now()
				 WHERE event_id = ? AND consumer = ?`,
				delivery.EventID, delivery.Consumer,
			).Error
		}

		backoff := backoffDuration(b.cfg.BackoffBase, b.cfg.BackoffMax, newAttempts)
		return txDB.Exec(
			`UPDATE platform.event_deliveries
			 SET next_attempt_at = now() + (? * interval '1 microsecond'), updated_at = now()
			 WHERE event_id = ? AND consumer = ?`,
			backoff.Microseconds(), delivery.EventID, delivery.Consumer,
		).Error
	})
	if err != nil {
		return fmt.Errorf("eventbus: record failure: %w", err)
	}

	if newAttempts >= maxAttempts {
		b.log.Error("eventbus: delivery moved to dead-letter",
			zap.String("event_id", delivery.EventID),
			zap.String("event_type", eventType),
			zap.String("consumer", delivery.Consumer),
			zap.String("last_error", errMsg),
		)
	} else {
		b.log.Warn("eventbus: delivery failed, scheduled retry",
			zap.String("event_id", delivery.EventID),
			zap.String("event_type", eventType),
			zap.String("consumer", delivery.Consumer),
			zap.Int("attempts", newAttempts),
			zap.Error(cause),
		)
	}
	return nil
}

func callHandlerSafely(ctx context.Context, h Handler, e outbox.Event) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("eventbus: handler panicked: %v", r)
		}
	}()
	return h(ctx, e)
}

func backoffDuration(base, maxDur time.Duration, attempts int) time.Duration {
	if base <= 0 {
		return 0
	}
	d := base
	for i := 1; i < attempts; i++ {
		if maxDur > 0 && d >= maxDur {
			return maxDur
		}
		if d > (1<<62)/2 {
			if maxDur > 0 {
				return maxDur
			}
			return d
		}
		d *= 2
	}
	if maxDur > 0 && d > maxDur {
		return maxDur
	}
	return d
}
