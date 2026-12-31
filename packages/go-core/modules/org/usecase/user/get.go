package user

import (
	"context"
	"fmt"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
)

// GetDeps groups the dependencies for GetUsecase.
type GetDeps struct {
	Users          domain.UserRepository
	UserRoles      domain.UserRoleRepository
	Sessions       domain.SessionRepository
	SessionIdleTTL time.Duration
	Now            func() time.Time
}

// GetUsecase loads a single user's detail, roles, and active session count.
type GetUsecase struct {
	deps GetDeps
}

// NewGetUsecase constructs a GetUsecase.
func NewGetUsecase(deps GetDeps) *GetUsecase {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	return &GetUsecase{deps: deps}
}

// Get returns UserDetail for id within companyID.
func (u *GetUsecase) Get(ctx context.Context, companyID, id string) (UserDetail, error) {
	usr, err := u.deps.Users.GetByID(ctx, companyID, id)
	if err != nil {
		return UserDetail{}, err
	}

	roles, err := u.deps.UserRoles.ListByUser(ctx, companyID, id)
	if err != nil {
		return UserDetail{}, fmt.Errorf("user: load user roles: %w", err)
	}
	if roles == nil {
		roles = []domain.Role{}
	}

	sessions, err := u.deps.Sessions.ListActiveByUser(ctx, companyID, id, u.deps.Now(), u.deps.SessionIdleTTL)
	if err != nil {
		return UserDetail{}, fmt.Errorf("user: count active sessions: %w", err)
	}

	return UserDetail{
		User:               usr,
		Roles:              roles,
		ActiveSessionCount: len(sessions),
	}, nil
}
