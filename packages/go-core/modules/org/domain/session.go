package domain

import (
	"context"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
)

const (
	RevokeReasonLogout            = "logout"
	RevokeReasonLogoutAll         = "logout_all"
	RevokeReasonRevokedByUser     = "revoked_by_user"
	RevokeReasonPasswordChanged   = "password_changed"
	RevokeReasonPasswordReset     = "password_reset"
	RevokeReasonUserDeactivated   = "user_deactivated"
	RevokeReasonIdentifierChanged = "identifier_changed"
	RevokeReasonTokenReuse        = "token_reuse"
)

// Session represents an active or revoked web application refresh session.
type Session struct {
	ID                string
	CompanyID         string
	UserID            string
	RefreshTokenHash  string
	PreviousTokenHash *string
	RotatedAt         *time.Time
	UserAgent         *string
	IP                *string
	CreatedAt         time.Time
	LastUsedAt        time.Time
	ExpiresAt         time.Time
	RevokedAt         *time.Time
	RevokedReason     *string
}

// NewSession constructs a new web Session with a generated UUID v7.
func NewSession(companyID, userID, refreshTokenHash string, userAgent, ip *string, now, expiresAt time.Time) Session {
	return Session{
		ID:               idgen.New(),
		CompanyID:        companyID,
		UserID:           userID,
		RefreshTokenHash: refreshTokenHash,
		UserAgent:        userAgent,
		IP:               ip,
		CreatedAt:        now,
		LastUsedAt:       now,
		ExpiresAt:        expiresAt,
	}
}

// IsActive reports whether the session is not revoked, not expired, and within idleTTL.
func (s Session) IsActive(now time.Time, idleTTL time.Duration) bool {
	if s.RevokedAt != nil {
		return false
	}
	if !s.ExpiresAt.After(now) {
		return false
	}
	return s.LastUsedAt.Add(idleTTL).After(now)
}

// SessionRepository manages persistence for org.sessions.
type SessionRepository interface {
	GetByID(ctx context.Context, companyID, id string) (Session, error)
	GetByIDForUpdate(ctx context.Context, id string) (Session, error)
	ListActiveByUser(ctx context.Context, companyID, userID string, now time.Time, idleTTL time.Duration) ([]Session, error)
	Create(ctx context.Context, s Session) error
	Update(ctx context.Context, s Session) error
	RevokeByUser(ctx context.Context, companyID, userID, reason string, at time.Time, exceptSessionID string) error
}
