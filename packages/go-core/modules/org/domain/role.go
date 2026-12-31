package domain

import (
	"context"
	"strings"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
)

const (
	RoleStatusActive   = "active"
	RoleStatusInactive = "inactive"

	BuiltinRoleOwner = "owner"
	BuiltinRoleAdmin = "admin"
)

// BuiltinRole is a system-defined role catalog entry in org.builtin_roles.
type BuiltinRole struct {
	Code        string
	Name        string
	Description *string
	SortOrder   int
}

// Role represents a company-scoped role (either built-in or custom).
type Role struct {
	ID          string
	CompanyID   string
	Code        *string
	Name        string
	Description *string
	IsSystem    bool
	Status      string
	Version     int
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CreatedBy   *string
	UpdatedBy   *string
}

// NewRole constructs an active custom or system Role with a generated UUID v7.
func NewRole(companyID string, code *string, name string, description *string, createdBy *string, now time.Time) Role {
	return Role{
		ID:          idgen.New(),
		CompanyID:   companyID,
		Code:        code,
		Name:        strings.TrimSpace(name),
		Description: description,
		IsSystem:    code != nil,
		Status:      RoleStatusActive,
		Version:     1,
		CreatedAt:   now,
		UpdatedAt:   now,
		CreatedBy:   createdBy,
		UpdatedBy:   createdBy,
	}
}

// UserRole assigns a Role to a User (company-wide when OutletID is nil).
type UserRole struct {
	ID        string
	CompanyID string
	UserID    string
	RoleID    string
	OutletID  *string
	CreatedAt time.Time
	CreatedBy *string
}

// NewUserRole constructs a UserRole assignment with a generated UUID v7.
func NewUserRole(companyID, userID, roleID string, outletID, createdBy *string, now time.Time) UserRole {
	return UserRole{
		ID:        idgen.New(),
		CompanyID: companyID,
		UserID:    userID,
		RoleID:    roleID,
		OutletID:  outletID,
		CreatedAt: now,
		CreatedBy: createdBy,
	}
}

// RoleFilter filters role list queries.
type RoleFilter struct {
	Status string
	Search string
}

// RoleRepository manages company-scoped persistence for org.roles and permissions.
type RoleRepository interface {
	GetByID(ctx context.Context, companyID, id string) (Role, error)
	GetByIDForUpdate(ctx context.Context, companyID, id string) (Role, error)
	GetByIDsForShare(ctx context.Context, companyID string, ids []string) ([]Role, error)
	GetByCode(ctx context.Context, companyID, code string) (Role, error)
	GetByCodeForUpdate(ctx context.Context, companyID, code string) (Role, error)
	List(ctx context.Context, companyID string, filter RoleFilter, params ListParams) ([]Role, int64, error)
	Create(ctx context.Context, r Role) error
	Update(ctx context.Context, r Role) error
	GetPermissions(ctx context.Context, roleID string) ([]string, error)
	GetPermissionsByRoleIDs(ctx context.Context, roleIDs []string) ([]string, error)
	CountPermissionsByRoleIDs(ctx context.Context, roleIDs []string) (map[string]int, error)
	ReplacePermissions(ctx context.Context, roleID string, codes []string) error
	ListBuiltinRoles(ctx context.Context) ([]BuiltinRole, error)
	GetBuiltinRolePermissions(ctx context.Context, roleCode string) ([]string, error)
}

// UserRoleRepository manages persistence for org.user_roles.
type UserRoleRepository interface {
	ListByUser(ctx context.Context, companyID, userID string) ([]Role, error)
	ListActiveBySubject(ctx context.Context, companyID, userID, outletID string) ([]Role, error)
	ListByUsers(ctx context.Context, companyID string, userIDs []string) (map[string][]Role, error)
	ListUsersByRole(ctx context.Context, companyID, roleID string, params ListParams) ([]User, int64, error)
	CountUsersByRoleIDs(ctx context.Context, companyID string, roleIDs []string) (map[string]int, error)
	CountActiveUsersByRole(ctx context.Context, companyID, roleID string) (int64, error)
	ReplaceUserRoles(ctx context.Context, companyID, userID string, roleIDs []string, createdBy *string, now time.Time) error
	CountActiveOwners(ctx context.Context, companyID string) (int64, error)
}
