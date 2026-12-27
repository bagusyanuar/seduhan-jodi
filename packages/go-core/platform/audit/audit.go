// Package audit records immutable audit trail entries for sensitive actions.
package audit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
)

var (
	// ErrNoCompany is returned when the caller context has no company scope.
	ErrNoCompany = errors.New("audit: company scope missing from context")
	// ErrInvalidEntry is returned when required entry fields are missing.
	ErrInvalidEntry = errors.New("audit: invalid entry")
)

// Entry describes an auditable action on a single entity.
// Scope, actor, approver, and request correlation fields are read from context.
type Entry struct {
	Action     string
	EntityType string
	EntityID   string
	Before     any
	After      any
	Reason     string
}

// Recorder persists audit entries in the caller's active transaction when present.
type Recorder interface {
	Record(ctx context.Context, e Entry) error
}

type gormRecorder struct {
	db *gorm.DB
}

// NewRecorder returns a GORM-backed audit Recorder.
func NewRecorder(db *gorm.DB) Recorder {
	return &gormRecorder{db: db}
}

type auditLogRow struct {
	ID         string    `gorm:"column:id;type:uuid;primaryKey"`
	CompanyID  string    `gorm:"column:company_id;type:uuid;not null"`
	OutletID   *string   `gorm:"column:outlet_id;type:uuid"`
	ActorID    *string   `gorm:"column:actor_id;type:uuid"`
	ApproverID *string   `gorm:"column:approver_id;type:uuid"`
	Action     string    `gorm:"column:action;type:varchar(150);not null"`
	EntityType string    `gorm:"column:entity_type;type:varchar(100);not null"`
	EntityID   string    `gorm:"column:entity_id;type:uuid;not null"`
	Before     *string   `gorm:"column:before;type:jsonb"`
	After      *string   `gorm:"column:after;type:jsonb"`
	Reason     *string   `gorm:"column:reason;type:text"`
	RequestID  *string   `gorm:"column:request_id;type:varchar(100)"`
	CreatedAt  time.Time `gorm:"column:created_at;type:timestamptz;autoCreateTime"`
}

func (auditLogRow) TableName() string {
	return "platform.audit_logs"
}

func (r *gormRecorder) Record(ctx context.Context, e Entry) error {
	scope := contextutil.ScopeFrom(ctx)
	if scope.CompanyID == "" {
		return ErrNoCompany
	}
	if strings.TrimSpace(e.Action) == "" || strings.TrimSpace(e.EntityType) == "" {
		return ErrInvalidEntry
	}
	entityID, err := idgen.Parse(e.EntityID)
	if err != nil {
		return ErrInvalidEntry
	}

	beforeJSON, err := marshalOptionalJSON(e.Before)
	if err != nil {
		return fmt.Errorf("audit: marshal before: %w", err)
	}
	afterJSON, err := marshalOptionalJSON(e.After)
	if err != nil {
		return fmt.Errorf("audit: marshal after: %w", err)
	}

	row := auditLogRow{
		ID:         idgen.New(),
		CompanyID:  scope.CompanyID,
		OutletID:   optionalString(scope.OutletID),
		ActorID:    optionalString(scope.UserID),
		ApproverID: optionalString(contextutil.SupervisorID(ctx)),
		Action:     e.Action,
		EntityType: e.EntityType,
		EntityID:   entityID,
		Before:     beforeJSON,
		After:      afterJSON,
		Reason:     optionalString(e.Reason),
		RequestID:  optionalString(contextutil.RequestID(ctx)),
	}

	if err := trx.GetDB(ctx, r.db).Create(&row).Error; err != nil {
		return fmt.Errorf("audit: record: %w", err)
	}
	return nil
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	v := s
	return &v
}

func marshalOptionalJSON(v any) (*string, error) {
	if v == nil {
		return nil, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	s := string(b)
	if s == "null" {
		return nil, nil
	}
	return &s, nil
}
