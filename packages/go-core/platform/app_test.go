package platform_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
)

func testConfig(t *testing.T) config.Config {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Jakarta")
	require.NoError(t, err)

	return config.Config{
		App: config.App{
			Env:             "test",
			Name:            "test-api",
			Timezone:        loc,
			ShutdownTimeout: 2 * time.Second,
		},
		HTTP: config.HTTP{
			Addr:         "127.0.0.1:0",
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 5 * time.Second,
			BodyLimit:    4 * 1024 * 1024,
		},
	}
}

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db, err := database.Open(ctx, config.DB{
		URL:             dsn,
		MaxOpenConns:    5,
		MaxIdleConns:    2,
		ConnMaxLifetime: 5 * time.Minute,
	}, zap.NewNop())
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })

	return db
}

func decodeEnvelope(t *testing.T, resp *http.Response) response.Envelope {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var env response.Envelope
	require.NoError(t, json.Unmarshal(body, &env))
	return env
}

func TestHealthz_AlwaysOK(t *testing.T) {
	t.Parallel()

	app := platform.NewApp(testConfig(t), zap.NewNop(), nil)

	resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodGet, "/healthz", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	env := decodeEnvelope(t, resp)
	assert.True(t, env.Success)
	assert.Equal(t, "ok", env.Message)
	data, ok := env.Data.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "alive", data["status"])
}

func TestReadyz_OKWithDatabase(t *testing.T) {
	db := openTestDB(t)
	app := platform.NewApp(testConfig(t), zap.NewNop(), db)

	resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodGet, "/readyz", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	env := decodeEnvelope(t, resp)
	assert.True(t, env.Success)
	data, ok := env.Data.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "ready", data["status"])
}

func TestReadyz_503WhenDatabaseDown(t *testing.T) {
	t.Run("nil db", func(t *testing.T) {
		t.Parallel()
		app := platform.NewApp(testConfig(t), zap.NewNop(), nil)

		resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodGet, "/readyz", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)

		env := decodeEnvelope(t, resp)
		assert.False(t, env.Success)
		require.NotNil(t, env.Error)
		assert.Equal(t, "NOT_READY", env.Error.Code)
		assert.Equal(t, "database unavailable", env.Error.Message)
	})

	t.Run("closed pool", func(t *testing.T) {
		db := openTestDB(t)
		require.NoError(t, database.Close(db))

		app := platform.NewApp(testConfig(t), zap.NewNop(), db)
		resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodGet, "/readyz", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)

		env := decodeEnvelope(t, resp)
		assert.False(t, env.Success)
		require.NotNil(t, env.Error)
		assert.Equal(t, "NOT_READY", env.Error.Code)
	})
}

func TestErrorHandler_FiberError(t *testing.T) {
	t.Parallel()

	t.Run("unknown route 404", func(t *testing.T) {
		t.Parallel()
		app := platform.NewApp(testConfig(t), zap.NewNop(), nil)

		resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodGet, "/api/v1/does-not-exist", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)

		env := decodeEnvelope(t, resp)
		assert.False(t, env.Success)
		require.NotNil(t, env.Error)
		assert.Equal(t, "HTTP_404", env.Error.Code)
		assert.Equal(t, "Alamat tidak ditemukan", env.Error.Message)
	})

	t.Run("wrong method 405", func(t *testing.T) {
		t.Parallel()
		app := platform.NewApp(testConfig(t), zap.NewNop(), nil)
		app.API.Get("/only-get", func(c fiber.Ctx) error {
			return c.SendStatus(fiber.StatusOK)
		})

		resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodPost, "/api/v1/only-get", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)

		env := decodeEnvelope(t, resp)
		assert.False(t, env.Success)
		require.NotNil(t, env.Error)
		assert.Equal(t, "HTTP_405", env.Error.Code)
		assert.Equal(t, "Alamat tidak ditemukan", env.Error.Message)
	})

	t.Run("timeout 408", func(t *testing.T) {
		t.Parallel()
		app := platform.NewApp(testConfig(t), zap.NewNop(), nil)
		app.API.Get("/timeout", func(_ fiber.Ctx) error {
			return fiber.ErrRequestTimeout
		})

		resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodGet, "/api/v1/timeout", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusRequestTimeout, resp.StatusCode)

		env := decodeEnvelope(t, resp)
		assert.False(t, env.Success)
		require.NotNil(t, env.Error)
		assert.Equal(t, "HTTP_408", env.Error.Code)
		assert.Equal(t, "Waktu permintaan habis", env.Error.Message)
	})

	t.Run("body limit 413", func(t *testing.T) {
		t.Parallel()
		cfg := testConfig(t)
		cfg.HTTP.BodyLimit = 16
		app := platform.NewApp(cfg, zap.NewNop(), nil)
		app.API.Post("/upload", func(c fiber.Ctx) error {
			return c.SendStatus(fiber.StatusOK)
		})

		ln, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		t.Cleanup(func() { _ = app.HTTP.Shutdown() })

		serveErr := make(chan error, 1)
		go func() {
			serveErr <- app.HTTP.Listener(ln, fiber.ListenConfig{
				DisableStartupMessage: true,
			})
		}()

		client := &http.Client{Timeout: 2 * time.Second}
		resp, err := client.Post(
			"http://"+ln.Addr().String()+"/api/v1/upload",
			"application/json",
			strings.NewReader(strings.Repeat("a", 32)),
		)
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, http.StatusRequestEntityTooLarge, resp.StatusCode)

		env := decodeEnvelope(t, resp)
		assert.False(t, env.Success)
		require.NotNil(t, env.Error)
		assert.Equal(t, "HTTP_413", env.Error.Code)
		assert.Equal(t, "Ukuran data terlalu besar", env.Error.Message)

		require.NoError(t, app.HTTP.Shutdown())
		require.NoError(t, <-serveErr)
	})

	t.Run("other 4xx", func(t *testing.T) {
		t.Parallel()
		app := platform.NewApp(testConfig(t), zap.NewNop(), nil)
		app.API.Get("/bad", func(_ fiber.Ctx) error {
			return fiber.ErrBadRequest
		})

		resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodGet, "/api/v1/bad", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

		env := decodeEnvelope(t, resp)
		assert.False(t, env.Success)
		require.NotNil(t, env.Error)
		assert.Equal(t, "HTTP_400", env.Error.Code)
		assert.Equal(t, "Permintaan tidak bisa diproses", env.Error.Message)
	})

	t.Run("5xx fiber error logged with request_id", func(t *testing.T) {
		t.Parallel()
		core, logs := observer.New(zap.ErrorLevel)
		app := platform.NewApp(testConfig(t), zap.New(core), nil)
		app.API.Get("/unavailable", func(_ fiber.Ctx) error {
			return fiber.NewError(fiber.StatusServiceUnavailable, "upstream down")
		})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/unavailable", nil)
		req.Header.Set("X-Request-ID", "req-503-test")
		resp, err := app.HTTP.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)

		env := decodeEnvelope(t, resp)
		assert.False(t, env.Success)
		require.NotNil(t, env.Error)
		assert.Equal(t, "HTTP_503", env.Error.Code)
		assert.Equal(t, "Terjadi kesalahan di server", env.Error.Message)
		assert.NotContains(t, env.Error.Message, "upstream down")

		entries := logs.FilterMessage("unhandled fiber error").All()
		require.Len(t, entries, 1)
		assert.Equal(t, "req-503-test", entries[0].ContextMap()["request_id"])
	})
}

func TestErrorHandler_InternalError(t *testing.T) {
	t.Parallel()

	core, logs := observer.New(zap.ErrorLevel)
	app := platform.NewApp(testConfig(t), zap.New(core), nil)
	app.API.Get("/boom", func(_ fiber.Ctx) error {
		return errors.New("secret postgres connection string leaked")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/boom", nil)
	req.Header.Set("X-Request-ID", "req-500-test")
	resp, err := app.HTTP.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	env := decodeEnvelope(t, resp)
	assert.False(t, env.Success)
	require.NotNil(t, env.Error)
	assert.Equal(t, "INTERNAL_SERVER_ERROR", env.Error.Code)
	assert.Equal(t, "Terjadi kesalahan di server", env.Error.Message)
	assert.NotContains(t, env.Error.Message, "secret")

	entries := logs.FilterMessage("unhandled request error").All()
	require.Len(t, entries, 1)
	assert.Equal(t, "req-500-test", entries[0].ContextMap()["request_id"])
}

func TestRecover_PanicBecomes500(t *testing.T) {
	t.Parallel()

	app := platform.NewApp(testConfig(t), zap.NewNop(), nil)
	app.API.Get("/panic", func(_ fiber.Ctx) error {
		panic("unexpected nil pointer")
	})

	resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodGet, "/api/v1/panic", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	env := decodeEnvelope(t, resp)
	assert.False(t, env.Success)
	require.NotNil(t, env.Error)
	assert.Equal(t, "INTERNAL_SERVER_ERROR", env.Error.Code)
	assert.Equal(t, "Terjadi kesalahan di server", env.Error.Message)
}

func TestRequestID_PropagatedOrGenerated(t *testing.T) {
	t.Parallel()

	app := platform.NewApp(testConfig(t), zap.NewNop(), nil)
	app.API.Get("/reqid", func(c fiber.Ctx) error {
		return response.Success(c, http.StatusOK, "ok", fiber.Map{
			"request_id": contextutil.RequestID(c.Context()),
		})
	})

	t.Run("incoming header echoed", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/reqid", nil)
		req.Header.Set("X-Request-ID", "trace-abc-123")

		resp, err := app.HTTP.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "trace-abc-123", resp.Header.Get("X-Request-ID"))

		env := decodeEnvelope(t, resp)
		data, ok := env.Data.(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "trace-abc-123", data["request_id"])
	})

	t.Run("missing header gets UUID", func(t *testing.T) {
		t.Parallel()
		resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodGet, "/api/v1/reqid", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		gotID := resp.Header.Get("X-Request-ID")
		assert.True(t, idgen.IsValid(gotID), "expected valid UUID, got %q", gotID)

		env := decodeEnvelope(t, resp)
		data, ok := env.Data.(map[string]any)
		require.True(t, ok)
		assert.Equal(t, gotID, data["request_id"])
	})

	t.Run("too long header is replaced with UUID", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/reqid", nil)
		longID := strings.Repeat("a", 101)
		req.Header.Set("X-Request-ID", longID)

		resp, err := app.HTTP.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		gotID := resp.Header.Get("X-Request-ID")
		assert.NotEqual(t, longID, gotID)
		assert.True(t, idgen.IsValid(gotID), "expected valid UUID, got %q", gotID)
	})

	t.Run("unsafe characters header is replaced with UUID", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/reqid", nil)
		unsafeID := "bad\nid;drop=1"
		req.Header.Set("X-Request-ID", unsafeID)

		resp, err := app.HTTP.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		gotID := resp.Header.Get("X-Request-ID")
		assert.NotEqual(t, unsafeID, gotID)
		assert.True(t, idgen.IsValid(gotID), "expected valid UUID, got %q", gotID)
	})
}

func TestNewApp_WiresDependencies(t *testing.T) {
	t.Parallel()

	app := platform.NewApp(testConfig(t), zap.NewNop(), nil)
	assert.NotNil(t, app.Tx)
	assert.NotNil(t, app.Outbox)
	assert.NotNil(t, app.Audit)
	assert.NotNil(t, app.DocNumber)
	assert.NotNil(t, app.HTTP)
	assert.NotNil(t, app.API)

	app.API.Get("/ping", func(c fiber.Ctx) error {
		return response.Success(c, http.StatusOK, "pong", nil)
	})

	resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	env := decodeEnvelope(t, resp)
	assert.True(t, env.Success)
	assert.Equal(t, "pong", env.Message)
}

func TestListen_AlreadyCanceledContext(t *testing.T) {
	t.Parallel()

	app := platform.NewApp(testConfig(t), zap.NewNop(), nil)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan error, 1)
	go func() {
		done <- app.Listen(ctx)
	}()

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("Listen did not return immediately for canceled context")
	}
}

func TestListen_GracefulShutdown(t *testing.T) {
	t.Parallel()

	app := platform.NewApp(testConfig(t), zap.NewNop(), nil)

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- app.Listen(ctx)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-errCh:
		require.NoError(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("Listen did not shut down within timeout")
	}
}

func TestNewApp_TrustedProxies_ClientIP(t *testing.T) {
	t.Parallel()

	// app.HTTP.Test uses 0.0.0.0 as the direct remote address.
	trustedCfg := testConfig(t)
	trustedCfg.HTTP.TrustedProxies = []string{"0.0.0.0/32"}
	trustedApp := platform.NewApp(trustedCfg, zap.NewNop(), nil)
	trustedApp.HTTP.Get("/ip", func(c fiber.Ctx) error {
		return c.SendString(c.IP())
	})

	// Trusted proxy returns the rightmost untrusted client IP.
	req := httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.Header.Set("X-Forwarded-For", "6.6.6.6, 203.0.113.7, 0.0.0.0")
	resp, err := trustedApp.HTTP.Test(req)
	require.NoError(t, err)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, "203.0.113.7", string(body))

	// Non-IP values in X-Forwarded-For are never returned.
	reqSpoof := httptest.NewRequest(http.MethodGet, "/ip", nil)
	reqSpoof.Header.Set("X-Forwarded-For", "spoofed-not-an-ip-xxxx, 0.0.0.0")
	respSpoof, err := trustedApp.HTTP.Test(reqSpoof)
	require.NoError(t, err)
	bodySpoof, err := io.ReadAll(respSpoof.Body)
	require.NoError(t, err)
	_ = respSpoof.Body.Close()
	assert.Equal(t, "0.0.0.0", string(bodySpoof))

	// Untrusted proxy ignores X-Forwarded-For.
	untrustedCfg := testConfig(t)
	untrustedCfg.HTTP.TrustedProxies = []string{"10.0.0.0/8"}
	untrustedApp := platform.NewApp(untrustedCfg, zap.NewNop(), nil)
	untrustedApp.HTTP.Get("/ip", func(c fiber.Ctx) error {
		return c.SendString(c.IP())
	})
	reqUntrusted := httptest.NewRequest(http.MethodGet, "/ip", nil)
	reqUntrusted.Header.Set("X-Forwarded-For", "203.0.113.7")
	respUntrusted, err := untrustedApp.HTTP.Test(reqUntrusted)
	require.NoError(t, err)
	bodyUntrusted, err := io.ReadAll(respUntrusted.Body)
	require.NoError(t, err)
	_ = respUntrusted.Body.Close()
	assert.Equal(t, "0.0.0.0", string(bodyUntrusted))
}
