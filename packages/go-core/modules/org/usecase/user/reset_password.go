package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/password"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

// ResetPasswordDeps groups the dependencies for ResetPasswordUsecase.
type ResetPasswordDeps struct {
	Tx          trx.Manager
	Audit       audit.Recorder
	Users       domain.UserRepository
	Identities  domain.UserIdentityRepository
	Roles       domain.RoleRepository
	UserRoles   domain.UserRoleRepository
	Sessions    domain.SessionRepository
	Invalidator domain.AccessInvalidator
	Now         func() time.Time
}

// ResetPasswordUsecase resets a user's password to a one-time temporary password,
// sets must_change_password, and revokes all active sessions.
type ResetPasswordUsecase struct {
	deps ResetPasswordDeps
}

// NewResetPasswordUsecase constructs a ResetPasswordUsecase.
func NewResetPasswordUsecase(deps ResetPasswordDeps) *ResetPasswordUsecase {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	if deps.Invalidator == nil {
		deps.Invalidator = domain.NoopAccessInvalidator{}
	}
	return &ResetPasswordUsecase{deps: deps}
}

// ResetPassword sets a new temporary password for user id and revokes all sessions.
func (u *ResetPasswordUsecase) ResetPassword(ctx context.Context, companyID, actorID string, actorIsOwner bool, id string) (string, error) {
	tempPass, err := generateTemporaryPassword()
	if err != nil {
		return "", err
	}
	tempHash, err := password.Hash(tempPass)
	if err != nil {
		return "", fmt.Errorf("user: hash temporary password: %w", err)
	}

	now := u.deps.Now()

	err = u.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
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
			return fmt.Errorf("user: load roles for reset password: %w", err)
		}
		if hasOwnerRole(roles) && !actorIsOwner {
			return domain.ErrOwnerOnly
		}

		idn, err := u.deps.Identities.GetByUserAndProvider(txCtx, companyID, usr.ID, domain.IdentityProviderPassword)
		if errors.Is(err, domain.ErrIdentityNotFound) {
			newIdn := domain.NewPasswordIdentity(companyID, usr.ID, tempHash, now)
			if createErr := u.deps.Identities.Create(txCtx, newIdn); createErr != nil {
				return fmt.Errorf("user: create password identity on reset: %w", createErr)
			}
		} else if err != nil {
			return fmt.Errorf("user: load password identity on reset: %w", err)
		} else {
			idn.PasswordHash = &tempHash
			idn.PasswordChangedAt = &now
			idn.UpdatedAt = now
			if err := u.deps.Identities.Update(txCtx, idn); err != nil {
				return fmt.Errorf("user: update password identity on reset: %w", err)
			}
		}

		usr.MustChangePassword = true
		usr.UpdatedAt = now
		usr.UpdatedBy = &actorID
		if err := u.deps.Users.Update(txCtx, usr); err != nil {
			return err
		}

		if err := u.deps.Sessions.RevokeByUser(txCtx, companyID, usr.ID, domain.RevokeReasonPasswordReset, now, ""); err != nil {
			return fmt.Errorf("user: revoke sessions on reset password: %w", err)
		}

		scopedCtx := contextutil.WithScope(txCtx, contextutil.Scope{
			CompanyID: companyID,
			UserID:    actorID,
		})
		if err := u.deps.Audit.Record(scopedCtx, audit.Entry{
			Action:     "org.user.reset_password",
			EntityType: "org.user",
			EntityID:   usr.ID,
		}); err != nil {
			return fmt.Errorf("user: record reset_password audit: %w", err)
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	u.deps.Invalidator.InvalidateUser(companyID, id)
	return tempPass, nil
}
