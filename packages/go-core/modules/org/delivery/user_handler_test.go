package delivery_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/outbox"
)

type testOutbox struct {
	events []outbox.Event
}

func (o *testOutbox) Publish(_ context.Context, e ...outbox.Event) error {
	o.events = append(o.events, e...)
	return nil
}

type userTestUserRepo struct {
	testUserRepo
}

func (r *userTestUserRepo) List(_ context.Context, companyID string, filter domain.UserFilter, params domain.ListParams) ([]domain.User, int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.User
	for _, u := range r.users {
		if u.CompanyID != companyID {
			continue
		}
		if filter.Status != "" && u.Status != filter.Status {
			continue
		}
		out = append(out, u)
	}
	total := int64(len(out))
	start := params.Offset()
	if start >= len(out) {
		return []domain.User{}, total, nil
	}
	end := start + params.PerPage
	if params.PerPage <= 0 || end > len(out) {
		end = len(out)
	}
	return out[start:end], total, nil
}

func (r *userTestUserRepo) Create(_ context.Context, u domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, ex := range r.users {
		if ex.CompanyID == u.CompanyID && ex.Username == u.Username {
			return domain.ErrUsernameTaken
		}
	}
	r.users[u.ID] = u
	return nil
}

func (r *userTestUserRepo) Update(_ context.Context, u domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.users[u.ID]
	if !ok || cur.CompanyID != u.CompanyID {
		return domain.ErrUserNotFound
	}
	if cur.Version != u.Version {
		return domain.ErrConflictStale
	}
	u.Version++
	r.users[u.ID] = u
	return nil
}

type userTestIdentityRepo struct {
	idns map[string]domain.UserIdentity
}

func (r *userTestIdentityRepo) GetByUserAndProvider(_ context.Context, companyID, userID, provider string) (domain.UserIdentity, error) {
	idn, ok := r.idns[userID]
	if !ok || idn.CompanyID != companyID || idn.Provider != provider {
		return domain.UserIdentity{}, domain.ErrIdentityNotFound
	}
	return idn, nil
}
func (r *userTestIdentityRepo) GetByProviderSubject(context.Context, string, string) (domain.UserIdentity, error) {
	return domain.UserIdentity{}, domain.ErrIdentityNotFound
}
func (r *userTestIdentityRepo) Create(_ context.Context, idn domain.UserIdentity) error {
	r.idns[idn.UserID] = idn
	return nil
}
func (r *userTestIdentityRepo) Update(_ context.Context, idn domain.UserIdentity) error {
	r.idns[idn.UserID] = idn
	return nil
}

type userTestRoleRepo struct {
	roles map[string]domain.Role
	perms map[string][]string
}

func (r userTestRoleRepo) GetByID(_ context.Context, companyID, id string) (domain.Role, error) {
	rl, ok := r.roles[id]
	if !ok || rl.CompanyID != companyID {
		return domain.Role{}, domain.ErrRoleNotFound
	}
	return rl, nil
}
func (r userTestRoleRepo) GetByIDForUpdate(ctx context.Context, companyID, id string) (domain.Role, error) {
	return r.GetByID(ctx, companyID, id)
}
func (r userTestRoleRepo) GetByIDsForShare(_ context.Context, companyID string, ids []string) ([]domain.Role, error) {
	var out []domain.Role
	for _, id := range ids {
		if rl, ok := r.roles[id]; ok && rl.CompanyID == companyID {
			out = append(out, rl)
		}
	}
	return out, nil
}
func (r userTestRoleRepo) GetByCode(_ context.Context, companyID, code string) (domain.Role, error) {
	for _, rl := range r.roles {
		if rl.CompanyID == companyID && rl.Code != nil && *rl.Code == code {
			return rl, nil
		}
	}
	return domain.Role{}, domain.ErrRoleNotFound
}
func (r userTestRoleRepo) GetByCodeForUpdate(ctx context.Context, companyID, code string) (domain.Role, error) {
	return r.GetByCode(ctx, companyID, code)
}
func (r userTestRoleRepo) List(context.Context, string, domain.RoleFilter, domain.ListParams) ([]domain.Role, int64, error) {
	return nil, 0, nil
}
func (r userTestRoleRepo) Create(context.Context, domain.Role) error                { return nil }
func (r userTestRoleRepo) Update(context.Context, domain.Role) error                { return nil }
func (r userTestRoleRepo) GetPermissions(_ context.Context, roleID string) ([]string, error) {
	return r.perms[roleID], nil
}
func (r userTestRoleRepo) GetPermissionsByRoleIDs(_ context.Context, roleIDs []string) ([]string, error) {
	var out []string
	for _, id := range roleIDs {
		out = append(out, r.perms[id]...)
	}
	return out, nil
}
func (r userTestRoleRepo) ReplacePermissions(context.Context, string, []string) error { return nil }
func (r userTestRoleRepo) CountPermissionsByRoleIDs(_ context.Context, roleIDs []string) (map[string]int, error) {
	out := make(map[string]int, len(roleIDs))
	for _, id := range roleIDs {
		out[id] = len(r.perms[id])
	}
	return out, nil
}
func (r userTestRoleRepo) ListBuiltinRoles(context.Context) ([]domain.BuiltinRole, error) {
	return nil, nil
}
func (r userTestRoleRepo) GetBuiltinRolePermissions(context.Context, string) ([]string, error) {
	return nil, nil
}

type userTestUserRoleRepo struct {
	roles  userTestRoleRepo
	users  *userTestUserRepo
	byUser map[string][]string
}

func (r *userTestUserRoleRepo) ListByUser(_ context.Context, _ string, userID string) ([]domain.Role, error) {
	var out []domain.Role
	for _, rid := range r.byUser[userID] {
		if rl, ok := r.roles.roles[rid]; ok {
			out = append(out, rl)
		}
	}
	return out, nil
}
func (r *userTestUserRoleRepo) ListActiveBySubject(ctx context.Context, companyID, userID, _ string) ([]domain.Role, error) {
	return r.ListByUser(ctx, companyID, userID)
}
func (r *userTestUserRoleRepo) ListByUsers(_ context.Context, _ string, userIDs []string) (map[string][]domain.Role, error) {
	out := make(map[string][]domain.Role, len(userIDs))
	for _, uid := range userIDs {
		for _, rid := range r.byUser[uid] {
			if rl, ok := r.roles.roles[rid]; ok {
				out[uid] = append(out[uid], rl)
			}
		}
	}
	return out, nil
}
func (r *userTestUserRoleRepo) ListUsersByRole(context.Context, string, string, domain.ListParams) ([]domain.User, int64, error) {
	return nil, 0, nil
}
func (r *userTestUserRoleRepo) ReplaceUserRoles(_ context.Context, _, userID string, roleIDs []string, _ *string, _ time.Time) error {
	r.byUser[userID] = append([]string(nil), roleIDs...)
	return nil
}
func (r *userTestUserRoleRepo) CountUsersByRoleIDs(context.Context, string, []string) (map[string]int, error) {
	return map[string]int{}, nil
}
func (r *userTestUserRoleRepo) CountActiveUsersByRole(context.Context, string, string) (int64, error) {
	return 0, nil
}
func (r *userTestUserRoleRepo) CountActiveOwners(_ context.Context, companyID string) (int64, error) {
	var count int64
	for uid, rids := range r.byUser {
		u, ok := r.users.users[uid]
		if !ok || u.CompanyID != companyID || u.Status != domain.UserStatusActive {
			continue
		}
		for _, rid := range rids {
			if rl, ok := r.roles.roles[rid]; ok && rl.Code != nil && *rl.Code == domain.BuiltinRoleOwner {
				count++
				break
			}
		}
	}
	return count, nil
}

type userTestSessionRepo struct {
	testSessionRepo
}

func (r *userTestSessionRepo) ListActiveByUser(_ context.Context, companyID, userID string, now time.Time, idleTTL time.Duration) ([]domain.Session, error) {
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

func (r *userTestSessionRepo) RevokeByUser(_ context.Context, companyID, userID, reason string, at time.Time, exceptSessionID string) error {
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

func TestUserHTTP_CRUDLifecycleAndPermissions(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	priv, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	jwtMgr, err := jwt.NewManager(jwt.Config{
		Issuer:     "warehouse-api",
		Audience:   "warehouse-api",
		SigningKey: priv,
	})
	require.NoError(t, err)

	companyID := idgen.New()
	ownerCode := domain.BuiltinRoleOwner
	adminCode := domain.BuiltinRoleAdmin
	staffCode := "staff"

	ownerRole := domain.NewRole(companyID, &ownerCode, "Owner", nil, nil, now)
	adminRole := domain.NewRole(companyID, &adminCode, "Admin", nil, nil, now)
	staffRole := domain.NewRole(companyID, &staffCode, "Staff", nil, nil, now)

	roles := userTestRoleRepo{
		roles: map[string]domain.Role{
			ownerRole.ID: ownerRole,
			adminRole.ID: adminRole,
			staffRole.ID: staffRole,
		},
		perms: map[string][]string{
			adminRole.ID: {"org.user.view", "org.user.manage", "org.user.reset_password"},
			staffRole.ID: {},
		},
	}
	users := &userTestUserRepo{testUserRepo: testUserRepo{users: map[string]domain.User{}}}
	idns := &userTestIdentityRepo{idns: map[string]domain.UserIdentity{}}
	sessions := &userTestSessionRepo{testSessionRepo: testSessionRepo{sessions: map[string]domain.Session{}}}
	userRoles := &userTestUserRoleRepo{roles: roles, users: users, byUser: map[string][]string{}}
	obx := &testOutbox{}

	hash, err := password.HashWithCost("Strong#123", 4)
	require.NoError(t, err)

	ownerUser := domain.NewUser(companyID, "Owner", "owner1", nil, false, nil, now)
	adminUser := domain.NewUser(companyID, "Admin", "admin1", nil, false, nil, now)
	staffUser := domain.NewUser(companyID, "Staff", "staff1", nil, false, nil, now)
	for _, u := range []domain.User{ownerUser, adminUser, staffUser} {
		users.users[u.ID] = u
		idns.idns[u.ID] = domain.NewPasswordIdentity(companyID, u.ID, hash, now)
	}
	userRoles.byUser[ownerUser.ID] = []string{ownerRole.ID}
	userRoles.byUser[adminUser.ID] = []string{adminRole.ID}
	userRoles.byUser[staffUser.ID] = []string{staffRole.ID}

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
				LockoutMaxAttempts: 5,
				LockoutDuration:    15 * time.Minute,
				IPMaxFailures:      50,
				CookieSecure:       true,
			},
		},
		Log:           zap.NewNop(),
		Tx:            &testTx{},
		Audit:         testAudit{},
		Outbox:        obx,
		Tokens:        jwtMgr,
		Invalidator:   cache,
		Guard:         guard,
		CompanyReader: testCompanyReader{company: domain.CompanyProfile{ID: companyID, Name: "PT Yuli"}},
		Users:         users,
		Identities:    idns,
		Sessions:      sessions,
		LoginAttempts: &testAttemptRepo{},
		Roles:         roles,
		UserRoles:     userRoles,
	}))

	testCfg := fiber.TestConfig{Timeout: 10 * time.Second}

	loginAs := func(username string) string {
		b, _ := json.Marshal(map[string]string{"identifier": username, "password": "Strong#123"})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		resp, reqErr := app.Test(req, testCfg)
		require.NoError(t, reqErr)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		var env struct {
			Data delivery.LoginResultResponse `json:"data"`
		}
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&env))
		return env.Data.AccessToken
	}

	adminToken := loginAs("admin1")
	staffToken := loginAs("staff1")

	// Staff without org.user.view gets 403 on GET /users, but 200 on GET /users/lookup
	reqDenied := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	reqDenied.Header.Set("Authorization", "Bearer "+staffToken)
	respDenied, err := app.Test(reqDenied, testCfg)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, respDenied.StatusCode)

	reqLookup := httptest.NewRequest(http.MethodGet, "/api/v1/users/lookup", nil)
	reqLookup.Header.Set("Authorization", "Bearer "+staffToken)
	respLookup, err := app.Test(reqLookup, testCfg)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, respLookup.StatusCode)
	var rawLookup struct {
		Data []map[string]any `json:"data"`
	}
	require.NoError(t, json.NewDecoder(respLookup.Body).Decode(&rawLookup))
	require.NotEmpty(t, rawLookup.Data)
	assert.NotContains(t, rawLookup.Data[0], "username")

	// Admin creates a new user -> 201
	createBody, _ := json.Marshal(map[string]any{
		"name":     "Budi",
		"username": "budi.new",
		"role_ids": []string{staffRole.ID},
	})
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(createBody))
	reqCreate.Header.Set("Authorization", "Bearer "+adminToken)
	reqCreate.Header.Set("Content-Type", "application/json")
	respCreate, err := app.Test(reqCreate, testCfg)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, respCreate.StatusCode)

	var createdEnv struct {
		Data delivery.UserWithTemporaryPasswordResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(respCreate.Body).Decode(&createdEnv))
	assert.Len(t, createdEnv.Data.TemporaryPassword, 12)
	newUserID := createdEnv.Data.User.ID

	// Admin cannot deactivate Owner -> 403 OWNER_ONLY
	reqOwnerDeact := httptest.NewRequest(http.MethodPost, "/api/v1/users/"+ownerUser.ID+"/deactivate", nil)
	reqOwnerDeact.Header.Set("Authorization", "Bearer "+adminToken)
	respOwnerDeact, err := app.Test(reqOwnerDeact, testCfg)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, respOwnerDeact.StatusCode)

	// Admin deactivates Budi -> 200 and outbox event emitted
	reqDeact := httptest.NewRequest(http.MethodPost, "/api/v1/users/"+newUserID+"/deactivate", nil)
	reqDeact.Header.Set("Authorization", "Bearer "+adminToken)
	respDeact, err := app.Test(reqDeact, testCfg)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, respDeact.StatusCode)
	require.Len(t, obx.events, 1)
	assert.Equal(t, domain.EventUserDeactivated, obx.events[0].Type)

	// Admin reactivates Budi -> 200
	reqAct := httptest.NewRequest(http.MethodPost, "/api/v1/users/"+newUserID+"/activate", nil)
	reqAct.Header.Set("Authorization", "Bearer "+adminToken)
	respAct, err := app.Test(reqAct, testCfg)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, respAct.StatusCode)

	// Admin resets Budi's password -> 200 with temporary_password
	reqReset := httptest.NewRequest(http.MethodPost, "/api/v1/users/"+newUserID+"/reset-password", nil)
	reqReset.Header.Set("Authorization", "Bearer "+adminToken)
	respReset, err := app.Test(reqReset, testCfg)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, respReset.StatusCode)

	// Invalid UUID on GET /users/not-a-uuid -> 404
	reqBadID := httptest.NewRequest(http.MethodGet, "/api/v1/users/not-a-uuid", nil)
	reqBadID.Header.Set("Authorization", "Bearer "+adminToken)
	respBadID, err := app.Test(reqBadID, testCfg)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, respBadID.StatusCode)

	// BR-CORE-ORG-012: users are never deleted (no DELETE /users/:id route)
	reqDelete := httptest.NewRequest(http.MethodDelete, "/api/v1/users/"+newUserID, nil)
	reqDelete.Header.Set("Authorization", "Bearer "+adminToken)
	respDelete, err := app.Test(reqDelete, testCfg)
	require.NoError(t, err)
	assert.Equal(t, http.StatusMethodNotAllowed, respDelete.StatusCode)

	// BR-CORE-ORG-014: user with must_change_password=true is blocked with PASSWORD_CHANGE_REQUIRED on /users and /users/lookup
	var resetEnv struct {
		Data struct {
			TemporaryPassword string `json:"temporary_password"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(respReset.Body).Decode(&resetEnv))
	budiLoginBody, _ := json.Marshal(map[string]string{
		"identifier": "budi.new",
		"password":   resetEnv.Data.TemporaryPassword,
	})
	reqBudiLogin := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(budiLoginBody))
	reqBudiLogin.Header.Set("Content-Type", "application/json")
	respBudiLogin, err := app.Test(reqBudiLogin, testCfg)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, respBudiLogin.StatusCode)
	var budiLoginEnv struct {
		Data delivery.LoginResultResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(respBudiLogin.Body).Decode(&budiLoginEnv))

	reqPending := httptest.NewRequest(http.MethodGet, "/api/v1/users/lookup", nil)
	reqPending.Header.Set("Authorization", "Bearer "+budiLoginEnv.Data.AccessToken)
	respPending, err := app.Test(reqPending, testCfg)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, respPending.StatusCode)
	var pendingErr struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	require.NoError(t, json.NewDecoder(respPending.Body).Decode(&pendingErr))
	assert.Equal(t, "PASSWORD_CHANGE_REQUIRED", pendingErr.Error.Code)
}
