// Package loginhistory implements login attempt history query use cases for admins.
package loginhistory

import (
	"context"
	"fmt"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
)

// UserSummary represents the minimal user reference attached to a login attempt.
type UserSummary struct {
	ID   string
	Name string
}

// LoginAttemptItem combines a login attempt record with its resolved user summary (if any).
type LoginAttemptItem struct {
	Attempt domain.LoginAttempt
	User    *UserSummary
}

// ListDeps groups the dependencies for ListUsecase.
type ListDeps struct {
	LoginAttempts domain.LoginAttemptRepository
	Users         domain.UserReader
}

// ListUsecase queries paginated, company-scoped login attempts and enriches them with user names.
type ListUsecase struct {
	deps ListDeps
}

// NewListUsecase constructs a ListUsecase.
func NewListUsecase(deps ListDeps) *ListUsecase {
	return &ListUsecase{deps: deps}
}

// List returns paginated login attempts matching filter, ordered newest first, with batch-loaded user names.
func (u *ListUsecase) List(ctx context.Context, companyID string, filter domain.LoginAttemptFilter, params domain.ListParams) ([]LoginAttemptItem, int64, error) {
	attempts, total, err := u.deps.LoginAttempts.List(ctx, companyID, filter, params)
	if err != nil {
		return nil, 0, fmt.Errorf("loginhistory: list attempts: %w", err)
	}
	if len(attempts) == 0 {
		return []LoginAttemptItem{}, total, nil
	}

	seen := make(map[string]struct{}, len(attempts))
	userIDs := make([]string, 0, len(attempts))
	for _, a := range attempts {
		if a.UserID == nil || *a.UserID == "" {
			continue
		}
		if _, ok := seen[*a.UserID]; ok {
			continue
		}
		seen[*a.UserID] = struct{}{}
		userIDs = append(userIDs, *a.UserID)
	}

	userMap := make(map[string]domain.UserSummary, len(userIDs))
	if len(userIDs) > 0 && u.deps.Users != nil {
		users, err := u.deps.Users.GetByIDs(ctx, companyID, userIDs)
		if err != nil {
			return nil, 0, fmt.Errorf("loginhistory: batch load users: %w", err)
		}
		for _, usr := range users {
			userMap[usr.ID] = usr
		}
	}

	items := make([]LoginAttemptItem, 0, len(attempts))
	for _, a := range attempts {
		var userRef *UserSummary
		if a.UserID != nil {
			if usr, ok := userMap[*a.UserID]; ok {
				userRef = &UserSummary{
					ID:   usr.ID,
					Name: usr.Name,
				}
			}
		}
		items = append(items, LoginAttemptItem{
			Attempt: a,
			User:    userRef,
		})
	}
	return items, total, nil
}
