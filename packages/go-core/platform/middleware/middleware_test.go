package middleware_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

func TestAccess_Has(t *testing.T) {
	t.Parallel()

	owner := middleware.Access{IsOwner: true}
	assert.True(t, owner.Has("anything.at.all"))

	staff := middleware.Access{
		Permissions: map[string]struct{}{
			"org.user.view": {},
		},
	}
	assert.True(t, staff.Has("org.user.view"))
	assert.False(t, staff.Has("org.user.manage"))
}

func TestCORS(t *testing.T) {
	t.Parallel()

	app := fiber.New()
	app.Use(middleware.CORS([]string{"https://app.example.id"}))
	app.Get("/ping", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "https://app.example.id")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, "https://app.example.id", resp.Header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", resp.Header.Get("Access-Control-Allow-Credentials"))
	assert.Contains(t, resp.Header.Get("Access-Control-Expose-Headers"), "X-Request-ID")

	reqPreflight := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	reqPreflight.Header.Set("Origin", "https://app.example.id")
	reqPreflight.Header.Set("Access-Control-Request-Method", http.MethodPost)
	respPreflight, err := app.Test(reqPreflight)
	require.NoError(t, err)
	assert.Equal(t, "https://app.example.id", respPreflight.Header.Get("Access-Control-Allow-Origin"))
	assert.Contains(t, respPreflight.Header.Get("Access-Control-Expose-Headers"), "X-Request-ID")

	reqBad := httptest.NewRequest(http.MethodGet, "/ping", nil)
	reqBad.Header.Set("Origin", "https://evil.example.id")
	respBad, err := app.Test(reqBad)
	require.NoError(t, err)
	assert.Empty(t, respBad.Header.Get("Access-Control-Allow-Origin"))
}

func TestRequireOrigin(t *testing.T) {
	t.Parallel()

	app := fiber.New()
	app.Post("/refresh", middleware.RequireOrigin([]string{"https://app.example.id"}), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	// Allowed
	req := httptest.NewRequest(http.MethodPost, "/refresh", nil)
	req.Header.Set("Origin", "https://app.example.id")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	// Disallowed
	reqBad := httptest.NewRequest(http.MethodPost, "/refresh", nil)
	reqBad.Header.Set("Origin", "https://evil.example.id")
	respBad, err := app.Test(reqBad)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusForbidden, respBad.StatusCode)

	var body response.Envelope
	require.NoError(t, json.NewDecoder(respBad.Body).Decode(&body))
	require.NotNil(t, body.Error)
	assert.Equal(t, "ORIGIN_NOT_ALLOWED", body.Error.Code)

	// Missing Origin
	reqMissing := httptest.NewRequest(http.MethodPost, "/refresh", nil)
	respMissing, err := app.Test(reqMissing)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusForbidden, respMissing.StatusCode)
}
