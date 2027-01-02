package platform_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

var expectedSecurityHeaders = map[string]string{
	"X-Content-Type-Options":       "nosniff",
	"X-Frame-Options":              "DENY",
	"Content-Security-Policy":      "default-src 'none'; frame-ancestors 'none'",
	"Referrer-Policy":              "no-referrer",
	"Cross-Origin-Resource-Policy": "same-site",
}

func assertSecurityHeaders(t *testing.T, resp *http.Response) {
	t.Helper()
	for header, want := range expectedSecurityHeaders {
		assert.Equal(t, want, resp.Header.Get(header), "header %s mismatch", header)
	}
}

func TestSecurityHeaders_OnSuccess(t *testing.T) {
	t.Parallel()

	app := platform.NewApp(testConfig(t), zap.NewNop(), nil)

	resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodGet, "/healthz", nil))
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assertSecurityHeaders(t, resp)
}

func TestSecurityHeaders_OnNotFound(t *testing.T) {
	t.Parallel()

	app := platform.NewApp(testConfig(t), zap.NewNop(), nil)

	resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodGet, "/api/v1/does-not-exist", nil))
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assertSecurityHeaders(t, resp)
}

func TestSecurityHeaders_OnPanic(t *testing.T) {
	t.Parallel()

	app := platform.NewApp(testConfig(t), zap.NewNop(), nil)
	app.API.Get("/panic-headers", func(_ fiber.Ctx) error {
		panic("boom")
	})

	resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodGet, "/api/v1/panic-headers", nil))
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	assertSecurityHeaders(t, resp)
}

func TestSecurityHeaders_WithCORSPreflight(t *testing.T) {
	t.Parallel()

	app := platform.NewApp(testConfig(t), zap.NewNop(), nil)
	app.HTTP.Use(middleware.CORS([]string{"https://app.example.test"}))
	app.API.Get("/items", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/items", nil)
	req.Header.Set("Origin", "https://app.example.test")
	req.Header.Set("Access-Control-Request-Method", "GET")

	resp, err := app.HTTP.Test(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	assert.Equal(t, "https://app.example.test", resp.Header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", resp.Header.Get("Access-Control-Allow-Credentials"))
	assertSecurityHeaders(t, resp)
}
