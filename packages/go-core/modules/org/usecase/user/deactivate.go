package user

import (
	"context"
	"fmt"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/outbox"
)

// DeactivateDeps groups the dependencies for DeactivateUsecase.
type DeactivateDeps struct {
	Tx          trx.Manager
	Audit       audit.Recorder
	Outbox      outbox.Publisher
	Users       domain.UserRepository
	Roles       domain.RoleRepository
	UserRoles   domain.UserRoleRepository
	Sessions    domain.SessionRepository
	Invalidator domain.AccessInvalidator
	Now         func() time.Time
}

// DeactivateUsecase deactivates a user, revokes all sessions, and publishes org.user_deactivated.
type DeactivateUsecase struct {
	deps DeactivateDeps
}

// NewDeactivateUsecase constructs a DeactivateUsecase.
func NewDeactivateUsecase(deps DeactivateDeps) *DeactivateUsecase {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	if deps.Invalidator == nil {
		deps.Invalidator = domain.NoopAccessInvalidator{}
	}
	return &DeactivateUsecase{deps: deps}
}

// Deactivate marks user id inactive, revokes all sessions, and emits org.user_deactivated
// in the same transaction under the ORG-C-01 lock.
func (u *DeactivateUsecase) Deactivate(ctx context.Context, companyID, actorID string, actorIsOwner bool, id string) (UserDetail, error) {
	if id == actorID {
		return UserDetail{}, domain.ErrCannotDeactivateSelf
	}

	now := u.deps.Now()
	var detail UserDetail

	err := u.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		if err := lockOwnerRole(txCtx, u.deps.Roles, companyID); err != nil {
			return err
		}

		usr, err := u.deps.Users.GetByID(txCtx, companyID, id)
		if err != nil {
			return err
		}

		roles, err := u.deps.UserRoles.ListByUser(txCtx, companyID, id)
		if err != nil {
			return fmt.Errorf("user: load roles for deactivate: %w", err)
		}
		if roles == nil {
			roles = []domain.Role{}
		}

		isOwner := hasOwnerRole(roles)
		if isOwner && !actorIsOwner {
			return domain.ErrOwnerOnly
		}

		if isOwner && usr.Status == domain.UserStatusActive {
			owners, err := u.deps.UserRoles.CountActiveOwners(txCtx, companyID)
			if err != nil {
				return fmt.Errorf("user: count active owners: %w", err)
			}
			if owners <= 1 {
				return domain.ErrLastOwner
			}
		}

		if usr.Status != domain.UserStatusInactive {
			beforeStatus := usr.Status
			usr.Status = domain.UserStatusInactive
			usr.UpdatedAt = now
			usr.UpdatedBy = &actorID

			if err := u.deps.Users.Update(txCtx, usr); err != nil {
				return err
			}

			if err := u.deps.Sessions.RevokeByUser(txCtx, companyID, usr.ID, domain.RevokeReasonUserDeactivated, now, ""); err != nil {
				return fmt.Errorf("user: revoke sessions on deactivate: %w", err)
			}

			ev, err := outbox.NewEvent(
				domain.EventUserDeactivated,
				1,
				companyID,
				"org.user",
				usr.ID,
				now,
				domain.UserDeactivatedPayload{
					UserID:        usr.ID,
					DeactivatedBy: actorID,
					DeactivatedAt: now,
				},
			)
			if err != nil {
				return fmt.Errorf("user: build deactivated event: %w", err)
			}
			if err := u.deps.Outbox.Publish(txCtx, ev); err != nil {
				return fmt.Errorf("user: publish deactivated event: %w", err)
			}

			scopedCtx := contextutil.WithScope(txCtx, contextutil.Scope{
				CompanyID: companyID,
				UserID:    actorID,
			})
			if err := u.deps.Audit.Record(scopedCtx, audit.Entry{
				Action:     "org.user.deactivate",
				EntityType: "org.user",
				EntityID:   usr.ID,
				Before:     map[string]any{"status": beforeStatus},
				After:      map[string]any{"status": domain.UserStatusInactive},
			}); err != nil {
				return fmt.Errorf("user: record deactivate audit: %w", err)
			}
			usr.Version++
		}

		detail = UserDetail{
			User:               usr,
			Roles:              roles,
			ActiveSessionCount: 0,
		}
		return nil
	})
	if err != nil {
		return UserDetail{}, err
	}

	u.deps.Invalidator.InvalidateUser(companyID, id)
	return detail, nil
}
