package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

// LogoutDeps groups the dependencies for LogoutUsecase.
type LogoutDeps struct {
	Tx             trx.Manager
	Audit          audit.Recorder
	Sessions       domain.SessionRepository
	Invalidator    domain.AccessInvalidator
	Log            *zap.Logger
	SessionIdleTTL time.Duration
	GracePeriod    time.Duration
	Now            func() time.Time
}

// LogoutUsecase revokes the current session identified by the refresh cookie (ORG-T-07).
type LogoutUsecase struct {
	deps LogoutDeps
}

// NewLogoutUsecase constructs a LogoutUsecase.
func NewLogoutUsecase(deps LogoutDeps) *LogoutUsecase {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	if deps.GracePeriod <= 0 {
		deps.GracePeriod = DefaultGracePeriod
	}
	if deps.Invalidator == nil {
		deps.Invalidator = domain.NoopAccessInvalidator{}
	}
	if deps.Log == nil {
		deps.Log = zap.NewNop()
	}
	return &LogoutUsecase{deps: deps}
}

// Logout revokes the session named in refreshToken. Missing or already-invalid sessions are no-ops.
func (u *LogoutUsecase) Logout(ctx context.Context, refreshToken string) error {
	sessionID, secret, ok := parseRefreshToken(refreshToken)
	if !ok {
		return nil
	}

	now := u.deps.Now()
	secretHash := hashSecret(secret)

	var (
		revoked   bool
		companyID string
		userID    string
	)

	err := u.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		sess, err := u.deps.Sessions.GetByIDForUpdate(txCtx, sessionID)
		if errors.Is(err, domain.ErrSessionNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("auth: lock session for logout: %w", err)
		}

		if !sess.IsActive(now, u.deps.SessionIdleTTL) {
			return nil
		}

		reason := domain.RevokeReasonTokenReuse
		action := "org.auth.token_reuse"
		if constantTimeEqualHex(secretHash, sess.RefreshTokenHash) || isWithinGrace(sess, secretHash, now, u.deps.GracePeriod) {
			reason = domain.RevokeReasonLogout
			action = "org.auth.logout"
		}

		sess.RevokedAt = &now
		sess.RevokedReason = &reason
		if err := u.deps.Sessions.Update(txCtx, sess); err != nil {
			return fmt.Errorf("auth: update session on logout: %w", err)
		}

		scopedCtx := contextutil.WithScope(txCtx, contextutil.Scope{
			CompanyID: sess.CompanyID,
			UserID:    sess.UserID,
		})
		if err := u.deps.Audit.Record(scopedCtx, audit.Entry{
			Action:     action,
			EntityType: "org.session",
			EntityID:   sess.ID,
			Reason:     reason,
		}); err != nil {
			return fmt.Errorf("auth: record logout audit: %w", err)
		}

		revoked = true
		companyID = sess.CompanyID
		userID = sess.UserID
		return nil
	})
	if err != nil {
		return err
	}

	if revoked {
		u.deps.Invalidator.InvalidateUser(companyID, userID)
	}
	return nil
}
