package middleware_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

type stubResolver struct {
	fn func(ctx context.Context, s middleware.Subject) (middleware.Access, error)
}

func (r stubResolver) Resolve(ctx context.Context, s middleware.Subject) (middleware.Access, error) {
	return r.fn(ctx, s)
}

func newTestJWTManager(t *testing.T) *jwt.Manager {
	t.Helper()
	priv, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	mgr, err := jwt.NewManager(jwt.Config{
		Issuer:     "https://api.yuli.test",
		Audience:   "yuli-backoffice",
		SigningKey: priv,
	})
	require.NoError(t, err)
	return mgr
}

func issueTestToken(t *testing.T, mgr *jwt.Manager, p jwt.TokenPayload) string {
	t.Helper()
	if p.Duration == 0 {
		p.Duration = 15 * time.Minute
	}
	tok, err := mgr.GenerateToken(p)
	require.NoError(t, err)
	return tok
}

func decodeErrorCode(t *testing.T, resp *http.Response) string {
	t.Helper()
	var body response.Envelope
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.False(t, body.Success)
	require.NotNil(t, body.Error)
	return body.Error.Code
}

func TestAuth_RejectsInvalidTokens(t *testing.T) {
	t.Parallel()

	mgr := newTestJWTManager(t)
	otherKey, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	otherKidMgr, err := jwt.NewManager(jwt.Config{
		Issuer:     "https://api.yuli.test",
		Audience:   "yuli-backoffice",
		SigningKey: otherKey,
	})
	require.NoError(t, err)

	priv, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	primaryMgr, err := jwt.NewManager(jwt.Config{
		Issuer:     "https://api.yuli.test",
		Audience:   "yuli-backoffice",
		SigningKey: priv,
	})
	require.NoError(t, err)
	wrongAudienceMgr, err := jwt.NewManager(jwt.Config{
		Issuer:     "https://api.yuli.test",
		Audience:   "cafe-backoffice",
		SigningKey: priv,
	})
	require.NoError(t, err)

	hs256Token, err := gojwt.NewWithClaims(gojwt.SigningMethodHS256, gojwt.MapClaims{
		"sub": "user-1",
		"iss": "https://api.yuli.test",
		"aud": "yuli-backoffice",
		"exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte("secret"))
	require.NoError(t, err)

	expiredToken, err := gojwt.NewWithClaims(gojwt.SigningMethodRS256, jwt.Claims{
		CompanyID: "comp-1",
		SessionID: "sess-1",
		RegisteredClaims: gojwt.RegisteredClaims{
			Issuer:    "https://api.yuli.test",
			Audience:  gojwt.ClaimStrings{"yuli-backoffice"},
			Subject:   "user-1",
			IssuedAt:  gojwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: gojwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	}).SignedString(priv)
	require.NoError(t, err)
	_ = expiredToken

	// Build expired token WITH valid kid header
	expiredWithKidTok := gojwt.NewWithClaims(gojwt.SigningMethodRS256, jwt.Claims{
		CompanyID: "comp-1",
		SessionID: "sess-1",
		RegisteredClaims: gojwt.RegisteredClaims{
			Issuer:    "https://api.yuli.test",
			Audience:  gojwt.ClaimStrings{"yuli-backoffice"},
			Subject:   "user-1",
			IssuedAt:  gojwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: gojwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	})
	expiredWithKidTok.Header["kid"] = primaryMgr.SigningKeyID()
	expiredWithKid, err := expiredWithKidTok.SignedString(priv)
	require.NoError(t, err)

	unknownKidToken := issueTestToken(t, otherKidMgr, jwt.TokenPayload{
		UserID: "user-1", CompanyID: "comp-1", SessionID: "sess-1",
	})
	wrongAudToken := issueTestToken(t, wrongAudienceMgr, jwt.TokenPayload{
		UserID: "user-1", CompanyID: "comp-1", SessionID: "sess-1",
	})

	resolverCalled := false
	app := fiber.New()
	app.Get("/protected", middleware.Auth(primaryMgr, stubResolver{
		fn: func(_ context.Context, _ middleware.Subject) (middleware.Access, error) {
			resolverCalled = true
			return middleware.Access{Active: true}, nil
		},
	}), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	cases := []struct {
		name   string
		header string
	}{
		{name: "no header", header: ""},
		{name: "basic scheme", header: "Basic dXNlcjpwYXNz"},
		{name: "empty bearer", header: "Bearer   "},
		{name: "malformed token", header: "Bearer not-a-jwt"},
		{name: "wrong algorithm HS256", header: "Bearer " + hs256Token},
		{name: "unknown kid", header: "Bearer " + unknownKidToken},
		{name: "expired token", header: "Bearer " + expiredWithKid},
		{name: "wrong audience", header: "Bearer " + wrongAudToken},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resolverCalled = false
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			resp, err := app.Test(req)
			require.NoError(t, err)
			assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
			assert.Equal(t, "UNAUTHENTICATED", decodeErrorCode(t, resp))
			assert.False(t, resolverCalled)
		})
	}
	_ = mgr
}

func TestAuth_InactiveAndMustChangePassword(t *testing.T) {
	t.Parallel()

	mgr := newTestJWTManager(t)
	tok := issueTestToken(t, mgr, jwt.TokenPayload{
		UserID:    "user-1",
		CompanyID: "comp-1",
		SessionID: "sess-1",
		OutletID:  "outlet-1",
		DeviceID:  "dev-1",
	})

	t.Run("inactive user or revoked session gets 401", func(t *testing.T) {
		app := fiber.New()
		app.Get("/me", middleware.Auth(mgr, stubResolver{
			fn: func(_ context.Context, _ middleware.Subject) (middleware.Access, error) {
				return middleware.Access{Active: false}, nil
			},
		}), func(c fiber.Ctx) error {
			return c.SendStatus(fiber.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/me", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
		assert.Equal(t, "UNAUTHENTICATED", decodeErrorCode(t, resp))
	})

	t.Run("must change password blocked on normal route, allowed with option", func(t *testing.T) {
		resolver := stubResolver{
			fn: func(_ context.Context, _ middleware.Subject) (middleware.Access, error) {
				return middleware.Access{Active: true, MustChangePassword: true}, nil
			},
		}

		app := fiber.New()
		app.Get("/normal", middleware.Auth(mgr, resolver), func(c fiber.Ctx) error {
			return c.SendStatus(fiber.StatusOK)
		})
		app.Post("/change-password", middleware.Auth(mgr, resolver, middleware.AllowPasswordChangePending()), func(c fiber.Ctx) error {
			return c.SendStatus(fiber.StatusOK)
		})

		reqNormal := httptest.NewRequest(http.MethodGet, "/normal", nil)
		reqNormal.Header.Set("Authorization", "Bearer "+tok)
		respNormal, err := app.Test(reqNormal)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusForbidden, respNormal.StatusCode)
		assert.Equal(t, "PASSWORD_CHANGE_REQUIRED", decodeErrorCode(t, respNormal))

		reqAllowed := httptest.NewRequest(http.MethodPost, "/change-password", nil)
		reqAllowed.Header.Set("Authorization", "Bearer "+tok)
		respAllowed, err := app.Test(reqAllowed)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusOK, respAllowed.StatusCode)
	})
}

func TestAuth_PopulatesScopeAndLocals_And_GuardRequirePermission(t *testing.T) {
	t.Parallel()

	mgr := newTestJWTManager(t)
	tok := issueTestToken(t, mgr, jwt.TokenPayload{
		UserID:    "user-1",
		CompanyID: "comp-1",
		SessionID: "sess-1",
		OutletID:  "outlet-9",
		DeviceID:  "device-3",
	})

	var currentAccess middleware.Access
	guard := middleware.NewGuard(mgr, stubResolver{
		fn: func(_ context.Context, _ middleware.Subject) (middleware.Access, error) {
			return currentAccess, nil
		},
	})

	app := fiber.New()
	app.Get("/items", guard.Auth(), guard.RequirePermission("org.user.view", "org.user.manage"), func(c fiber.Ctx) error {
		scope := contextutil.ScopeFrom(c.Context())
		subj, okSubj := middleware.SubjectFrom(c)
		acc, okAcc := middleware.AccessFrom(c)
		assert.True(t, okSubj)
		assert.True(t, okAcc)
		assert.Equal(t, "user-1", scope.UserID)
		assert.Equal(t, "comp-1", scope.CompanyID)
		assert.Equal(t, "outlet-9", scope.OutletID)
		assert.Equal(t, "device-3", scope.DeviceID)
		assert.Equal(t, "sess-1", subj.SessionID)
		assert.True(t, acc.Active)
		return c.SendStatus(fiber.StatusOK)
	})

	// Missing permission -> 403 FORBIDDEN
	currentAccess = middleware.Access{
		Active: true,
		Permissions: map[string]struct{}{
			"org.user.view": {},
		},
	}
	reqMissing := httptest.NewRequest(http.MethodGet, "/items", nil)
	reqMissing.Header.Set("Authorization", "Bearer "+tok)
	respMissing, err := app.Test(reqMissing)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusForbidden, respMissing.StatusCode)
	assert.Equal(t, "FORBIDDEN", decodeErrorCode(t, respMissing))

	// Present permissions -> 200 OK
	currentAccess = middleware.Access{
		Active: true,
		Permissions: map[string]struct{}{
			"org.user.view":   {},
			"org.user.manage": {},
		},
	}
	reqPresent := httptest.NewRequest(http.MethodGet, "/items", nil)
	reqPresent.Header.Set("Authorization", "Bearer "+tok)
	respPresent, err := app.Test(reqPresent)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, respPresent.StatusCode)

	// Owner -> 200 OK even without explicit permission map
	currentAccess = middleware.Access{
		Active:  true,
		IsOwner: true,
	}
	reqOwner := httptest.NewRequest(http.MethodGet, "/items", nil)
	reqOwner.Header.Set("Authorization", "Bearer "+tok)
	respOwner, err := app.Test(reqOwner)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, respOwner.StatusCode)
}
