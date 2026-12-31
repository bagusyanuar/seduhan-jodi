package domain

import (
	"context"
	"strings"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
)

// ListParams holds pagination and sorting options for domain list queries.
type ListParams struct {
	Page      int
	PerPage   int
	SortBy    string
	SortOrder string
}

// Offset returns the zero-based SQL offset for ListParams.
func (p ListParams) Offset() int {
	page := p.Page
	if page < 1 {
		page = 1
	}
	return (page - 1) * p.PerPage
}

const (
	UserStatusActive   = "active"
	UserStatusInactive = "inactive"
)

// NormalizeUsername trims surrounding whitespace and lowercases a username.
func NormalizeUsername(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// NormalizeEmail trims surrounding whitespace and lowercases an email address.
func NormalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// NormalizeIdentifier trims surrounding whitespace and lowercases a login identifier.
func NormalizeIdentifier(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// User represents a backoffice or staff user within a company.
type User struct {
	ID                 string
	CompanyID          string
	Name               string
	Username           string
	Email              *string
	Status             string
	MustChangePassword bool
	LastLoginAt        *time.Time
	Version            int
	CreatedAt          time.Time
	UpdatedAt          time.Time
	CreatedBy          *string
	UpdatedBy          *string
}

// NewUser constructs an active User with normalized username/email and a generated UUID v7.
func NewUser(companyID, name, username string, email *string, mustChangePassword bool, createdBy *string, now time.Time) User {
	var normEmail *string
	if email != nil {
		trimmed := NormalizeEmail(*email)
		if trimmed != "" {
			normEmail = &trimmed
		}
	}
	return User{
		ID:                 idgen.New(),
		CompanyID:          companyID,
		Name:               strings.TrimSpace(name),
		Username:           NormalizeUsername(username),
		Email:              normEmail,
		Status:             UserStatusActive,
		MustChangePassword: mustChangePassword,
		Version:            1,
		CreatedAt:          now,
		UpdatedAt:          now,
		CreatedBy:          createdBy,
		UpdatedBy:          createdBy,
	}
}

// UserFilter filters user list queries.
type UserFilter struct {
	Status   string
	RoleID   string
	Search   string
	NameOnly bool // restricts Search to name only (used by lookup)
}

// UserRepository manages company-scoped persistence for org.users.
type UserRepository interface {
	GetByID(ctx context.Context, companyID, id string) (User, error)
	GetByIDs(ctx context.Context, companyID string, ids []string) ([]User, error)
	GetByUsername(ctx context.Context, companyID, username string) (User, error)
	GetByEmail(ctx context.Context, companyID, email string) (User, error)
	List(ctx context.Context, companyID string, filter UserFilter, params ListParams) ([]User, int64, error)
	Create(ctx context.Context, u User) error
	Update(ctx context.Context, u User) error
	UpdateLastLogin(ctx context.Context, companyID, userID string, at time.Time) error
}
