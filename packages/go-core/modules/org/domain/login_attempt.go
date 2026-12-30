package domain

import (
	"context"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
)

const (
	FailureReasonUnknownIdentifier = "unknown_identifier"
	FailureReasonWrongPassword     = "wrong_password"
	FailureReasonInactive          = "inactive"
	FailureReasonLocked            = "locked"
)

// LoginAttempt records a single login attempt for security audit and history.
type LoginAttempt struct {
	ID            string
	CompanyID     string
	Identifier    string
	UserID        *string
	Succeeded     bool
	FailureReason *string
	IP            *string
	UserAgent     *string
	CreatedAt     time.Time
}

// NewLoginAttempt constructs a LoginAttempt with a generated UUID v7.
func NewLoginAttempt(companyID, identifier string, userID *string, succeeded bool, failureReason, ip, userAgent *string, now time.Time) LoginAttempt {
	return LoginAttempt{
		ID:            idgen.New(),
		CompanyID:     companyID,
		Identifier:    NormalizeIdentifier(identifier),
		UserID:        userID,
		Succeeded:     succeeded,
		FailureReason: failureReason,
		IP:            ip,
		UserAgent:     userAgent,
		CreatedAt:     now,
	}
}

// LoginAttemptFilter filters login attempt history queries.
type LoginAttemptFilter struct {
	UserID    *string
	Succeeded *bool
	From      *time.Time
	To        *time.Time
}

// LoginAttemptRepository manages persistence for org.login_attempts.
type LoginAttemptRepository interface {
	Create(ctx context.Context, a LoginAttempt) error
	List(ctx context.Context, companyID string, filter LoginAttemptFilter, params ListParams) ([]LoginAttempt, int64, error)
}
