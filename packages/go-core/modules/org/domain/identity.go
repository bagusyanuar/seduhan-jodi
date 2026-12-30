package domain

import (
	"context"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
)

const (
	IdentityProviderPassword = "password"
	IdentityProviderOIDC     = "oidc"
)

// UserIdentity stores an authentication credential or external identity for a User.
type UserIdentity struct {
	ID                string
	CompanyID         string
	UserID            string
	Provider          string
	Subject           string
	PasswordHash      *string
	PasswordChangedAt *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// NewPasswordIdentity constructs a password-based UserIdentity for userID.
func NewPasswordIdentity(companyID, userID, passwordHash string, now time.Time) UserIdentity {
	return UserIdentity{
		ID:                idgen.New(),
		CompanyID:         companyID,
		UserID:            userID,
		Provider:          IdentityProviderPassword,
		Subject:           userID,
		PasswordHash:      &passwordHash,
		PasswordChangedAt: &now,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
}

// UserIdentityRepository manages persistence for org.user_identities.
type UserIdentityRepository interface {
	GetByUserAndProvider(ctx context.Context, companyID, userID, provider string) (UserIdentity, error)
	GetByProviderSubject(ctx context.Context, provider, subject string) (UserIdentity, error)
	Create(ctx context.Context, idn UserIdentity) error
	Update(ctx context.Context, idn UserIdentity) error
}
