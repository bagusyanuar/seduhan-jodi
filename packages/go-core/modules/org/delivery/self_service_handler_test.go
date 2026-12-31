package delivery_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/delivery"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/access"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/password"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

type fullTestUserRepo struct {
	testUserRepo
	forceStale bool
}

func (r *fullTestUserRepo) Update(_ context.Context, u domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.forceStale {
		return domain.ErrConflictStale
	}
	existing, ok := r.users[u.ID]
	if !ok {
		return domain.ErrUserNotFound
	}
	if existing.Version != u.Version {
		return domain.ErrConflictStale
	}
	u.Version++
	r.users[u.ID] = u
	return nil
}

type fullTestIdentityRepo struct {
	idns map[string]domain.UserIdentity
}

func (r *fullTestIdentityRepo) GetByUserAndProvider(_ context.Context, companyID, userID, provider string) (domain.UserIdentity, error) {
	idn, ok := r.idns[userID]
	if !ok || idn.CompanyID != companyID || idn.Provider != provider {
		return domain.UserIdentity{}, domain.ErrIdentityNotFound
	}
	return idn, nil
}

func (r *fullTestIdentityRepo) GetByProviderSubject(context.Context, string, string) (domain.UserIdentity, error) {
	return domain.UserIdentity{}, domain.ErrIdentityNotFound
}

func (r *fullTestIdentityRepo) Create(context.Context, domain.UserIdentity) error { return nil }

func (r *fullTestIdentityRepo) Update(_ context.Context, idn domain.UserIdentity) error {
	r.idns[idn.UserID] = idn
	return nil
}

type testPermRepo struct {
	perms []domain.Permission
}

func (r testPermRepo) ListAll(context.Context) ([]domain.Permission, error) {
	return r.perms, nil
}

func (r testPermRepo) ListByCodes(context.Context, []string) ([]domain.Permission, error) {
	return r.perms, nil
}
func (r testPermRepo) CountAll(context.Context) (int, error) {
	return len(r.perms), nil
}

type testRoleRepo struct {
	permsByRole map[string][]string
}

func (r testRoleRepo) GetByID(context.Context, string, string) (domain.Role, error) {
	return domain.Role{}, domain.ErrRoleNotFound
}
func (r testRoleRepo) GetByIDForUpdate(context.Context, string, string) (domain.Role, error) {
	return domain.Role{}, domain.ErrRoleNotFound
}
func (r testRoleRepo) GetByIDsForShare(context.Context, string, []string) ([]domain.Role, error) {
	return nil, nil
}
func (r testRoleRepo) GetByCode(context.Context, string, string) (domain.Role, error) {
	return domain.Role{}, domain.ErrRoleNotFound
}
func (r testRoleRepo) GetByCodeForUpdate(context.Context, string, string) (domain.Role, error) {
	return domain.Role{}, domain.ErrRoleNotFound
}
func (r testRoleRepo) List(context.Context, string, domain.RoleFilter, domain.ListParams) ([]domain.Role, int64, error) {
	return nil, 0, nil
}
func (r testRoleRepo) Create(context.Context, domain.Role) error { return nil }
func (r testRoleRepo) Update(context.Context, domain.Role) error { return nil }
func (r testRoleRepo) GetPermissions(_ context.Context, roleID string) ([]string, error) {
	return r.permsByRole[roleID], nil
}
func (r testRoleRepo) GetPermissionsByRoleIDs(_ context.Context, roleIDs []string) ([]string, error) {
	var out []string
	for _, id := range roleIDs {
		out = append(out, r.permsByRole[id]...)
	}
	return out, nil
}
func (r testRoleRepo) ReplacePermissions(context.Context, string, []string) error { return nil }
func (r testRoleRepo) CountPermissionsByRoleIDs(_ context.Context, roleIDs []string) (map[string]int, error) {
	out := make(map[string]int, len(roleIDs))
	for _, id := range roleIDs {
		out[id] = len(r.permsByRole[id])
	}
	return out, nil
}
func (r testRoleRepo) ListBuiltinRoles(context.Context) ([]domain.BuiltinRole, error) {
	return nil, nil
}
func (r testRoleRepo) GetBuiltinRolePermissions(context.Context, string) ([]string, error) {
	return nil, nil
}

type testUserRoleRepo struct {
	rolesByUser map[string][]domain.Role
}

func (r testUserRoleRepo) ListByUser(_ context.Context, _, userID string) ([]domain.Role, error) {
	return r.rolesByUser[userID], nil
}
func (r testUserRoleRepo) ListActiveBySubject(_ context.Context, _, userID, _ string) ([]domain.Role, error) {
	return r.rolesByUser[userID], nil
}
func (r testUserRoleRepo) ListByUsers(context.Context, string, []string) (map[string][]domain.Role, error) {
	return nil, nil
}
func (r testUserRoleRepo) ListUsersByRole(context.Context, string, string, domain.ListParams) ([]domain.User, int64, error) {
	return nil, 0, nil
}
func (r testUserRoleRepo) ReplaceUserRoles(context.Context, string, string, []string, *string, time.Time) error {
	return nil
}
func (r testUserRoleRepo) CountActiveOwners(context.Context, string) (int64, error) {
	return 0, nil
}
func (r testUserRoleRepo) CountUsersByRoleIDs(context.Context, string, []string) (map[string]int, error) {
	return map[string]int{}, nil
}
func (r testUserRoleRepo) CountActiveUsersByRole(context.Context, string, string) (int64, error) {
	return 0, nil
}

type fullTestSessionRepo struct {
	testSessionRepo
}

func (r *fullTestSessionRepo) ListActiveByUser(_ context.Context, companyID, userID string, now time.Time, idleTTL time.Duration) ([]domain.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Session
	for _, s := range r.sessions {
		if s.CompanyID == companyID && s.UserID == userID && s.IsActive(now, idleTTL) {
			out = append(out, s)
		}
	}
	return out, nil
}

func (r *fullTestSessionRepo) RevokeByUser(_ context.Context, companyID, userID, reason string, at time.Time, exceptSessionID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, s := range r.sessions {
		if s.CompanyID == companyID && s.UserID == userID && s.RevokedAt == nil && id != exceptSessionID {
			s.RevokedAt = &at
			s.RevokedReason = &reason
			r.sessions[id] = s
		}
	}
	return nil
}

type selfServiceHarness struct {
	app        *fiber.App
	companyID  string
	users      *fullTestUserRepo
	identities *fullTestIdentityRepo
	sessions   *fullTestSessionRepo
	roles      *testRoleRepo
	userRoles  *testUserRoleRepo
}

func newSelfServiceHarness(t *testing.T) *selfServiceHarness {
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
	users := &fullTestUserRepo{testUserRepo: testUserRepo{users: map[string]domain.User{}}}
	identities := &fullTestIdentityRepo{idns: map[string]domain.UserIdentity{}}
	sessions := &fullTestSessionRepo{testSessionRepo: testSessionRepo{sessions: map[string]domain.Session{}}}
	roles := &testRoleRepo{permsByRole: map[string][]string{
		"staff-role": {"org.user.view"},
	}}
	userRoles := &testUserRoleRepo{rolesByUser: map[string][]domain.Role{}}
	perms := testPermRepo{perms: []domain.Permission{
		{Code: "org.user.view"},
		{Code: "org.user.manage"},
	}}

	cache := access.NewCache(time.Minute)
	resolver := access.NewResolver(access.Deps{
		Users:          users,
		Sessions:       sessions,
		Roles:          roles,
		UserRoles:      userRoles,
		Cache:          cache,
		SessionIdleTTL: 7 * 24 * time.Hour,
	})
	guard := middleware.NewGuard(jwtMgr, resolver)

	app := fiber.New()
	api := app.Group("/api/v1")
	require.NoError(t, delivery.Routes(api, &delivery.Deps{
		HTTP: app,
		Config: config.Config{
			HTTP: config.HTTP{AllowedOrigins: []string{"http://localhost:5173"}},
			Auth: config.Auth{
				AccessTokenTTL:     15 * time.Minute,
				SessionIdleTTL:     7 * 24 * time.Hour,
				SessionMaxTTL:      30 * 24 * time.Hour,
				LockoutMaxAttempts: 3,
				LockoutDuration:    15 * time.Minute,
				IPMaxFailures:      50,
				CookieSecure:       true,
			},
		},
		Log:           zap.NewNop(),
		Tx:            &testTx{},
		Audit:         testAudit{},
		Tokens:        jwtMgr,
		Invalidator:   cache,
		Guard:         guard,
		CompanyReader: testCompanyReader{company: domain.CompanyProfile{ID: companyID, Name: "PT Yuli"}},
		Users:         users,
		Identities:    identities,
		Sessions:      sessions,
		LoginAttempts: &testAttemptRepo{},
		Permissions:   perms,
	}))

	return &selfServiceHarness{
		app:        app,
		companyID:  companyID,
		users:      users,
		identities: identities,
		sessions:   sessions,
		roles:      roles,
		userRoles:  userRoles,
	}
}

func (h *selfServiceHarness) addUser(t *testing.T, username, plainPass string, mustChange, isOwner bool) domain.User {
	t.Helper()
	now := time.Now().UTC()
	hash, err := password.HashWithCost(plainPass, 4)
	require.NoError(t, err)

	u := domain.NewUser(h.companyID, "User "+username, username, nil, mustChange, nil, now)
	h.users.users[u.ID] = u
	h.identities.idns[u.ID] = domain.NewPasswordIdentity(h.companyID, u.ID, hash, now)
	if isOwner {
		ownerCode := domain.BuiltinRoleOwner
		h.userRoles.rolesByUser[u.ID] = []domain.Role{{ID: "owner-role", Code: &ownerCode, Status: domain.RoleStatusActive}}
	} else {
		h.userRoles.rolesByUser[u.ID] = []domain.Role{{ID: "staff-role", Status: domain.RoleStatusActive}}
	}
	return u
}

func (h *selfServiceHarness) login(t *testing.T, username, plainPass string) (accessToken string, refreshCookie string) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"identifier": username, "password": plainPass})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.app.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var env struct {
		Data delivery.LoginResultResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&env))
	sc := resp.Header.Get("Set-Cookie")
	cookieVal := strings.Split(strings.TrimPrefix(sc, "refresh_token="), ";")[0]
	return env.Data.AccessToken, cookieVal
}

func TestSelfServiceHTTP_FullFlow85_LoginMeLogoutImmediate401(t *testing.T) {
	t.Parallel()
	h := newSelfServiceHarness(t)
	h.addUser(t, "owner1", "Strong#123", false, true)

	// 1. Login
	token, cookie := h.login(t, "owner1", "Strong#123")

	// 2. GET /auth/me -> 200 with owner full catalog permissions
	meReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+token)
	meResp, err := h.app.Test(meReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, meResp.StatusCode)

	var meEnv struct {
		Data delivery.MeResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(meResp.Body).Decode(&meEnv))
	assert.True(t, meEnv.Data.IsOwner)
	assert.Equal(t, "PT Yuli", meEnv.Data.Company.Name)
	assert.Equal(t, []string{"org.user.view", "org.user.manage"}, meEnv.Data.Permissions)

	// 3. POST /auth/logout -> 200
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	logoutReq.Header.Set("Origin", "http://localhost:5173")
	logoutReq.AddCookie(&http.Cookie{Name: "refresh_token", Value: cookie})
	logoutResp, err := h.app.Test(logoutReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, logoutResp.StatusCode)

	// 4. GET /auth/me with same access token -> 401 immediately
	meAfterReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meAfterReq.Header.Set("Authorization", "Bearer "+token)
	meAfterResp, err := h.app.Test(meAfterReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, meAfterResp.StatusCode)
}

func TestSelfServiceHTTP_MustChangePasswordRules(t *testing.T) {
	t.Parallel()
	h := newSelfServiceHarness(t)
	h.addUser(t, "pending1", "Temp#1234", true, false)

	token, _ := h.login(t, "pending1", "Temp#1234")

	// Allowed: GET /auth/me
	meReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+token)
	meResp, err := h.app.Test(meReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, meResp.StatusCode)

	// Blocked (403 PASSWORD_CHANGE_REQUIRED): PATCH /auth/profile and GET /auth/sessions
	profBody, _ := json.Marshal(map[string]string{"name": "New Name"})
	profReq := httptest.NewRequest(http.MethodPatch, "/api/v1/auth/profile", bytes.NewReader(profBody))
	profReq.Header.Set("Authorization", "Bearer "+token)
	profReq.Header.Set("Content-Type", "application/json")
	profResp, err := h.app.Test(profReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, profResp.StatusCode)

	sessReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/sessions", nil)
	sessReq.Header.Set("Authorization", "Bearer "+token)
	sessResp, err := h.app.Test(sessReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, sessResp.StatusCode)

	// Allowed: PUT /auth/password clears flag and unblocks profile
	pwBody, _ := json.Marshal(map[string]string{
		"current_password": "Temp#1234",
		"new_password":     "NewStrong#9",
	})
	pwReq := httptest.NewRequest(http.MethodPut, "/api/v1/auth/password", bytes.NewReader(pwBody))
	pwReq.Header.Set("Authorization", "Bearer "+token)
	pwReq.Header.Set("Content-Type", "application/json")
	pwResp, err := h.app.Test(pwReq, fiber.TestConfig{Timeout: 10 * time.Second})
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, pwResp.StatusCode)

	// Now PATCH /auth/profile succeeds
	profReq2 := httptest.NewRequest(http.MethodPatch, "/api/v1/auth/profile", bytes.NewReader(profBody))
	profReq2.Header.Set("Authorization", "Bearer "+token)
	profReq2.Header.Set("Content-Type", "application/json")
	profResp2, err := h.app.Test(profReq2)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, profResp2.StatusCode)

	// Allowed for pending user: POST /auth/logout-all
	h.addUser(t, "pending2", "Temp#1234", true, false)
	token2, _ := h.login(t, "pending2", "Temp#1234")
	laReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout-all", nil)
	laReq.Header.Set("Authorization", "Bearer "+token2)
	laResp, err := h.app.Test(laReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, laResp.StatusCode)
	assert.Contains(t, strings.ToLower(laResp.Header.Get("Set-Cookie")), "max-age=0")

	meAfterLA := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meAfterLA.Header.Set("Authorization", "Bearer "+token2)
	meAfterLAResp, err := h.app.Test(meAfterLA)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, meAfterLAResp.StatusCode)
}

func TestSelfServiceHTTP_SessionsAndPasswordErrors(t *testing.T) {
	t.Parallel()
	h := newSelfServiceHarness(t)
	h.addUser(t, "staff1", "Strong#123", false, false)
	h.addUser(t, "staff2", "Strong#123", false, false)

	token1A, _ := h.login(t, "staff1", "Strong#123")
	token1B, _ := h.login(t, "staff1", "Strong#123")
	token2, _ := h.login(t, "staff2", "Strong#123")

	// List sessions for staff1 -> 2 sessions, one current
	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/sessions", nil)
	listReq.Header.Set("Authorization", "Bearer "+token1A)
	listResp, err := h.app.Test(listReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, listResp.StatusCode)

	var listEnv struct {
		Data []delivery.SessionResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(listResp.Body).Decode(&listEnv))
	require.Len(t, listEnv.Data, 2)

	var otherSessionID string
	for _, s := range listEnv.Data {
		if !s.Current {
			otherSessionID = s.ID
		}
	}
	require.NotEmpty(t, otherSessionID)

	// staff2 cannot revoke staff1's session -> 404 NOT_FOUND
	delOtherReq := httptest.NewRequest(http.MethodDelete, "/api/v1/auth/sessions/"+otherSessionID, nil)
	delOtherReq.Header.Set("Authorization", "Bearer "+token2)
	delOtherResp, err := h.app.Test(delOtherReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, delOtherResp.StatusCode)

	// staff1 revokes own session1B -> 200, token1B becomes 401
	delOwnReq := httptest.NewRequest(http.MethodDelete, "/api/v1/auth/sessions/"+otherSessionID, nil)
	delOwnReq.Header.Set("Authorization", "Bearer "+token1A)
	delOwnResp, err := h.app.Test(delOwnReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, delOwnResp.StatusCode)

	check1B := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	check1B.Header.Set("Authorization", "Bearer "+token1B)
	check1BResp, err := h.app.Test(check1B)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, check1BResp.StatusCode)

	// Wrong current password 3x -> 422 CURRENT_PASSWORD_WRONG, then 423 ACCOUNT_LOCKED
	wrongBody, _ := json.Marshal(map[string]string{
		"current_password": "Wrong#123",
		"new_password":     "NewStrong#9",
	})
	for range 3 {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/auth/password", bytes.NewReader(wrongBody))
		req.Header.Set("Authorization", "Bearer "+token1A)
		req.Header.Set("Content-Type", "application/json")
		resp, reqErr := h.app.Test(req)
		require.NoError(t, reqErr)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)

		var errEnv struct {
			Success bool `json:"success"`
			Error   struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&errEnv))
		assert.False(t, errEnv.Success)
		assert.Equal(t, "CURRENT_PASSWORD_WRONG", errEnv.Error.Code)
	}

	lockedReq := httptest.NewRequest(http.MethodPut, "/api/v1/auth/password", bytes.NewReader(wrongBody))
	lockedReq.Header.Set("Authorization", "Bearer "+token1A)
	lockedReq.Header.Set("Content-Type", "application/json")
	lockedResp, err := h.app.Test(lockedReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusLocked, lockedResp.StatusCode)

	var lockedEnv struct {
		Success bool `json:"success"`
		Error   struct {
			Code    string         `json:"code"`
			Details map[string]any `json:"details"`
		} `json:"error"`
	}
	require.NoError(t, json.NewDecoder(lockedResp.Body).Decode(&lockedEnv))
	assert.False(t, lockedEnv.Success)
	assert.Equal(t, "ACCOUNT_LOCKED", lockedEnv.Error.Code)
	lockedUntil, ok := lockedEnv.Error.Details["locked_until"].(string)
	require.True(t, ok)
	_, parseErr := time.Parse(time.RFC3339, lockedUntil)
	assert.NoError(t, parseErr)
}

func TestSelfServiceHTTP_UpdateProfileStaleConflict(t *testing.T) {
	t.Parallel()
	h := newSelfServiceHarness(t)
	h.addUser(t, "staff1", "Strong#123", false, false)
	token, _ := h.login(t, "staff1", "Strong#123")

	h.users.mu.Lock()
	h.users.forceStale = true
	h.users.mu.Unlock()

	body, _ := json.Marshal(map[string]string{"name": "New Name"})
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/auth/profile", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, resp.StatusCode)

	var errEnv struct {
		Success bool `json:"success"`
		Error   struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&errEnv))
	assert.False(t, errEnv.Success)
	assert.Equal(t, "CONFLICT_STALE", errEnv.Error.Code)
}
