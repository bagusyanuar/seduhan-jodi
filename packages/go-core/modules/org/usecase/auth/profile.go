package auth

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

// ProfileDeps groups the dependencies for ProfileUsecase.
type ProfileDeps struct {
	Tx    trx.Manager
	Audit audit.Recorder
	Users domain.UserRepository
	Now   func() time.Time
}

// ProfileUsecase updates the authenticated user's own display name.
type ProfileUsecase struct {
	deps ProfileDeps
}

// NewProfileUsecase constructs a ProfileUsecase.
func NewProfileUsecase(deps ProfileDeps) *ProfileUsecase {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	return &ProfileUsecase{deps: deps}
}

// UpdateName updates the caller's display name and writes an audit record.
func (u *ProfileUsecase) UpdateName(ctx context.Context, companyID, userID, name string) (domain.User, error) {
	now := u.deps.Now()
	trimmed := strings.TrimSpace(name)

	var updated domain.User
	err := u.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		user, err := u.deps.Users.GetByID(txCtx, companyID, userID)
		if err != nil {
			return fmt.Errorf("auth: load user for profile update: %w", err)
		}

		beforeName := user.Name
		user.Name = trimmed
		user.UpdatedAt = now
		user.UpdatedBy = &userID
		if err := u.deps.Users.Update(txCtx, user); err != nil {
			return fmt.Errorf("auth: update user profile: %w", err)
		}

		scopedCtx := contextutil.WithScope(txCtx, contextutil.Scope{
			CompanyID: companyID,
			UserID:    userID,
		})
		if err := u.deps.Audit.Record(scopedCtx, audit.Entry{
			Action:     "org.user.update_profile",
			EntityType: "org.user",
			EntityID:   userID,
			Before:     map[string]any{"name": beforeName},
			After:      map[string]any{"name": trimmed},
		}); err != nil {
			return fmt.Errorf("auth: record update_profile audit: %w", err)
		}

		user.Version++
		updated = user
		return nil
	})
	if err != nil {
		return domain.User{}, err
	}

	return updated, nil
}
