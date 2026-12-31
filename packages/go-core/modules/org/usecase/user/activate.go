package user

import (
	"context"
	"fmt"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

// ActivateDeps groups the dependencies for ActivateUsecase.
type ActivateDeps struct {
	Tx             trx.Manager
	Audit          audit.Recorder
	Users          domain.UserRepository
	Roles          domain.RoleRepository
	UserRoles      domain.UserRoleRepository
	Sessions       domain.SessionRepository
	Invalidator    domain.AccessInvalidator
	SessionIdleTTL time.Duration
	Now            func() time.Time
}

// ActivateUsecase reactivates an inactive user.
type ActivateUsecase struct {
	deps ActivateDeps
}

// NewActivateUsecase constructs an ActivateUsecase.
func NewActivateUsecase(deps ActivateDeps) *ActivateUsecase {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	if deps.Invalidator == nil {
		deps.Invalidator = domain.NoopAccessInvalidator{}
	}
	return &ActivateUsecase{deps: deps}
}

// Activate marks user id active within companyID (OWNER_ONLY for owner targets).
func (u *ActivateUsecase) Activate(ctx context.Context, companyID, actorID string, actorIsOwner bool, id string) (UserDetail, error) {
	now := u.deps.Now()
	var detail UserDetail

	err := u.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		if u.deps.Roles != nil {
			if err := lockOwnerRole(txCtx, u.deps.Roles, companyID); err != nil {
				return err
			}
		}

		usr, err := u.deps.Users.GetByID(txCtx, companyID, id)
		if err != nil {
			return err
		}

		roles, err := u.deps.UserRoles.ListByUser(txCtx, companyID, id)
		if err != nil {
			return fmt.Errorf("user: load roles for activate: %w", err)
		}
		if roles == nil {
			roles = []domain.Role{}
		}

		if hasOwnerRole(roles) && !actorIsOwner {
			return domain.ErrOwnerOnly
		}

		if usr.Status != domain.UserStatusActive {
			beforeStatus := usr.Status
			usr.Status = domain.UserStatusActive
			usr.UpdatedAt = now
			usr.UpdatedBy = &actorID

			if err := u.deps.Users.Update(txCtx, usr); err != nil {
				return err
			}

			scopedCtx := contextutil.WithScope(txCtx, contextutil.Scope{
				CompanyID: companyID,
				UserID:    actorID,
			})
			if err := u.deps.Audit.Record(scopedCtx, audit.Entry{
				Action:     "org.user.activate",
				EntityType: "org.user",
				EntityID:   usr.ID,
				Before:     map[string]any{"status": beforeStatus},
				After:      map[string]any{"status": domain.UserStatusActive},
			}); err != nil {
				return fmt.Errorf("user: record activate audit: %w", err)
			}
			usr.Version++
		}

		activeSessions, err := u.deps.Sessions.ListActiveByUser(txCtx, companyID, usr.ID, now, u.deps.SessionIdleTTL)
		if err != nil {
			return fmt.Errorf("user: count active sessions: %w", err)
		}

		detail = UserDetail{
			User:               usr,
			Roles:              roles,
			ActiveSessionCount: len(activeSessions),
		}
		return nil
	})
	if err != nil {
		return UserDetail{}, err
	}

	u.deps.Invalidator.InvalidateUser(companyID, id)
	return detail, nil
}
