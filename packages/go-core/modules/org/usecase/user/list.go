package user

import (
	"context"
	"fmt"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
)

// ListDeps groups the dependencies for ListUsecase.
type ListDeps struct {
	Users     domain.UserRepository
	UserRoles domain.UserRoleRepository
}

// ListUsecase queries paginated users with batch-fetched roles and active user lookups.
type ListUsecase struct {
	deps ListDeps
}

// NewListUsecase constructs a ListUsecase.
func NewListUsecase(deps ListDeps) *ListUsecase {
	return &ListUsecase{deps: deps}
}

// List returns paginated users matching filter along with their assigned roles (no N+1).
func (u *ListUsecase) List(ctx context.Context, companyID string, filter domain.UserFilter, params domain.ListParams) ([]UserListItem, int64, error) {
	users, total, err := u.deps.Users.List(ctx, companyID, filter, params)
	if err != nil {
		return nil, 0, fmt.Errorf("user: list users: %w", err)
	}

	if len(users) == 0 {
		return []UserListItem{}, total, nil
	}

	ids := make([]string, 0, len(users))
	for _, usr := range users {
		ids = append(ids, usr.ID)
	}

	rolesByUser, err := u.deps.UserRoles.ListByUsers(ctx, companyID, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("user: batch load user roles: %w", err)
	}

	items := make([]UserListItem, 0, len(users))
	for _, usr := range users {
		roles := rolesByUser[usr.ID]
		if roles == nil {
			roles = []domain.Role{}
		}
		items = append(items, UserListItem{
			User:  usr,
			Roles: roles,
		})
	}
	return items, total, nil
}

// Lookup returns active users (ID and Name only) matching search for UI pickers.
func (u *ListUsecase) Lookup(ctx context.Context, companyID, search string, params domain.ListParams) ([]LookupItem, int64, error) {
	users, total, err := u.deps.Users.List(
		ctx,
		companyID,
		domain.UserFilter{Status: domain.UserStatusActive, Search: search, NameOnly: true},
		domain.ListParams{Page: params.Page, PerPage: params.PerPage, SortBy: "name", SortOrder: "asc"},
	)
	if err != nil {
		return nil, 0, fmt.Errorf("user: lookup users: %w", err)
	}

	items := make([]LookupItem, 0, len(users))
	for _, usr := range users {
		items = append(items, LookupItem{
			ID:   usr.ID,
			Name: usr.Name,
		})
	}
	return items, total, nil
}
