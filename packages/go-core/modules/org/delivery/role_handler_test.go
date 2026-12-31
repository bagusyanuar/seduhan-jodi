package delivery_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/delivery"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

type stubRoleRepo struct {
	roles     map[string]domain.Role
	rolePerms map[string][]string
}

func (r *stubRoleRepo) GetByID(_ context.Context, companyID, id string) (domain.Role, error) {
	rl, ok := r.roles[id]
	if !ok || rl.CompanyID != companyID {
		return domain.Role{}, domain.ErrRoleNotFound
	}
	return rl, nil
}
func (r *stubRoleRepo) GetByIDForUpdate(ctx context.Context, companyID, id string) (domain.Role, error) {
	return r.GetByID(ctx, companyID, id)
}
func (r *stubRoleRepo) GetByIDsForShare(context.Context, string, []string) ([]domain.Role, error) {
	return nil, nil
}
func (r *stubRoleRepo) GetByCode(context.Context, string, string) (domain.Role, error) {
	return domain.Role{}, domain.ErrRoleNotFound
}
func (r *stubRoleRepo) GetByCodeForUpdate(context.Context, string, string) (domain.Role, error) {
	return domain.Role{}, domain.ErrRoleNotFound
}
func (r *stubRoleRepo) List(_ context.Context, companyID string, filter domain.RoleFilter, _ domain.ListParams) ([]domain.Role, int64, error) {
	var out []domain.Role
	for _, rl := range r.roles {
		if rl.CompanyID == companyID && (filter.Status == "" || rl.Status == filter.Status) {
			out = append(out, rl)
		}
	}
	return out, int64(len(out)), nil
}
func (r *stubRoleRepo) Create(_ context.Context, rl domain.Role) error {
	for _, existing := range r.roles {
		if existing.CompanyID == rl.CompanyID && strings.EqualFold(existing.Name, rl.Name) {
			return domain.ErrRoleNameTaken
		}
	}
	r.roles[rl.ID] = rl
	return nil
}
func (r *stubRoleRepo) Update(_ context.Context, rl domain.Role) error {
	existing, ok := r.roles[rl.ID]
	if !ok || existing.CompanyID != rl.CompanyID {
		return domain.ErrRoleNotFound
	}
	if existing.Version != rl.Version {
		return domain.ErrConflictStale
	}
	rl.Version++
	r.roles[rl.ID] = rl
	return nil
}
func (r *stubRoleRepo) GetPermissions(_ context.Context, roleID string) ([]string, error) {
	return r.rolePerms[roleID], nil
}
func (r *stubRoleRepo) GetPermissionsByRoleIDs(context.Context, []string) ([]string, error) {
	return nil, nil
}
func (r *stubRoleRepo) CountPermissionsByRoleIDs(_ context.Context, roleIDs []string) (map[string]int, error) {
	counts := make(map[string]int, len(roleIDs))
	for _, id := range roleIDs {
		counts[id] = len(r.rolePerms[id])
	}
	return counts, nil
}
func (r *stubRoleRepo) ReplacePermissions(_ context.Context, roleID string, codes []string) error {
	r.rolePerms[roleID] = codes
	return nil
}
func (r *stubRoleRepo) ListBuiltinRoles(context.Context) ([]domain.BuiltinRole, error) {
	return nil, nil
}
func (r *stubRoleRepo) GetBuiltinRolePermissions(context.Context, string) ([]string, error) {
	return nil, nil
}

type stubUserRoleRepo struct {
	activeUsersByRole map[string]int64
}

func (stubUserRoleRepo) ListByUser(context.Context, string, string) ([]domain.Role, error) {
	return nil, nil
}
func (stubUserRoleRepo) ListActiveBySubject(context.Context, string, string, string) ([]domain.Role, error) {
	return nil, nil
}
func (stubUserRoleRepo) ListByUsers(context.Context, string, []string) (map[string][]domain.Role, error) {
	return nil, nil
}
func (stubUserRoleRepo) ListUsersByRole(context.Context, string, string, domain.ListParams) ([]domain.User, int64, error) {
	return []domain.User{}, 0, nil
}
func (stubUserRoleRepo) CountUsersByRoleIDs(context.Context, string, []string) (map[string]int, error) {
	return map[string]int{}, nil
}
func (s stubUserRoleRepo) CountActiveUsersByRole(_ context.Context, _ string, roleID string) (int64, error) {
	return s.activeUsersByRole[roleID], nil
}
func (stubUserRoleRepo) ReplaceUserRoles(context.Context, string, string, []string, *string, time.Time) error {
	return nil
}
func (stubUserRoleRepo) CountActiveOwners(context.Context, string) (int64, error) {
	return 1, nil
}

type stubPermRepo struct {
	perms []domain.Permission
}

func (p *stubPermRepo) ListAll(context.Context) ([]domain.Permission, error) {
	return p.perms, nil
}
func (p *stubPermRepo) ListByCodes(_ context.Context, codes []string) ([]domain.Permission, error) {
	var out []domain.Permission
	for _, perm := range p.perms {
		if slices.Contains(codes, perm.Code) {
			out = append(out, perm)
		}
	}
	return out, nil
}
func (p *stubPermRepo) CountAll(context.Context) (int, error) {
	return len(p.perms), nil
}

type stubResolver struct {
	access middleware.Access
}

func (r *stubResolver) Resolve(context.Context, middleware.Subject) (middleware.Access, error) {
	return r.access, nil
}

func setupRoleTestApp(t *testing.T, acc middleware.Access) (*fiber.App, string, string, *stubRoleRepo) {
	app, tok, existingID, rolesRepo, _ := setupRoleTestAppWithDeps(t, acc)
	return app, tok, existingID, rolesRepo
}

func setupRoleTestAppWithDeps(t *testing.T, acc middleware.Access) (*fiber.App, string, string, *stubRoleRepo, *stubUserRoleRepo) {
	t.Helper()
	priv, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	jwtMgr, err := jwt.NewManager(jwt.Config{
		Issuer:     "warehouse-api",
		Audience:   "warehouse-api",
		SigningKey: priv,
	})
	require.NoError(t, err)

	companyID := idgen.New()
	userID := idgen.New()
	tok, err := jwtMgr.GenerateToken(jwt.TokenPayload{
		UserID:    userID,
		CompanyID: companyID,
		SessionID: idgen.New(),
		Duration:  15 * time.Minute,
	})
	require.NoError(t, err)

	rolesRepo := &stubRoleRepo{
		roles:     make(map[string]domain.Role),
		rolePerms: make(map[string][]string),
	}
	existing := domain.NewRole(companyID, nil, "Existing", nil, &userID, time.Now().UTC())
	rolesRepo.roles[existing.ID] = existing
	rolesRepo.rolePerms[existing.ID] = []string{"org.role.view"}

	userRolesRepo := &stubUserRoleRepo{
		activeUsersByRole: make(map[string]int64),
	}

	app := fiber.New()
	api := app.Group("/api/v1")
	require.NoError(t, delivery.Routes(api, &delivery.Deps{
		HTTP:          app,
		Config:        config.Config{Auth: config.Auth{LockoutDuration: time.Minute}},
		Log:           zap.NewNop(),
		Tx:            &testTx{},
		Audit:         testAudit{},
		Tokens:        jwtMgr,
		Invalidator:   domain.NoopAccessInvalidator{},
		Guard:         middleware.NewGuard(jwtMgr, &stubResolver{access: acc}),
		Roles:         rolesRepo,
		UserRoles:     userRolesRepo,
		Permissions:   &stubPermRepo{perms: []domain.Permission{{Code: "org.role.view", GroupLabel: "Office: Role", Label: "Lihat Role"}, {Code: "org.role.manage", GroupLabel: "Office: Role", Label: "Kelola Role", OwnerOnlyGrant: true}}},
	}))

	return app, tok, existing.ID, rolesRepo, userRolesRepo
}

func TestRoleHandler_RoutesAndPermissions(t *testing.T) {
	// Login-only user (no org.role.view or org.role.manage).
	app, tok, existingID, _ := setupRoleTestApp(t, middleware.Access{
		Active:      true,
		Permissions: map[string]struct{}{},
	})

	// /roles/lookup works with login only and is matched before /roles/:id.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/roles/lookup", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// /roles requires org.role.view.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/roles", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)

	// /roles/:id requires org.role.view.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/roles/"+existingID, nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func TestRoleHandler_CreateUpdateErrors(t *testing.T) {
	app, tok, existingID, _ := setupRoleTestApp(t, middleware.Access{
		Active: true,
		Permissions: map[string]struct{}{
			"org.role.view":   {},
			"org.role.manage": {},
		},
	})

	// Missing permission_codes -> 422 VALIDATION_ERROR.
	body := bytes.NewBufferString(`{"name":"Kasir"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/roles", body)
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)

	// Admin adding owner_only_grant -> 403 OWNER_ONLY.
	body = bytes.NewBufferString(`{"name":"Kasir","permission_codes":["org.role.manage"]}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/roles", body)
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)

	var env map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&env))
	errObj := env["error"].(map[string]any)
	assert.Equal(t, "OWNER_ONLY", errObj["code"])

	// Duplicate name -> 409 ROLE_NAME_TAKEN.
	body = bytes.NewBufferString(`{"name":"Existing","permission_codes":["org.role.view"]}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/roles", body)
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, resp.StatusCode)
	assertRoleErrorCode(t, resp, "ROLE_NAME_TAKEN")

	// Invalid UUID -> 404 NOT_FOUND.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/roles/not-a-uuid", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assertRoleErrorCode(t, resp, "NOT_FOUND")

	// Valid PUT with stale version -> 409 CONFLICT_STALE.
	body = bytes.NewBufferString(`{"name":"Existing","permission_codes":["org.role.view"],"version":99}`)
	req = httptest.NewRequest(http.MethodPut, "/api/v1/roles/"+existingID, body)
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, resp.StatusCode)
	assertRoleErrorCode(t, resp, "CONFLICT_STALE")

	// Invalid status query -> 422 VALIDATION_ERROR.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/roles?status=foo", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	assertRoleErrorCode(t, resp, "VALIDATION_ERROR")
}

func TestRoleHandler_LifecycleAndPermissionsEndpoints(t *testing.T) {
	app, tok, existingID, rolesRepo, userRolesRepo := setupRoleTestAppWithDeps(t, middleware.Access{
		Active: true,
		Permissions: map[string]struct{}{
			"org.role.view":   {},
			"org.role.manage": {},
		},
	})

	// GET /permissions -> 200.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/permissions", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// POST /roles/:id/deactivate when role has active user -> 409 ROLE_IN_USE.
	userRolesRepo.activeUsersByRole[existingID] = 2
	req = httptest.NewRequest(http.MethodPost, "/api/v1/roles/"+existingID+"/deactivate", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, resp.StatusCode)
	assertRoleErrorCode(t, resp, "ROLE_IN_USE")

	// POST /roles/:id/deactivate when free -> 200 inactive.
	userRolesRepo.activeUsersByRole[existingID] = 0
	req = httptest.NewRequest(http.MethodPost, "/api/v1/roles/"+existingID+"/deactivate", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// POST /roles/:id/activate -> 200 active.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/roles/"+existingID+"/activate", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Built-in role deactivate -> 409 BUILTIN_ROLE_PROTECTED.
	existing := rolesRepo.roles[existingID]
	ownerCode := domain.BuiltinRoleOwner
	builtin := domain.NewRole(existing.CompanyID, &ownerCode, "Owner", nil, nil, time.Now().UTC())
	rolesRepo.roles[builtin.ID] = builtin
	req = httptest.NewRequest(http.MethodPost, "/api/v1/roles/"+builtin.ID+"/deactivate", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, resp.StatusCode)
	assertRoleErrorCode(t, resp, "BUILTIN_ROLE_PROTECTED")
}

func assertRoleErrorCode(t *testing.T, resp *http.Response, wantCode string) {
	t.Helper()
	var env map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&env))
	errObj, ok := env["error"].(map[string]any)
	require.True(t, ok, "expected error object in envelope")
	assert.Equal(t, wantCode, errObj["code"])
}
