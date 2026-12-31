package user

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

// UpdateDeps groups the dependencies for UpdateUsecase.
type UpdateDeps struct {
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

// UpdateInput holds validated parameters for updating a user.
type UpdateInput struct {
	Name     string
	Username string
	Email    *string
	RoleIDs  []string
	Version  int
}

// UpdateUsecase updates a user's profile, identifier, and role assignments.
type UpdateUsecase struct {
	deps UpdateDeps
}

// NewUpdateUsecase constructs an UpdateUsecase.
func NewUpdateUsecase(deps UpdateDeps) *UpdateUsecase {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	if deps.Invalidator == nil {
		deps.Invalidator = domain.NoopAccessInvalidator{}
	}
	return &UpdateUsecase{deps: deps}
}

// Update modifies user id within companyID under optimistic locking and ORG-C-01/ORG-C-02 rules.
func (u *UpdateUsecase) Update(ctx context.Context, companyID, actorID string, actorIsOwner bool, id string, input UpdateInput) (UserDetail, error) {
	username, err := normalizeAndValidateUsername(input.Username)
	if err != nil {
		return UserDetail{}, err
	}
	email := normalizeOptionalEmail(input.Email)
	roleIDs, err := dedupeRoleIDs(input.RoleIDs)
	if err != nil {
		return UserDetail{}, err
	}

	now := u.deps.Now()
	var detail UserDetail

	err = u.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		if err := lockOwnerRole(txCtx, u.deps.Roles, companyID); err != nil {
			return err
		}

		usr, err := u.deps.Users.GetByID(txCtx, companyID, id)
		if err != nil {
			return err
		}

		oldRoles, err := u.deps.UserRoles.ListByUser(txCtx, companyID, id)
		if err != nil {
			return fmt.Errorf("user: load current roles: %w", err)
		}

		newRoles, err := validateAndLockRoles(txCtx, u.deps.Roles, companyID, roleIDs)
		if err != nil {
			return err
		}

		targetIsOwner := hasOwnerRole(oldRoles)
		newHasOwner := hasOwnerRole(newRoles)
		if (targetIsOwner || newHasOwner) && !actorIsOwner {
			return domain.ErrOwnerOnly
		}

		if targetIsOwner && !newHasOwner && usr.Status == domain.UserStatusActive {
			owners, err := u.deps.UserRoles.CountActiveOwners(txCtx, companyID)
			if err != nil {
				return fmt.Errorf("user: count active owners: %w", err)
			}
			if owners <= 1 {
				return domain.ErrLastOwner
			}
		}

		before := map[string]any{
			"name":     usr.Name,
			"username": usr.Username,
			"email":    usr.Email,
			"role_ids": roleIDsFromRoles(oldRoles),
		}

		identifierChanged := usr.Username != username || !equalOptionalStr(usr.Email, email)

		usr.Name = strings.TrimSpace(input.Name)
		usr.Username = username
		usr.Email = email
		usr.Version = input.Version
		usr.UpdatedAt = now
		usr.UpdatedBy = &actorID

		if err := u.deps.Users.Update(txCtx, usr); err != nil {
			return err
		}

		if err := u.deps.UserRoles.ReplaceUserRoles(txCtx, companyID, usr.ID, roleIDs, &actorID, now); err != nil {
			return fmt.Errorf("user: replace roles: %w", err)
		}

		if identifierChanged {
			if err := u.deps.Sessions.RevokeByUser(txCtx, companyID, usr.ID, domain.RevokeReasonIdentifierChanged, now, ""); err != nil {
				return fmt.Errorf("user: revoke sessions on identifier change: %w", err)
			}
		}

		scopedCtx := contextutil.WithScope(txCtx, contextutil.Scope{
			CompanyID: companyID,
			UserID:    actorID,
		})
		if err := u.deps.Audit.Record(scopedCtx, audit.Entry{
			Action:     "org.user.update",
			EntityType: "org.user",
			EntityID:   usr.ID,
			Before:     before,
			After: map[string]any{
				"name":     usr.Name,
				"username": usr.Username,
				"email":    usr.Email,
				"role_ids": roleIDs,
			},
		}); err != nil {
			return fmt.Errorf("user: record update audit: %w", err)
		}

		activeSessions, err := u.deps.Sessions.ListActiveByUser(txCtx, companyID, usr.ID, now, u.deps.SessionIdleTTL)
		if err != nil {
			return fmt.Errorf("user: count active sessions: %w", err)
		}

		usr.Version++
		detail = UserDetail{
			User:               usr,
			Roles:              newRoles,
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
