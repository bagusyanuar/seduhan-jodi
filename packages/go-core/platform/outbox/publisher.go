package outbox

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
)

// Publisher persists domain events into platform.outbox inside the caller's active transaction.
type Publisher interface {
	// Publish writes events to platform.outbox within the transaction carried by ctx (pkg/trx).
	// Without an active transaction, Publish returns ErrNoTransaction and writes nothing.
	Publish(ctx context.Context, events ...Event) error
}

type gormPublisher struct {
	db *gorm.DB
}

// NewPublisher returns a GORM-backed outbox Publisher.
func NewPublisher(db *gorm.DB) Publisher {
	return &gormPublisher{db: db}
}

type outboxRow struct {
	ID            string     `gorm:"column:id;type:uuid;primaryKey"`
	Type          string     `gorm:"column:event_type;type:varchar(100);not null"`
	Version       int        `gorm:"column:version;type:int;not null"`
	CompanyID     string     `gorm:"column:company_id;type:uuid;not null"`
	OutletID      *string    `gorm:"column:outlet_id;type:uuid"`
	AggregateType string     `gorm:"column:aggregate_type;type:varchar(100);not null"`
	AggregateID   string     `gorm:"column:aggregate_id;type:uuid;not null"`
	Payload       string     `gorm:"column:payload;type:jsonb;not null"`
	OccurredAt    time.Time  `gorm:"column:occurred_at;type:timestamptz;not null"`
	CreatedAt     time.Time  `gorm:"column:created_at;type:timestamptz;autoCreateTime"`
	PublishedAt   *time.Time `gorm:"column:published_at;type:timestamptz"`
}

func (outboxRow) TableName() string {
	return "platform.outbox"
}

func (p *gormPublisher) Publish(ctx context.Context, events ...Event) error {
	if len(events) == 0 {
		return nil
	}
	if !trx.InTransaction(ctx) {
		return ErrNoTransaction
	}

	rows := make([]outboxRow, 0, len(events))
	for _, e := range events {
		if err := validateEvent(e); err != nil {
			return err
		}

		var outletID *string
		if e.OutletID != "" {
			v := e.OutletID
			outletID = &v
		}

		rows = append(rows, outboxRow{
			ID:            e.ID,
			Type:          e.Type,
			Version:       e.Version,
			CompanyID:     e.CompanyID,
			OutletID:      outletID,
			AggregateType: e.AggregateType,
			AggregateID:   e.AggregateID,
			Payload:       string(e.Payload),
			OccurredAt:    e.OccurredAt.UTC(),
		})
	}

	const publishChunkSize = 500

	txDB := trx.GetDB(ctx, p.db)
	for start := 0; start < len(rows); start += publishChunkSize {
		end := start + publishChunkSize
		if end > len(rows) {
			end = len(rows)
		}
		chunk := rows[start:end]
		if err := txDB.Create(&chunk).Error; err != nil {
			return fmt.Errorf("outbox: publish: %w", err)
		}
	}
	return nil
}
