// Package outbox provides transactional outbox types and publishing (docs/architecture/platform.md section 5).
package outbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
)

var (
	// ErrNoTransaction is returned when Publish is called outside an active pkg/trx transaction.
	ErrNoTransaction = errors.New("outbox: publish requires an active transaction")

	// ErrInvalidEvent is returned when an Event is missing required fields or has invalid JSON payload.
	ErrInvalidEvent = errors.New("outbox: invalid event")
)

// Event represents a domain event to be persisted in platform.outbox.
type Event struct {
	ID            string          // UUID v7; populated by NewEvent
	Type          string          // e.g. "sales.order_paid"
	Version       int             // payload schema version (>= 1)
	CompanyID     string          // tenant company UUID
	OutletID      string          // optional outlet UUID
	AggregateType string          // e.g. "procurement.goods_receipt"
	AggregateID   string          // aggregate UUID
	OccurredAt    time.Time       // business occurrence timestamp
	Payload       json.RawMessage // JSON-encoded event data
}

// NewEvent constructs an Event with a new UUID v7 ID and JSON-marshaled payload.
func NewEvent(
	eventType string,
	version int,
	companyID, aggregateType, aggregateID string,
	occurredAt time.Time,
	data any,
) (Event, error) {
	payload, err := json.Marshal(data)
	if err != nil {
		return Event{}, fmt.Errorf("outbox: marshal payload: %w", err)
	}

	return Event{
		ID:            idgen.New(),
		Type:          eventType,
		Version:       version,
		CompanyID:     companyID,
		AggregateType: aggregateType,
		AggregateID:   aggregateID,
		OccurredAt:    occurredAt.UTC(),
		Payload:       payload,
	}, nil
}

func validateEvent(e Event) error {
	switch {
	case strings.TrimSpace(e.ID) == "":
		return fmt.Errorf("%w: ID is required", ErrInvalidEvent)
	case strings.TrimSpace(e.Type) == "":
		return fmt.Errorf("%w: Type is required", ErrInvalidEvent)
	case e.Version < 1:
		return fmt.Errorf("%w: Version must be at least 1", ErrInvalidEvent)
	case strings.TrimSpace(e.CompanyID) == "":
		return fmt.Errorf("%w: CompanyID is required", ErrInvalidEvent)
	case strings.TrimSpace(e.AggregateType) == "":
		return fmt.Errorf("%w: AggregateType is required", ErrInvalidEvent)
	case strings.TrimSpace(e.AggregateID) == "":
		return fmt.Errorf("%w: AggregateID is required", ErrInvalidEvent)
	case e.OccurredAt.IsZero():
		return fmt.Errorf("%w: OccurredAt is required", ErrInvalidEvent)
	case !json.Valid(e.Payload):
		return fmt.Errorf("%w: Payload must be valid JSON", ErrInvalidEvent)
	default:
		return nil
	}
}
