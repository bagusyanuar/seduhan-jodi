package delivery

import (
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/role"
)

// CreateRoleRequest is the request body for POST /api/v1/roles.
type CreateRoleRequest struct {
	Name            string   `json:"name" validate:"required,min=1,max=100"`
	Description     *string  `json:"description" validate:"omitempty,max=500"`
	PermissionCodes []string `json:"permission_codes"`
}

// UpdateRoleRequest is the request body for PUT /api/v1/roles/{id}.
type UpdateRoleRequest struct {
	Name            string   `json:"name" validate:"required,min=1,max=100"`
	Description     *string  `json:"description" validate:"omitempty,max=500"`
	PermissionCodes []string `json:"permission_codes"`
	Version         int      `json:"version" validate:"required,min=1"`
}

// RoleListItemResponse matches RoleListItem in api-spec/modules/org/roles.yaml.
type RoleListItemResponse struct {
	ID              string  `json:"id"`
	Code            *string `json:"code"`
	Name            string  `json:"name"`
	Description     *string `json:"description"`
	IsSystem        bool    `json:"is_system"`
	Status          string  `json:"status"`
	UserCount       int     `json:"user_count"`
	PermissionCount int     `json:"permission_count"`
}

// RoleEditableResponse represents which parts of a role the caller may change.
type RoleEditableResponse struct {
	Name        bool `json:"name"`
	Permissions bool `json:"permissions"`
	Status      bool `json:"status"`
}

// RoleDetailResponse matches RoleDetail in api-spec/modules/org/roles.yaml.
type RoleDetailResponse struct {
	RoleListItemResponse
	PermissionCodes []string             `json:"permission_codes"`
	Version         int                  `json:"version"`
	Editable        RoleEditableResponse `json:"editable"`
}

// RoleLookupItemResponse matches RoleLookupItem in api-spec/modules/org/roles.yaml.
type RoleLookupItemResponse struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Code *string `json:"code"`
}

// PermissionItemResponse represents one entry inside PermissionGroupResponse.
type PermissionItemResponse struct {
	Code           string  `json:"code"`
	Label          string  `json:"label"`
	Description    *string `json:"description"`
	OwnerOnlyGrant bool    `json:"owner_only_grant"`
}

// PermissionGroupResponse matches PermissionGroup in api-spec/modules/org/roles.yaml.
type PermissionGroupResponse struct {
	Group       string                   `json:"group"`
	Permissions []PermissionItemResponse `json:"permissions"`
}

// UserRefResponse matches UserRef in api-spec/modules/org/shared.yaml.
type UserRefResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func toRoleListItemResponse(s role.Summary) RoleListItemResponse {
	return RoleListItemResponse{
		ID:              s.ID,
		Code:            s.Code,
		Name:            s.Name,
		Description:     s.Description,
		IsSystem:        s.IsSystem,
		Status:          s.Status,
		UserCount:       s.UserCount,
		PermissionCount: s.PermissionCount,
	}
}

func toRoleDetailResponse(d role.Detail) RoleDetailResponse {
	codes := d.PermissionCodes
	if codes == nil {
		codes = []string{}
	}
	return RoleDetailResponse{
		RoleListItemResponse: toRoleListItemResponse(d.Summary),
		PermissionCodes:      codes,
		Version:              d.Version,
		Editable: RoleEditableResponse{
			Name:        d.Editable.Name,
			Permissions: d.Editable.Permissions,
			Status:      d.Editable.Status,
		},
	}
}

func toPermissionGroupResponse(g role.PermissionGroup) PermissionGroupResponse {
	perms := make([]PermissionItemResponse, 0, len(g.Permissions))
	for _, p := range g.Permissions {
		perms = append(perms, PermissionItemResponse{
			Code:           p.Code,
			Label:          p.Label,
			Description:    p.Description,
			OwnerOnlyGrant: p.OwnerOnlyGrant,
		})
	}
	return PermissionGroupResponse{
		Group:       g.Group,
		Permissions: perms,
	}
}

func toUserRefResponse(u domain.User) UserRefResponse {
	return UserRefResponse{
		ID:   u.ID,
		Name: u.Name,
	}
}
