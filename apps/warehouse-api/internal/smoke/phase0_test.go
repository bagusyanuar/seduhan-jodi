package smoke_test

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/apps/warehouse-api/internal/bootstrap"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

func createIsolatedDB(t *testing.T, baseDSN string) string {
	t.Helper()

	u, err := url.Parse(baseDSN)
	require.NoError(t, err)
	require.True(t, (u.Scheme == "postgres" || u.Scheme == "postgresql") && u.Host != "",
		"TEST_DATABASE_URL must be a postgres:// URL with CREATEDB privilege")

	dbName := fmt.Sprintf("test_warehouse_smoke_%d", time.Now().UnixNano())

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	adminDB, err := database.Open(ctx, config.DB{
		URL:             baseDSN,
		MaxOpenConns:    2,
		MaxIdleConns:    1,
		ConnMaxLifetime: time.Minute,
	}, zap.NewNop())
	require.NoError(t, err)

	require.NoError(t, adminDB.WithContext(ctx).Exec("CREATE DATABASE "+dbName).Error)
	t.Cleanup(func() {
		dropCtx, dropCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer dropCancel()
		_ = adminDB.WithContext(dropCtx).Exec("DROP DATABASE IF EXISTS " + dbName + " WITH (FORCE)").Error
		_ = database.Close(adminDB)
	})

	u.Path = "/" + dbName
	return u.String()
}

func writeTestRSAKey(t *testing.T) string {
	t.Helper()

	priv, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)

	pemBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(priv),
	})

	keyPath := filepath.Join(t.TempDir(), "jwt-private.pem")
	require.NoError(t, os.WriteFile(keyPath, pemBytes, 0o600))
	return keyPath
}

func doJSONRequest(t *testing.T, app *platform.App, method, target, token string, body any) (int, response.Envelope, json.RawMessage) {
	t.Helper()

	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		require.NoError(t, err)
	}

	req := httptest.NewRequest(method, target, bytes.NewReader(payload))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := app.HTTP.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	var raw struct {
		Success bool            `json:"success"`
		Message string          `json:"message,omitempty"`
		Data    json.RawMessage `json:"data"`
		Meta    *response.Meta  `json:"meta,omitempty"`
		Error   *response.Error `json:"error,omitempty"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&raw))

	return resp.StatusCode, response.Envelope{
		Success: raw.Success,
		Message: raw.Message,
		Meta:    raw.Meta,
		Error:   raw.Error,
	}, raw.Data
}

func TestPhase0Smoke(t *testing.T) {
	baseDSN := os.Getenv("TEST_DATABASE_URL")
	if baseDSN == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	dsn := createIsolatedDB(t, baseDSN)
	keyPath := writeTestRSAKey(t)

	env := map[string]string{
		"APP_ENV":                   "development",
		"APP_NAME":                  "warehouse-api-smoke",
		"DATABASE_URL":              dsn,
		"AUTH_JWT_PRIVATE_KEY_FILE": keyPath,
		"AUTH_COOKIE_SECURE":        "false",
	}
	cfg, err := config.LoadFrom(func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	})
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.Open(ctx, cfg.DB, zap.NewNop())
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })

	sqlDB, err := db.DB()
	require.NoError(t, err)
	runner, err := migrate.New(sqlDB, bootstrap.Migrations(), zap.NewNop())
	require.NoError(t, err)
	require.NoError(t, runner.Up(ctx))

	setupRes, err := org.RunSetup(ctx, db, bootstrap.OrgOptions(), org.SetupInput{
		CompanyName:   "Yuli",
		LocationCode:  "GDG",
		LocationName:  "Gudang Utama",
		LocationType:  bootstrap.OrgOptions().LocationType,
		OwnerName:     "Owner",
		OwnerUsername: "owner",
	})
	require.NoError(t, err)
	require.NotEmpty(t, setupRes.TemporaryPassword)

	app := platform.NewApp(cfg, zap.NewNop(), db)
	require.NoError(t, bootstrap.Register(app))

	var accessToken string

	t.Run("login with temporary password", func(t *testing.T) {
		status, envResp, data := doJSONRequest(t, app, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
			"identifier": "owner",
			"password":   setupRes.TemporaryPassword,
		})
		require.Equal(t, http.StatusOK, status)
		require.True(t, envResp.Success)

		var loginData struct {
			AccessToken string `json:"access_token"`
			TokenType   string `json:"token_type"`
			User        struct {
				ID                 string `json:"id"`
				Username           string `json:"username"`
				MustChangePassword bool   `json:"must_change_password"`
			} `json:"user"`
		}
		require.NoError(t, json.Unmarshal(data, &loginData))
		require.NotEmpty(t, loginData.AccessToken)
		require.Equal(t, "Bearer", loginData.TokenType)
		require.Equal(t, setupRes.OwnerID, loginData.User.ID)
		require.Equal(t, "owner", loginData.User.Username)
		require.True(t, loginData.User.MustChangePassword)

		accessToken = loginData.AccessToken
	})

	t.Run("change temporary password", func(t *testing.T) {
		status, envResp, _ := doJSONRequest(t, app, http.MethodPut, "/api/v1/auth/password", accessToken, map[string]string{
			"current_password": setupRes.TemporaryPassword,
			"new_password":     "NewStrongPass!23",
		})
		require.Equal(t, http.StatusOK, status)
		require.True(t, envResp.Success)
	})

	t.Run("get current user profile", func(t *testing.T) {
		status, envResp, data := doJSONRequest(t, app, http.MethodGet, "/api/v1/auth/me", accessToken, nil)
		require.Equal(t, http.StatusOK, status)
		require.True(t, envResp.Success)

		var meData struct {
			User struct {
				ID                 string `json:"id"`
				Username           string `json:"username"`
				MustChangePassword bool   `json:"must_change_password"`
			} `json:"user"`
			Company struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"company"`
			IsOwner bool `json:"is_owner"`
		}
		require.NoError(t, json.Unmarshal(data, &meData))
		require.Equal(t, setupRes.OwnerID, meData.User.ID)
		require.Equal(t, "owner", meData.User.Username)
		require.False(t, meData.User.MustChangePassword)
		require.Equal(t, setupRes.CompanyID, meData.Company.ID)
		require.True(t, meData.IsOwner)
	})

	t.Run("list users with pagination", func(t *testing.T) {
		status, envResp, data := doJSONRequest(t, app, http.MethodGet, "/api/v1/users?per_page=1", accessToken, nil)
		require.Equal(t, http.StatusOK, status)
		require.True(t, envResp.Success)
		require.NotNil(t, envResp.Meta)
		require.NotNil(t, envResp.Meta.Pagination)
		require.Equal(t, 1, envResp.Meta.Pagination.Page)
		require.Equal(t, 1, envResp.Meta.Pagination.PerPage)
		require.Equal(t, int64(1), envResp.Meta.Pagination.TotalData)
		require.Equal(t, 1, envResp.Meta.Pagination.TotalPages)

		var users []json.RawMessage
		require.NoError(t, json.Unmarshal(data, &users))
		require.Len(t, users, 1)
	})

	t.Run("unauthenticated request returns standard error shape", func(t *testing.T) {
		status, envResp, _ := doJSONRequest(t, app, http.MethodGet, "/api/v1/users", "", nil)
		require.Equal(t, http.StatusUnauthorized, status)
		require.False(t, envResp.Success)
		require.NotNil(t, envResp.Error)
		require.Equal(t, "UNAUTHENTICATED", envResp.Error.Code)
		require.NotEmpty(t, envResp.Error.Message)
	})
}
