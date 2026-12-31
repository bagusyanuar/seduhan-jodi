// Package role implements role and permission management use cases for the org module.
package role

import (
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

// Deps groups the dependencies for the role Service.
type Deps struct {
	Tx          trx.Manager
	Audit       audit.Recorder
	Roles       domain.RoleRepository
	UserRoles   domain.UserRoleRepository
	Permissions domain.PermissionRepository
	Invalidator domain.AccessInvalidator
	Log         *zap.Logger
	Now         func() time.Time
}

// EditableFlags indicates which parts of a role the caller may modify.
type EditableFlags struct {
	Name        bool
	Permissions bool
	Status      bool
}

// Summary represents a role in list responses with user and permission counts.
type Summary struct {
	ID              string
	Code            *string
	Name            string
	Description     *string
	IsSystem        bool
	Status          string
	UserCount       int
	PermissionCount int
}

// Detail represents a role with its permission codes, version, and caller editability.
type Detail struct {
	Summary
	PermissionCodes []string
	Version         int
	Editable        EditableFlags
}

// LookupItem is the minimal projection for active role dropdowns.
type LookupItem struct {
	ID   string
	Name string
	Code *string
}

// PermissionGroup groups permissions by group_label for the role editor.
type PermissionGroup struct {
	Group       string
	Permissions []domain.Permission
}

// CreateInput holds validated inputs for creating a custom role.
type CreateInput struct {
	Name            string
	Description     *string
	PermissionCodes []string
}

// UpdateInput holds validated inputs for updating a role.
type UpdateInput struct {
	Name            string
	Description     *string
	PermissionCodes []string
	Version         int
}

type roleAuditSnapshot struct {
	Name            string   `json:"name"`
	Description     *string  `json:"description,omitempty"`
	Status          string   `json:"status"`
	Version         int      `json:"version"`
	PermissionCodes []string `json:"permission_codes"`
}
