package platform_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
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

	app := platform.NewApp(testConfig(t), zap.NewNop(), nil)
	app.API.Get("/missing", func(_ fiber.Ctx) error {
		return fiber.ErrNotFound
	})

	resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodGet, "/api/v1/missing", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	env := decodeEnvelope(t, resp)
	assert.False(t, env.Success)
	require.NotNil(t, env.Error)
	assert.Equal(t, "HTTP_404", env.Error.Code)
	assert.Equal(t, fiber.ErrNotFound.Message, env.Error.Message)
}

func TestErrorHandler_InternalError(t *testing.T) {
	t.Parallel()

	app := platform.NewApp(testConfig(t), zap.NewNop(), nil)
	app.API.Get("/boom", func(_ fiber.Ctx) error {
		return errors.New("secret postgres connection string leaked")
	})

	resp, err := app.HTTP.Test(httptest.NewRequest(http.MethodGet, "/api/v1/boom", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	env := decodeEnvelope(t, resp)
	assert.False(t, env.Success)
	require.NotNil(t, env.Error)
	assert.Equal(t, "INTERNAL_SERVER_ERROR", env.Error.Code)
	assert.Equal(t, "internal server error", env.Error.Message)
	assert.NotContains(t, env.Error.Message, "secret")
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
	assert.Equal(t, "internal server error", env.Error.Message)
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
