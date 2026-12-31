package user

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/password"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

// CreateDeps groups the dependencies for CreateUsecase.
type CreateDeps struct {
	Tx         trx.Manager
	Audit      audit.Recorder
	Users      domain.UserRepository
	Identities domain.UserIdentityRepository
	Roles      domain.RoleRepository
	UserRoles  domain.UserRoleRepository
	Now        func() time.Time
}

// CreateInput holds validated parameters for creating a user.
type CreateInput struct {
	Name     string
	Username string
	Email    *string
	RoleIDs  []string
}

// CreateResult returns the created UserDetail and one-time temporary password.
type CreateResult struct {
	Detail            UserDetail
	TemporaryPassword string
}

// CreateUsecase creates a user with a temporary password and assigned roles.
type CreateUsecase struct {
	deps CreateDeps
}

// NewCreateUsecase constructs a CreateUsecase.
func NewCreateUsecase(deps CreateDeps) *CreateUsecase {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	return &CreateUsecase{deps: deps}
}

// Create creates a new user, password identity, role assignments, and audit entry.
func (u *CreateUsecase) Create(ctx context.Context, companyID, actorID string, actorIsOwner bool, input CreateInput) (CreateResult, error) {
	username, err := normalizeAndValidateUsername(input.Username)
	if err != nil {
		return CreateResult{}, err
	}
	email := normalizeOptionalEmail(input.Email)
	roleIDs, err := dedupeRoleIDs(input.RoleIDs)
	if err != nil {
		return CreateResult{}, err
	}

	tempPass, err := generateTemporaryPassword()
	if err != nil {
		return CreateResult{}, err
	}
	tempHash, err := password.Hash(tempPass)
	if err != nil {
		return CreateResult{}, fmt.Errorf("user: hash temporary password: %w", err)
	}

	now := u.deps.Now()
	newUser := domain.NewUser(companyID, strings.TrimSpace(input.Name), username, email, true, &actorID, now)

	var assignedRoles []domain.Role
	err = u.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		if err := lockOwnerRole(txCtx, u.deps.Roles, companyID); err != nil {
			return err
		}

		roles, err := validateAndLockRoles(txCtx, u.deps.Roles, companyID, roleIDs)
		if err != nil {
			return err
		}
		if hasOwnerRole(roles) && !actorIsOwner {
			return domain.ErrOwnerOnly
		}

		if err := u.deps.Users.Create(txCtx, newUser); err != nil {
			return err
		}

		idn := domain.NewPasswordIdentity(companyID, newUser.ID, tempHash, now)
		if err := u.deps.Identities.Create(txCtx, idn); err != nil {
			return fmt.Errorf("user: create password identity: %w", err)
		}

		if err := u.deps.UserRoles.ReplaceUserRoles(txCtx, companyID, newUser.ID, roleIDs, &actorID, now); err != nil {
			return fmt.Errorf("user: assign roles: %w", err)
		}

		scopedCtx := contextutil.WithScope(txCtx, contextutil.Scope{
			CompanyID: companyID,
			UserID:    actorID,
		})
		if err := u.deps.Audit.Record(scopedCtx, audit.Entry{
			Action:     "org.user.create",
			EntityType: "org.user",
			EntityID:   newUser.ID,
			After: map[string]any{
				"name":     newUser.Name,
				"username": newUser.Username,
				"email":    newUser.Email,
				"role_ids": roleIDs,
			},
		}); err != nil {
			return fmt.Errorf("user: record create audit: %w", err)
		}

		assignedRoles = roles
		return nil
	})
	if err != nil {
		return CreateResult{}, err
	}

	return CreateResult{
		Detail: UserDetail{
			User:               newUser,
			Roles:              assignedRoles,
			ActiveSessionCount: 0,
		},
		TemporaryPassword: tempPass,
	}, nil
}
