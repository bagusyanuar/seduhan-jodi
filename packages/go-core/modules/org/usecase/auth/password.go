package auth

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/limiter"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/password"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

// ErrPasswordSameAsCurrent is returned when the new password equals the current password.
var ErrPasswordSameAsCurrent = errors.New("auth: new password must differ from current password")

// ChangePasswordDeps groups the dependencies for ChangePasswordUsecase.
type ChangePasswordDeps struct {
	Tx                 trx.Manager
	Audit              audit.Recorder
	Users              domain.UserRepository
	Identities         domain.UserIdentityRepository
	Sessions           domain.SessionRepository
	Limiter            limiter.RateLimiter
	Invalidator        domain.AccessInvalidator
	Log                *zap.Logger
	LockoutMaxAttempts int
	LockoutDuration    time.Duration
	Now                func() time.Time
}

// ChangePasswordUsecase changes the caller's own password, clears must_change_password,
// and revokes all other active sessions (BR-CORE-ORG-002, 006).
type ChangePasswordUsecase struct {
	deps    ChangePasswordDeps
	stripes [lockStripes]sync.Mutex
}

// NewChangePasswordUsecase constructs a ChangePasswordUsecase.
func NewChangePasswordUsecase(deps ChangePasswordDeps) *ChangePasswordUsecase {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	if deps.Invalidator == nil {
		deps.Invalidator = domain.NoopAccessInvalidator{}
	}
	if deps.Log == nil {
		deps.Log = zap.NewNop()
	}
	return &ChangePasswordUsecase{deps: deps}
}

func (u *ChangePasswordUsecase) lockUser(userID string) func() {
	h := fnv.New32a()
	_, _ = h.Write([]byte(userID))
	idx := int(h.Sum32() % lockStripes)
	u.stripes[idx].Lock()
	return func() { u.stripes[idx].Unlock() }
}

// ChangePassword verifies currentPassword (counting failures on limiter key user:<id>),
// updates the password hash, clears must_change_password, revokes other sessions, and
// invalidates the user's access cache after commit.
func (u *ChangePasswordUsecase) ChangePassword(
	ctx context.Context,
	companyID, userID, currentSessionID, currentPassword, newPassword string,
) error {
	now := u.deps.Now()
	idKey := "user:" + userID

	if err := u.verifyCurrentPassword(ctx, companyID, userID, idKey, currentPassword); err != nil {
		return err
	}

	if newPassword == currentPassword {
		return ErrPasswordSameAsCurrent
	}

	newHash, err := password.Hash(newPassword)
	if err != nil {
		return err
	}

	err = u.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		idn, err := u.deps.Identities.GetByUserAndProvider(txCtx, companyID, userID, domain.IdentityProviderPassword)
		if err != nil {
			return fmt.Errorf("auth: load password identity for update: %w", err)
		}

		idn.PasswordHash = &newHash
		idn.PasswordChangedAt = &now
		idn.UpdatedAt = now
		if err := u.deps.Identities.Update(txCtx, idn); err != nil {
			return fmt.Errorf("auth: update password identity: %w", err)
		}

		user, err := u.deps.Users.GetByID(txCtx, companyID, userID)
		if err != nil {
			return fmt.Errorf("auth: load user for password change: %w", err)
		}
		if user.MustChangePassword {
			user.MustChangePassword = false
			user.UpdatedAt = now
			user.UpdatedBy = &userID
			if err := u.deps.Users.Update(txCtx, user); err != nil {
				return fmt.Errorf("auth: clear must_change_password: %w", err)
			}
		}

		if err := u.deps.Sessions.RevokeByUser(txCtx, companyID, userID, domain.RevokeReasonPasswordChanged, now, currentSessionID); err != nil {
			return fmt.Errorf("auth: revoke other sessions on password change: %w", err)
		}

		scopedCtx := contextutil.WithScope(txCtx, contextutil.Scope{
			CompanyID: companyID,
			UserID:    userID,
		})
		if err := u.deps.Audit.Record(scopedCtx, audit.Entry{
			Action:     "org.auth.password_changed",
			EntityType: "org.user",
			EntityID:   userID,
		}); err != nil {
			return fmt.Errorf("auth: record password_changed audit: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	u.deps.Invalidator.InvalidateUser(companyID, userID)
	return nil
}

func (u *ChangePasswordUsecase) verifyCurrentPassword(ctx context.Context, companyID, userID, idKey, currentPassword string) error {
	unlock := u.lockUser(userID)
	defer unlock()

	if u.deps.Limiter != nil {
		locked, until, err := u.deps.Limiter.CheckLockout(ctx, idKey)
		if err != nil {
			return fmt.Errorf("auth: check password change lockout: %w", err)
		}
		if locked && until != nil {
			return &LockedError{LockedUntil: *until}
		}
	}

	idn, err := u.deps.Identities.GetByUserAndProvider(ctx, companyID, userID, domain.IdentityProviderPassword)
	if err != nil {
		if errors.Is(err, domain.ErrIdentityNotFound) {
			return domain.ErrCurrentPasswordWrong
		}
		return fmt.Errorf("auth: load password identity: %w", err)
	}

	if idn.PasswordHash == nil || password.Compare(*idn.PasswordHash, currentPassword) != nil {
		if u.deps.Limiter != nil {
			if _, _, _, limErr := u.deps.Limiter.RecordFailedAttempt(ctx, idKey, u.deps.LockoutMaxAttempts, u.deps.LockoutDuration); limErr != nil {
				u.deps.Log.Error("failed to record password change failed attempt", zap.Error(limErr))
			}
		}
		return domain.ErrCurrentPasswordWrong
	}

	if u.deps.Limiter != nil {
		if err := u.deps.Limiter.Reset(ctx, idKey); err != nil {
			u.deps.Log.Error("failed to reset limiter on password change", zap.Error(err))
		}
	}
	return nil
}
