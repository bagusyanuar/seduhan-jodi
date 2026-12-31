package delivery

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/role"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/validator"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

// RoleHandler serves role and permission HTTP endpoints.
type RoleHandler struct {
	svc *role.Service
}

// NewRoleHandler constructs a RoleHandler.
func NewRoleHandler(svc *role.Service) *RoleHandler {
	return &RoleHandler{svc: svc}
}

func registerRoleRoutes(api fiber.Router, deps *Deps) error {
	if deps.Guard == nil {
		return nil
	}
	svc := role.NewService(role.Deps{
		Tx:          deps.Tx,
		Audit:       deps.Audit,
		Roles:       deps.Roles,
		UserRoles:   deps.UserRoles,
		Permissions: deps.Permissions,
		Invalidator: deps.Invalidator,
		Log:         deps.Log,
	})
	h := NewRoleHandler(svc)

	roles := api.Group("/roles", deps.Guard.Auth())
	roles.Get("", deps.Guard.RequirePermission("org.role.view"), h.List)
	roles.Get("/lookup", h.Lookup)
	roles.Get("/:id", deps.Guard.RequirePermission("org.role.view"), h.Get)
	roles.Get("/:id/users", deps.Guard.RequirePermission("org.role.view"), h.ListUsers)
	roles.Post("", deps.Guard.RequirePermission("org.role.manage"), h.Create)
	roles.Put("/:id", deps.Guard.RequirePermission("org.role.manage"), h.Update)
	roles.Post("/:id/deactivate", deps.Guard.RequirePermission("org.role.manage"), h.Deactivate)
	roles.Post("/:id/activate", deps.Guard.RequirePermission("org.role.manage"), h.Activate)

	api.Get("/permissions", deps.Guard.Auth(), deps.Guard.RequirePermission("org.role.view"), h.ListPermissions)
	return nil
}

// List returns paginated roles with user and permission counts.
func (h *RoleHandler) List(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi tidak valid")
	}

	p := response.ParsePagination(c)
	filter := domain.RoleFilter{
		Status: c.Query("status"),
		Search: c.Query("search"),
	}

	items, total, err := h.svc.List(c.Context(), sub.CompanyID, filter, domain.ListParams{
		Page:      p.Page,
		PerPage:   p.PerPage,
		SortBy:    p.SortBy,
		SortOrder: p.SortOrder,
	})
	if err != nil {
		return mapRoleError(c, err)
	}

	out := make([]RoleListItemResponse, 0, len(items))
	for _, it := range items {
		out = append(out, toRoleListItemResponse(it))
	}
	return response.SuccessWithMeta(c, fiber.StatusOK, "", out, response.NewMeta(p.Page, p.PerPage, total))
}

// Lookup returns active roles for dropdowns.
func (h *RoleHandler) Lookup(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi tidak valid")
	}

	p := response.ParsePagination(c)
	items, total, err := h.svc.Lookup(c.Context(), sub.CompanyID, c.Query("search"), domain.ListParams{
		Page:      p.Page,
		PerPage:   p.PerPage,
		SortBy:    p.SortBy,
		SortOrder: p.SortOrder,
	})
	if err != nil {
		return mapRoleError(c, err)
	}

	out := make([]RoleLookupItemResponse, 0, len(items))
	for _, it := range items {
		out = append(out, RoleLookupItemResponse{
			ID:   it.ID,
			Name: it.Name,
			Code: it.Code,
		})
	}
	return response.SuccessWithMeta(c, fiber.StatusOK, "", out, response.NewMeta(p.Page, p.PerPage, total))
}

// Get returns role detail with permission codes and editable flags.
func (h *RoleHandler) Get(c fiber.Ctx) error {
	sub, acc, ok := callerFromContext(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi tidak valid")
	}

	id, err := parseRoleID(c.Params("id"))
	if err != nil {
		return mapRoleError(c, err)
	}

	detail, err := h.svc.Get(c.Context(), sub.CompanyID, id, acc.IsOwner)
	if err != nil {
		return mapRoleError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", toRoleDetailResponse(detail))
}

// ListUsers returns paginated users holding the given role.
func (h *RoleHandler) ListUsers(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi tidak valid")
	}

	id, err := parseRoleID(c.Params("id"))
	if err != nil {
		return mapRoleError(c, err)
	}

	p := response.ParsePagination(c)
	users, total, err := h.svc.ListUsers(c.Context(), sub.CompanyID, id, domain.ListParams{
		Page:      p.Page,
		PerPage:   p.PerPage,
		SortBy:    p.SortBy,
		SortOrder: p.SortOrder,
	})
	if err != nil {
		return mapRoleError(c, err)
	}

	out := make([]UserRefResponse, 0, len(users))
	for _, u := range users {
		out = append(out, toUserRefResponse(u))
	}
	return response.SuccessWithMeta(c, fiber.StatusOK, "", out, response.NewMeta(p.Page, p.PerPage, total))
}

// Create creates a new custom role.
func (h *RoleHandler) Create(c fiber.Ctx) error {
	sub, acc, ok := callerFromContext(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi tidak valid")
	}

	var req CreateRoleRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "Format permintaan tidak valid")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}
	if req.PermissionCodes == nil {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", validator.FieldErrors{
			"permission_codes": {"permission_codes wajib diisi"},
		})
	}

	detail, err := h.svc.Create(c.Context(), sub.CompanyID, sub.UserID, acc.IsOwner, role.CreateInput{
		Name:            req.Name,
		Description:     req.Description,
		PermissionCodes: req.PermissionCodes,
	})
	if err != nil {
		return mapRoleError(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "", toRoleDetailResponse(detail))
}

// Update updates a role's metadata and/or permissions.
func (h *RoleHandler) Update(c fiber.Ctx) error {
	sub, acc, ok := callerFromContext(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi tidak valid")
	}

	id, err := parseRoleID(c.Params("id"))
	if err != nil {
		return mapRoleError(c, err)
	}

	var req UpdateRoleRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "Format permintaan tidak valid")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}
	if req.PermissionCodes == nil {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", validator.FieldErrors{
			"permission_codes": {"permission_codes wajib diisi"},
		})
	}

	detail, err := h.svc.Update(c.Context(), sub.CompanyID, sub.UserID, acc.IsOwner, id, role.UpdateInput{
		Name:            req.Name,
		Description:     req.Description,
		PermissionCodes: req.PermissionCodes,
		Version:         req.Version,
	})
	if err != nil {
		return mapRoleError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", toRoleDetailResponse(detail))
}

// Deactivate deactivates an admin-defined role.
func (h *RoleHandler) Deactivate(c fiber.Ctx) error {
	sub, acc, ok := callerFromContext(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi tidak valid")
	}

	id, err := parseRoleID(c.Params("id"))
	if err != nil {
		return mapRoleError(c, err)
	}

	detail, err := h.svc.Deactivate(c.Context(), sub.CompanyID, sub.UserID, acc.IsOwner, id)
	if err != nil {
		return mapRoleError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", toRoleDetailResponse(detail))
}

// Activate reactivates an admin-defined role.
func (h *RoleHandler) Activate(c fiber.Ctx) error {
	sub, acc, ok := callerFromContext(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi tidak valid")
	}

	id, err := parseRoleID(c.Params("id"))
	if err != nil {
		return mapRoleError(c, err)
	}

	detail, err := h.svc.Activate(c.Context(), sub.CompanyID, sub.UserID, acc.IsOwner, id)
	if err != nil {
		return mapRoleError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", toRoleDetailResponse(detail))
}

// ListPermissions returns the permission catalog grouped by group_label.
func (h *RoleHandler) ListPermissions(c fiber.Ctx) error {
	groups, err := h.svc.ListPermissions(c.Context())
	if err != nil {
		return mapRoleError(c, err)
	}

	out := make([]PermissionGroupResponse, 0, len(groups))
	for _, g := range groups {
		out = append(out, toPermissionGroupResponse(g))
	}
	return response.Success(c, fiber.StatusOK, "", out)
}

func callerFromContext(c fiber.Ctx) (middleware.Subject, middleware.Access, bool) {
	sub, okSub := middleware.SubjectFrom(c)
	acc, okAcc := middleware.AccessFrom(c)
	return sub, acc, okSub && okAcc
}

func parseRoleID(raw string) (string, error) {
	id, err := idgen.Parse(raw)
	if err != nil {
		return "", domain.ErrRoleNotFound
	}
	return id, nil
}

func mapRoleError(c fiber.Ctx, err error) error {
	var fieldErrs validator.FieldErrors
	if errors.As(err, &fieldErrs) {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", fieldErrs)
	}
	switch {
	case errors.Is(err, domain.ErrRoleNotFound), errors.Is(err, domain.ErrNotFound):
		return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", "Role tidak ditemukan")
	case errors.Is(err, domain.ErrConflictStale):
		return response.Fail(c, fiber.StatusConflict, "CONFLICT_STALE", "Data telah diubah oleh pengguna lain, silakan muat ulang")
	case errors.Is(err, domain.ErrRoleNameTaken):
		return response.Fail(c, fiber.StatusConflict, "ROLE_NAME_TAKEN", "Nama role sudah digunakan")
	case errors.Is(err, domain.ErrBuiltinRoleProtected):
		return response.Fail(c, fiber.StatusConflict, "BUILTIN_ROLE_PROTECTED", "Role bawaan tidak dapat diubah atau dinonaktifkan")
	case errors.Is(err, domain.ErrRoleInUse):
		return response.Fail(c, fiber.StatusConflict, "ROLE_IN_USE", "Role masih digunakan oleh pengguna aktif")
	case errors.Is(err, domain.ErrOwnerOnly):
		return response.Fail(c, fiber.StatusForbidden, "OWNER_ONLY", "Hanya Owner yang dapat melakukan tindakan ini")
	default:
		return err
	}
}
