package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

// SessionsDeps groups the dependencies for SessionsUsecase.
type SessionsDeps struct {
	Tx             trx.Manager
	Audit          audit.Recorder
	Sessions       domain.SessionRepository
	Invalidator    domain.AccessInvalidator
	SessionIdleTTL time.Duration
	Now            func() time.Time
}

// SessionInfo is the safe view of a session without token hashes.
type SessionInfo struct {
	ID         string
	UserAgent  *string
	IP         *string
	CreatedAt  time.Time
	LastUsedAt time.Time
	ExpiresAt  time.Time
	Current    bool
}

// SessionsUsecase lists and revokes the caller's own active sessions.
type SessionsUsecase struct {
	deps SessionsDeps
}

// NewSessionsUsecase constructs a SessionsUsecase.
func NewSessionsUsecase(deps SessionsDeps) *SessionsUsecase {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	if deps.Invalidator == nil {
		deps.Invalidator = domain.NoopAccessInvalidator{}
	}
	return &SessionsUsecase{deps: deps}
}

// List returns all active sessions for userID, marking currentSessionID as Current.
func (u *SessionsUsecase) List(ctx context.Context, companyID, userID, currentSessionID string) ([]SessionInfo, error) {
	now := u.deps.Now()
	sessions, err := u.deps.Sessions.ListActiveByUser(ctx, companyID, userID, now, u.deps.SessionIdleTTL)
	if err != nil {
		return nil, fmt.Errorf("auth: list own sessions: %w", err)
	}

	out := make([]SessionInfo, 0, len(sessions))
	for _, s := range sessions {
		out = append(out, SessionInfo{
			ID:         s.ID,
			UserAgent:  s.UserAgent,
			IP:         s.IP,
			CreatedAt:  s.CreatedAt,
			LastUsedAt: s.LastUsedAt,
			ExpiresAt:  s.ExpiresAt,
			Current:    s.ID == currentSessionID,
		})
	}
	return out, nil
}

// Revoke revokes a single active session owned by userID in companyID.
// Sessions belonging to another user or company return domain.ErrSessionNotFound.
func (u *SessionsUsecase) Revoke(ctx context.Context, companyID, userID, sessionID string) error {
	parsedID, err := idgen.Parse(sessionID)
	if err != nil {
		return domain.ErrSessionNotFound
	}

	now := u.deps.Now()
	err = u.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		sess, err := u.deps.Sessions.GetByIDForUpdate(txCtx, parsedID)
		if errors.Is(err, domain.ErrSessionNotFound) {
			return domain.ErrSessionNotFound
		}
		if err != nil {
			return fmt.Errorf("auth: lock session for revoke: %w", err)
		}

		if sess.CompanyID != companyID || sess.UserID != userID || !sess.IsActive(now, u.deps.SessionIdleTTL) {
			return domain.ErrSessionNotFound
		}

		reason := domain.RevokeReasonRevokedByUser
		sess.RevokedAt = &now
		sess.RevokedReason = &reason
		if err := u.deps.Sessions.Update(txCtx, sess); err != nil {
			return fmt.Errorf("auth: revoke own session: %w", err)
		}

		scopedCtx := contextutil.WithScope(txCtx, contextutil.Scope{
			CompanyID: companyID,
			UserID:    userID,
		})
		if err := u.deps.Audit.Record(scopedCtx, audit.Entry{
			Action:     "org.session.revoke",
			EntityType: "org.session",
			EntityID:   sess.ID,
			Reason:     reason,
		}); err != nil {
			return fmt.Errorf("auth: record session revoke audit: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	u.deps.Invalidator.InvalidateUser(companyID, userID)
	return nil
}
