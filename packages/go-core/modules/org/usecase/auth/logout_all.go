package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

// LogoutAllDeps groups the dependencies for LogoutAllUsecase.
type LogoutAllDeps struct {
	Tx          trx.Manager
	Audit       audit.Recorder
	Sessions    domain.SessionRepository
	Invalidator domain.AccessInvalidator
	Now         func() time.Time
}

// LogoutAllUsecase revokes every session belonging to the caller, including the current one.
type LogoutAllUsecase struct {
	deps LogoutAllDeps
}

// NewLogoutAllUsecase constructs a LogoutAllUsecase.
func NewLogoutAllUsecase(deps LogoutAllDeps) *LogoutAllUsecase {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	if deps.Invalidator == nil {
		deps.Invalidator = domain.NoopAccessInvalidator{}
	}
	return &LogoutAllUsecase{deps: deps}
}

// LogoutAll revokes all active sessions for userID and invalidates the access cache after commit.
func (u *LogoutAllUsecase) LogoutAll(ctx context.Context, companyID, userID, currentSessionID string) error {
	now := u.deps.Now()

	err := u.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		if err := u.deps.Sessions.RevokeByUser(txCtx, companyID, userID, domain.RevokeReasonLogoutAll, now, ""); err != nil {
			return fmt.Errorf("auth: revoke all sessions: %w", err)
		}

		scopedCtx := contextutil.WithScope(txCtx, contextutil.Scope{
			CompanyID: companyID,
			UserID:    userID,
		})
		if err := u.deps.Audit.Record(scopedCtx, audit.Entry{
			Action:     "org.auth.logout_all",
			EntityType: "org.session",
			EntityID:   currentSessionID,
			Reason:     domain.RevokeReasonLogoutAll,
		}); err != nil {
			return fmt.Errorf("auth: record logout_all audit: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	u.deps.Invalidator.InvalidateUser(companyID, userID)
	return nil
}
