package auth

import (
	"context"
	"fmt"
	"sort"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

// MeDeps groups the dependencies for MeUsecase.
type MeDeps struct {
	Users       domain.UserRepository
	Companies   domain.CompanyReader
	Permissions domain.PermissionRepository
}

// MeResult holds the current user, company profile, owner flag, and effective permission codes.
type MeResult struct {
	User        domain.User
	Company     domain.CompanyProfile
	IsOwner     bool
	Permissions []string
}

// MeUsecase returns the authenticated user's profile, company, and effective permissions.
type MeUsecase struct {
	deps MeDeps
}

// NewMeUsecase constructs a MeUsecase.
func NewMeUsecase(deps MeDeps) *MeUsecase {
	return &MeUsecase{deps: deps}
}

// Get loads the caller's user record, company profile, and effective permission codes.
func (u *MeUsecase) Get(ctx context.Context, companyID, userID string, access middleware.Access) (MeResult, error) {
	user, err := u.deps.Users.GetByID(ctx, companyID, userID)
	if err != nil {
		return MeResult{}, fmt.Errorf("auth: get me user: %w", err)
	}

	company, err := u.deps.Companies.Get(ctx, companyID)
	if err != nil {
		return MeResult{}, fmt.Errorf("auth: get me company: %w", err)
	}

	perms := make([]string, 0)
	if access.IsOwner {
		catalog, err := u.deps.Permissions.ListAll(ctx)
		if err != nil {
			return MeResult{}, fmt.Errorf("auth: list permissions for owner: %w", err)
		}
		perms = make([]string, 0, len(catalog))
		for _, p := range catalog {
			perms = append(perms, p.Code)
		}
	} else {
		for code := range access.Permissions {
			perms = append(perms, code)
		}
		sort.Strings(perms)
	}

	return MeResult{
		User:        user,
		Company:     company,
		IsOwner:     access.IsOwner,
		Permissions: perms,
	}, nil
}
