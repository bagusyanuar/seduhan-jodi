package delivery_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/delivery"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/limiter"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/password"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

type testTx struct{ mu sync.Mutex }

func (t *testTx) Execute(ctx context.Context, fn func(context.Context) error) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return fn(ctx)
}

type testAudit struct{}

func (testAudit) Record(ctx context.Context, _ audit.Entry) error {
	if contextutil.CompanyID(ctx) == "" {
		return audit.ErrNoCompany
	}
	return nil
}

type testCompanyReader struct{ company domain.CompanyProfile }

func (r testCompanyReader) Default(context.Context) (domain.CompanyProfile, error) {
	return r.company, nil
}
func (r testCompanyReader) Get(context.Context, string) (domain.CompanyProfile, error) {
	return r.company, nil
}
func (r testCompanyReader) TaxStatus(context.Context, string) (domain.TaxStatus, error) {
	return domain.TaxStatus{}, nil
}

type testUserRepo struct {
	mu    sync.Mutex
	users map[string]domain.User
}

func (r *testUserRepo) GetByID(_ context.Context, companyID, id string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[id]
	if !ok || u.CompanyID != companyID {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}
func (r *testUserRepo) GetByIDs(context.Context, string, []string) ([]domain.User, error) {
	return nil, nil
}
func (r *testUserRepo) GetByUsername(_ context.Context, companyID, username string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	norm := domain.NormalizeUsername(username)
	for _, u := range r.users {
		if u.CompanyID == companyID && u.Username == norm {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}
func (r *testUserRepo) GetByEmail(_ context.Context, companyID, email string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	norm := domain.NormalizeEmail(email)
	for _, u := range r.users {
		if u.CompanyID == companyID && u.Email != nil && *u.Email == norm {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}
func (r *testUserRepo) List(context.Context, string, domain.UserFilter, domain.ListParams) ([]domain.User, int64, error) {
	return nil, 0, nil
}
func (r *testUserRepo) Create(context.Context, domain.User) error { return nil }
func (r *testUserRepo) Update(context.Context, domain.User) error { return nil }
func (r *testUserRepo) UpdateLastLogin(_ context.Context, companyID, userID string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[userID]
	if !ok || u.CompanyID != companyID {
		return domain.ErrUserNotFound
	}
	u.LastLoginAt = &at
	r.users[userID] = u
	return nil
}

type testIdentityRepo struct{ idn domain.UserIdentity }

func (r testIdentityRepo) GetByUserAndProvider(_ context.Context, companyID, userID, provider string) (domain.UserIdentity, error) {
	if r.idn.CompanyID == companyID && r.idn.UserID == userID && r.idn.Provider == provider {
		return r.idn, nil
	}
	return domain.UserIdentity{}, domain.ErrIdentityNotFound
}
func (r testIdentityRepo) GetByProviderSubject(context.Context, string, string) (domain.UserIdentity, error) {
	return domain.UserIdentity{}, domain.ErrIdentityNotFound
}
func (r testIdentityRepo) Create(context.Context, domain.UserIdentity) error { return nil }
func (r testIdentityRepo) Update(context.Context, domain.UserIdentity) error { return nil }

type testSessionRepo struct {
	mu       sync.Mutex
	sessions map[string]domain.Session
}

func (r *testSessionRepo) GetByID(_ context.Context, companyID, id string) (domain.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.sessions[id]
	if !ok || s.CompanyID != companyID {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return s, nil
}
func (r *testSessionRepo) GetByIDForUpdate(_ context.Context, id string) (domain.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.sessions[id]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return s, nil
}
func (r *testSessionRepo) ListActiveByUser(context.Context, string, string, time.Time, time.Duration) ([]domain.Session, error) {
	return nil, nil
}
func (r *testSessionRepo) Create(_ context.Context, s domain.Session) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sessions[s.ID] = s
	return nil
}
func (r *testSessionRepo) Update(_ context.Context, s domain.Session) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.sessions[s.ID]; !ok {
		return domain.ErrSessionNotFound
	}
	r.sessions[s.ID] = s
	return nil
}
func (r *testSessionRepo) RevokeByUser(context.Context, string, string, string, time.Time, string) error {
	return nil
}

type testAttemptRepo struct{}

func (testAttemptRepo) Create(context.Context, domain.LoginAttempt) error { return nil }
func (testAttemptRepo) List(context.Context, string, domain.LoginAttemptFilter, domain.ListParams) ([]domain.LoginAttempt, int64, error) {
	return nil, 0, nil
}

func setupAuthTestApp(t *testing.T) (*fiber.App, string, string) {
	t.Helper()
	priv, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	jwtMgr, err := jwt.NewManager(jwt.Config{
		Issuer:     "warehouse-api",
		Audience:   "warehouse-api",
		SigningKey: priv,
	})
	require.NoError(t, err)

	now := time.Now().UTC()
	companyID := idgen.New()
	email := "owner@yuli.id"
	user := domain.NewUser(companyID, "Owner", "owner", &email, false, nil, now)
	pw := "Secret#123"
	hash, err := password.HashWithCost(pw, 4)
	require.NoError(t, err)

	app := fiber.New()
	api := app.Group("/api/v1")

	err = delivery.Routes(api, &delivery.Deps{
		HTTP: app,
		Config: config.Config{
			HTTP: config.HTTP{
				AllowedOrigins: []string{"http://localhost:5173"},
			},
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
		Tokens:        jwtMgr,
		Invalidator:   domain.NoopAccessInvalidator{},
		Guard:         middleware.NewGuard(jwtMgr, nil),
		Limiter:       limiter.NewMemoryRateLimiter(),
		Users:         &testUserRepo{users: map[string]domain.User{user.ID: user}},
		Identities:    testIdentityRepo{idn: domain.NewPasswordIdentity(companyID, user.ID, hash, now)},
		Sessions:      &testSessionRepo{sessions: make(map[string]domain.Session)},
		LoginAttempts: testAttemptRepo{},
		CompanyReader: testCompanyReader{company: domain.CompanyProfile{ID: companyID, Name: "Yuli"}},
	})
	require.NoError(t, err)

	return app, "owner", pw
}

func TestAuthHTTP_LoginRefreshLogoutAndJWKS(t *testing.T) {
	app, username, pw := setupAuthTestApp(t)

	// 1. JWKS
	jwksReq := httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil)
	jwksResp, err := app.Test(jwksReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, jwksResp.StatusCode)
	assert.Equal(t, "public, max-age=300", jwksResp.Header.Get("Cache-Control"))

	// 2. Login success & cookie attributes
	body, _ := json.Marshal(map[string]string{"identifier": username, "password": pw})
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	loginReq.Header.Set("Content-Type", "application/json")
	loginResp, err := app.Test(loginReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, loginResp.StatusCode)

	setCookie := loginResp.Header.Get("Set-Cookie")
	setCookieLower := strings.ToLower(setCookie)
	assert.Contains(t, setCookieLower, "refresh_token=")
	assert.Contains(t, setCookieLower, "httponly")
	assert.Contains(t, setCookieLower, "secure")
	assert.Contains(t, setCookieLower, "samesite=strict")
	assert.Contains(t, setCookieLower, "path=/api/v1/auth")

	var loginEnv struct {
		Success bool                         `json:"success"`
		Data    delivery.LoginResultResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(loginResp.Body).Decode(&loginEnv))
	assert.True(t, loginEnv.Success)
	assert.NotEmpty(t, loginEnv.Data.AccessToken)
	assert.Equal(t, "Bearer", loginEnv.Data.TokenType)
	assert.NotContains(t, setCookie, loginEnv.Data.AccessToken)

	// Extract cookie value
	cookieVal := strings.Split(strings.TrimPrefix(setCookie, "refresh_token="), ";")[0]

	// 3. Origin rejected on refresh & logout
	badOriginRefresh := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	badOriginRefresh.Header.Set("Origin", "https://evil.example")
	badOriginRefresh.AddCookie(&http.Cookie{Name: "refresh_token", Value: cookieVal})
	badResp, err := app.Test(badOriginRefresh)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, badResp.StatusCode)

	badOriginLogout := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	badOriginLogout.AddCookie(&http.Cookie{Name: "refresh_token", Value: cookieVal})
	badLogoutResp, err := app.Test(badOriginLogout)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, badLogoutResp.StatusCode)

	// 4. Parallel refresh: one 200, one 409 REFRESH_SUPERSEDED (cookie NOT cleared on 409)
	var (
		wg        sync.WaitGroup
		responses = make([]*http.Response, 2)
	)
	for i := range 2 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
			req.Header.Set("Origin", "http://localhost:5173")
			req.AddCookie(&http.Cookie{Name: "refresh_token", Value: cookieVal})
			responses[idx], _ = app.Test(req)
		}(i)
	}
	wg.Wait()

	var code200, code409 int
	var rotatedCookie string
	for _, r := range responses {
		switch r.StatusCode {
		case http.StatusOK:
			code200++
			sc := r.Header.Get("Set-Cookie")
			rotatedCookie = strings.Split(strings.TrimPrefix(sc, "refresh_token="), ";")[0]
		case http.StatusConflict:
			code409++
			assert.Empty(t, r.Header.Get("Set-Cookie"), "409 REFRESH_SUPERSEDED must not clear cookie")
		default:
			t.Fatalf("unexpected status %d", r.StatusCode)
		}
	}
	assert.Equal(t, 1, code200)
	assert.Equal(t, 1, code409)

	// 5. Logout with current cookie -> 200 and Max-Age=0
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	logoutReq.Header.Set("Origin", "http://localhost:5173")
	logoutReq.AddCookie(&http.Cookie{Name: "refresh_token", Value: rotatedCookie})
	logoutResp, err := app.Test(logoutReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, logoutResp.StatusCode)
	logoutCookie := strings.ToLower(logoutResp.Header.Get("Set-Cookie"))
	assert.Contains(t, logoutCookie, "max-age=0")
	assert.Contains(t, logoutCookie, "path=/api/v1/auth")

	// 6. Logout with no cookie -> 200 and Max-Age=0
	emptyLogoutReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	emptyLogoutReq.Header.Set("Origin", "http://localhost:5173")
	emptyLogoutResp, err := app.Test(emptyLogoutReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, emptyLogoutResp.StatusCode)
	assert.Contains(t, strings.ToLower(emptyLogoutResp.Header.Get("Set-Cookie")), "max-age=0")

	// 7. Login error mappings: 400 INVALID_BODY, 422 VALIDATION_ERROR, 401 INVALID_CREDENTIALS, 423 ACCOUNT_LOCKED
	badBodyReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader("{bad"))
	badBodyReq.Header.Set("Content-Type", "application/json")
	badBodyResp, err := app.Test(badBodyReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, badBodyResp.StatusCode)

	invalidReqBody, _ := json.Marshal(map[string]string{"identifier": "ab", "password": ""})
	valReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(invalidReqBody))
	valReq.Header.Set("Content-Type", "application/json")
	valResp, err := app.Test(valReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnprocessableEntity, valResp.StatusCode)

	wrongBody, _ := json.Marshal(map[string]string{"identifier": username, "password": "Wrong#123"})
	for range 5 {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(wrongBody))
		req.Header.Set("Content-Type", "application/json")
		resp, reqErr := app.Test(req)
		require.NoError(t, reqErr)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	}
	lockedReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(wrongBody))
	lockedReq.Header.Set("Content-Type", "application/json")
	lockedResp, err := app.Test(lockedReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusLocked, lockedResp.StatusCode)
	var lockedEnv struct {
		Error struct {
			Code    string         `json:"code"`
			Details map[string]any `json:"details"`
		} `json:"error"`
	}
	require.NoError(t, json.NewDecoder(lockedResp.Body).Decode(&lockedEnv))
	assert.Equal(t, "ACCOUNT_LOCKED", lockedEnv.Error.Code)
	assert.NotEmpty(t, lockedEnv.Error.Details["locked_until"])
}

type failingSessionRepo struct {
	testSessionRepo
}

func (r *failingSessionRepo) GetByIDForUpdate(context.Context, string) (domain.Session, error) {
	return domain.Session{}, errors.New("db timeout")
}

func TestAuthHTTP_LogoutClearsCookieOnStoreError(t *testing.T) {
	priv, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	jwtMgr, err := jwt.NewManager(jwt.Config{
		Issuer:     "warehouse-api",
		Audience:   "warehouse-api",
		SigningKey: priv,
	})
	require.NoError(t, err)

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
		Log:         zap.NewNop(),
		Tx:          &testTx{},
		Audit:       testAudit{},
		Tokens:      jwtMgr,
		Invalidator: domain.NoopAccessInvalidator{},
		Guard:       middleware.NewGuard(jwtMgr, nil),
		Sessions:    &failingSessionRepo{},
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: idgen.New() + ".secret"})
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, strings.ToLower(resp.Header.Get("Set-Cookie")), "max-age=0")
}

func TestRoutes_RequiresGuard(t *testing.T) {
	t.Parallel()
	app := fiber.New()
	err := delivery.Routes(app.Group("/api/v1"), &delivery.Deps{
		Config: config.Config{
			Auth: config.Auth{LockoutDuration: time.Minute},
		},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Guard")
}
