package delivery

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/user"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

// UserHandler serves user management and lookup HTTP endpoints.
type UserHandler struct {
	list          *user.ListUsecase
	get           *user.GetUsecase
	create        *user.CreateUsecase
	update        *user.UpdateUsecase
	deactivate    *user.DeactivateUsecase
	activate      *user.ActivateUsecase
	resetPassword *user.ResetPasswordUsecase
}

// UserHandlerDeps groups the usecases for NewUserHandler.
type UserHandlerDeps struct {
	List          *user.ListUsecase
	Get           *user.GetUsecase
	Create        *user.CreateUsecase
	Update        *user.UpdateUsecase
	Deactivate    *user.DeactivateUsecase
	Activate      *user.ActivateUsecase
	ResetPassword *user.ResetPasswordUsecase
}

// NewUserHandler constructs a UserHandler.
func NewUserHandler(deps UserHandlerDeps) *UserHandler {
	return &UserHandler{
		list:          deps.List,
		get:           deps.Get,
		create:        deps.Create,
		update:        deps.Update,
		deactivate:    deps.Deactivate,
		activate:      deps.Activate,
		resetPassword: deps.ResetPassword,
	}
}

// List returns paginated users with search, status/role filters, and batch-loaded roles.
func (h *UserHandler) List(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
	}

	params := response.ParsePagination(c)
	status := strings.TrimSpace(c.Query("status"))
	if status != "" && status != domain.UserStatusActive && status != domain.UserStatusInactive {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim belum valid", map[string][]string{
			"status": {"harus salah satu dari: active inactive"},
		})
	}

	roleID := strings.TrimSpace(c.Query("role_id"))
	if roleID != "" {
		parsed, err := idgen.Parse(roleID)
		if err != nil {
			return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim belum valid", map[string][]string{
				"role_id": {"harus berupa UUID yang valid"},
			})
		}
		roleID = parsed
	}

	items, total, err := h.list.List(
		c.Context(),
		sub.CompanyID,
		domain.UserFilter{
			Status: status,
			RoleID: roleID,
			Search: strings.TrimSpace(c.Query("search")),
		},
		domain.ListParams{
			Page:      params.Page,
			PerPage:   params.PerPage,
			SortBy:    params.SortBy,
			SortOrder: params.SortOrder,
		},
	)
	if err != nil {
		return err
	}

	out := make([]UserListItemResponse, 0, len(items))
	for _, it := range items {
		out = append(out, toUserListItemResponse(it.User, it.Roles))
	}
	return response.SuccessWithMeta(c, fiber.StatusOK, "", out, response.NewMeta(params.Page, params.PerPage, total))
}

// Lookup returns active users (ID and Name only) for dropdowns and pickers.
func (h *UserHandler) Lookup(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
	}

	params := response.ParsePagination(c)
	items, total, err := h.list.Lookup(
		c.Context(),
		sub.CompanyID,
		strings.TrimSpace(c.Query("search")),
		domain.ListParams{
			Page:    params.Page,
			PerPage: params.PerPage,
		},
	)
	if err != nil {
		return err
	}

	out := make([]LookupItemResponse, 0, len(items))
	for _, it := range items {
		out = append(out, LookupItemResponse(it))
	}
	return response.SuccessWithMeta(c, fiber.StatusOK, "", out, response.NewMeta(params.Page, params.PerPage, total))
}

// Get returns a single user's detail, roles, and active session count.
func (h *UserHandler) Get(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
	}

	id, err := idgen.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", "User tidak ditemukan")
	}

	detail, err := h.get.Get(c.Context(), sub.CompanyID, id)
	if err != nil {
		return mapUserError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", toUserDetailResponse(detail))
}

// Create creates a new user with a one-time temporary password.
func (h *UserHandler) Create(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
	}
	access, _ := middleware.AccessFrom(c)

	var req CreateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "Format data tidak bisa dibaca")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}
	if strings.TrimSpace(req.Name) == "" {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim belum valid", map[string][]string{
			"name": {"wajib diisi"},
		})
	}

	res, err := h.create.Create(c.Context(), sub.CompanyID, sub.UserID, access.IsOwner, user.CreateInput{
		Name:     req.Name,
		Username: req.Username,
		Email:    req.Email,
		RoleIDs:  req.RoleIDs,
	})
	if err != nil {
		return mapUserError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "", UserWithTemporaryPasswordResponse{
		User:              toUserDetailResponse(res.Detail),
		TemporaryPassword: res.TemporaryPassword,
	})
}

// Update updates a user's name, identifier, and role assignments.
func (h *UserHandler) Update(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
	}
	access, _ := middleware.AccessFrom(c)

	id, err := idgen.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", "User tidak ditemukan")
	}

	var req UpdateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "Format data tidak bisa dibaca")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}
	if strings.TrimSpace(req.Name) == "" {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim belum valid", map[string][]string{
			"name": {"wajib diisi"},
		})
	}

	detail, err := h.update.Update(c.Context(), sub.CompanyID, sub.UserID, access.IsOwner, id, user.UpdateInput{
		Name:     req.Name,
		Username: req.Username,
		Email:    req.Email,
		RoleIDs:  req.RoleIDs,
		Version:  req.Version,
	})
	if err != nil {
		return mapUserError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "", toUserDetailResponse(detail))
}

// Deactivate marks a user inactive, revokes all sessions, and publishes org.user_deactivated.
func (h *UserHandler) Deactivate(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
	}
	access, _ := middleware.AccessFrom(c)

	id, err := idgen.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", "User tidak ditemukan")
	}

	detail, err := h.deactivate.Deactivate(c.Context(), sub.CompanyID, sub.UserID, access.IsOwner, id)
	if err != nil {
		return mapUserError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", toUserDetailResponse(detail))
}

// Activate reactivates an inactive user.
func (h *UserHandler) Activate(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
	}
	access, _ := middleware.AccessFrom(c)

	id, err := idgen.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", "User tidak ditemukan")
	}

	detail, err := h.activate.Activate(c.Context(), sub.CompanyID, sub.UserID, access.IsOwner, id)
	if err != nil {
		return mapUserError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", toUserDetailResponse(detail))
}

// ResetPassword generates a new one-time temporary password and revokes all user sessions.
func (h *UserHandler) ResetPassword(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
	}
	access, _ := middleware.AccessFrom(c)

	id, err := idgen.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", "User tidak ditemukan")
	}

	tempPass, err := h.resetPassword.ResetPassword(c.Context(), sub.CompanyID, sub.UserID, access.IsOwner, id)
	if err != nil {
		return mapUserError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", TemporaryPasswordResponse{
		TemporaryPassword: tempPass,
	})
}

func mapUserError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", "User tidak ditemukan")
	case errors.Is(err, domain.ErrConflictStale):
		return response.Fail(c, fiber.StatusConflict, "CONFLICT_STALE", "Data user telah diubah oleh pengguna lain, silakan muat ulang")
	case errors.Is(err, domain.ErrUsernameTaken):
		return response.Fail(c, fiber.StatusConflict, "USERNAME_TAKEN", "Username sudah digunakan user lain")
	case errors.Is(err, domain.ErrEmailTaken):
		return response.Fail(c, fiber.StatusConflict, "EMAIL_TAKEN", "Email sudah digunakan user lain")
	case errors.Is(err, domain.ErrCannotDeactivateSelf):
		return response.Fail(c, fiber.StatusConflict, "CANNOT_DEACTIVATE_SELF", "Anda tidak dapat menonaktifkan akun sendiri")
	case errors.Is(err, domain.ErrLastOwner):
		return response.Fail(c, fiber.StatusConflict, "LAST_OWNER", "Minimal harus ada satu Owner aktif")
	case errors.Is(err, domain.ErrOwnerOnly):
		return response.Fail(c, fiber.StatusForbidden, "OWNER_ONLY", "Hanya Owner yang dapat mengelola akun atau role Owner")
	case errors.Is(err, user.ErrInvalidRoles):
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim belum valid", map[string][]string{
			"role_ids": {"memuat role yang tidak ditemukan atau tidak aktif"},
		})
	case errors.Is(err, user.ErrInvalidUsername):
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim belum valid", map[string][]string{
			"username": {"hanya boleh huruf kecil, angka, titik, garis bawah, atau tanda hubung, diawali huruf atau angka"},
		})
	default:
		return err
	}
}

func toUserListItemResponse(u domain.User, roles []domain.Role) UserListItemResponse {
	roleRefs := make([]RoleRefResponse, 0, len(roles))
	for _, r := range roles {
		roleRefs = append(roleRefs, RoleRefResponse{
			ID:   r.ID,
			Name: r.Name,
			Code: r.Code,
		})
	}
	return UserListItemResponse{
		ID:                 u.ID,
		Name:               u.Name,
		Username:           u.Username,
		Email:              u.Email,
		Status:             u.Status,
		MustChangePassword: u.MustChangePassword,
		LastLoginAt:        u.LastLoginAt,
		Roles:              roleRefs,
	}
}

func toUserDetailResponse(d user.UserDetail) UserDetailResponse {
	return UserDetailResponse{
		UserListItemResponse: toUserListItemResponse(d.User, d.Roles),
		Version:              d.User.Version,
		ActiveSessionCount:   d.ActiveSessionCount,
		CreatedAt:            d.User.CreatedAt,
		UpdatedAt:            d.User.UpdatedAt,
	}
}
