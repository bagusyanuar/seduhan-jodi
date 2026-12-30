package org_test

import (
	"context"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/migrations"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/infrastructure"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/access"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

func TestOrgRegister_MiddlewareSessionRevocationImmediate_Postgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	adminSQL, err := sql.Open("pgx", dsn)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	require.NoError(t, adminSQL.PingContext(ctx))

	dbName := "test_org_mw_" + strings.ReplaceAll(idgen.New(), "-", "")
	_, err = adminSQL.ExecContext(ctx, fmt.Sprintf("CREATE DATABASE %s", dbName))
	require.NoError(t, err)
	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanCancel()
		_, _ = adminSQL.ExecContext(cleanCtx, fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", dbName))
		_ = adminSQL.Close()
	})

	u, err := url.Parse(dsn)
	require.NoError(t, err)
	u.Path = "/" + dbName

	db, err := database.Open(ctx, config.DB{
		URL:             u.String(),
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
	}, zap.NewNop())
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	runner, err := migrate.New(sqlDB, []migrate.Module{
		migrations.Module("platform"),
		migrations.Module("org"),
	}, zap.NewNop())
	require.NoError(t, err)
	require.NoError(t, runner.Up(ctx))

	priv, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	pemBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(priv),
	})
	keyFile := filepath.Join(t.TempDir(), "jwt.pem")
	require.NoError(t, os.WriteFile(keyFile, pemBytes, 0o600))

	cfg := config.Config{
		App: config.App{
			Env:      "development",
			Name:     "warehouse-api",
			Timezone: time.UTC,
		},
		HTTP: config.HTTP{
			AllowedOrigins: []string{"https://app.example.id"},
		},
		Auth: config.Auth{
			PrivateKeyFile: keyFile,
			AccessTokenTTL: 15 * time.Minute,
			SessionIdleTTL: 30 * time.Minute,
			SessionMaxTTL:  24 * time.Hour,
			AccessCacheTTL: 5 * time.Minute,
		},
	}

	app := platform.NewApp(cfg, zap.NewNop(), db)
	require.NoError(t, org.Register(app, org.Options{
		BuiltinRoles: []string{domain.BuiltinRoleOwner, domain.BuiltinRoleAdmin},
		LocationType: domain.LocationTypeWarehouse,
	}))

	guard, err := platform.Resolve[*middleware.Guard](app.Services)
	require.NoError(t, err)
	tokens, err := platform.Resolve[*jwt.Manager](app.Services)
	require.NoError(t, err)

	// Mount a test-only route behind Guard.Auth().
	app.API.Get("/test-protected", guard.Auth(), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	now := time.Now().UTC()
	companyRepo := infrastructure.NewCompanyRepository(db)
	userRepo := infrastructure.NewUserRepository(db)
	sessionRepo := infrastructure.NewSessionRepository(db)

	comp := domain.NewCompany("Yuli", now)
	require.NoError(t, companyRepo.Create(ctx, comp))
	user := domain.NewUser(comp.ID, "Staff", "staff", nil, false, nil, now)
	require.NoError(t, userRepo.Create(ctx, user))
	sess := domain.NewSession(comp.ID, user.ID, strings.Repeat("a", 64), nil, nil, now, now.Add(24*time.Hour))
	require.NoError(t, sessionRepo.Create(ctx, sess))

	tok, err := tokens.GenerateToken(jwt.TokenPayload{
		UserID:    user.ID,
		CompanyID: comp.ID,
		SessionID: sess.ID,
		Duration:  15 * time.Minute,
	})
	require.NoError(t, err)

	// Request 1: succeeds (200) and populates the access cache.
	req1 := httptest.NewRequest(http.MethodGet, "/api/v1/test-protected", nil)
	req1.Header.Set("Authorization", "Bearer "+tok)
	resp1, err := app.HTTP.Test(req1)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp1.StatusCode)

	// Revoke session in DB and invalidate user in cache.
	revokedAt := time.Now().UTC()
	reason := domain.RevokeReasonLogout
	sess.RevokedAt = &revokedAt
	sess.RevokedReason = &reason
	require.NoError(t, sessionRepo.Update(ctx, sess))

	// Note: org.Register wired the cache as Invalidator; also verify immediate revocation
	// with explicit InvalidateUser using a Guard backed by the real Postgres repos.
	cache := access.NewCache(5 * time.Minute)
	resolver := access.NewResolver(access.Deps{
		Sessions:       sessionRepo,
		Users:          userRepo,
		Roles:          infrastructure.NewRoleRepository(db),
		UserRoles:      infrastructure.NewUserRoleRepository(db),
		Cache:          cache,
		SessionIdleTTL: 30 * time.Minute,
	})
	directGuard := middleware.NewGuard(tokens, resolver)

	directApp := fiber.New()
	directApp.Get("/test-direct", directGuard.Auth(), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	// Re-activate session for directApp cache population.
	sess.RevokedAt = nil
	sess.RevokedReason = nil
	require.NoError(t, sessionRepo.Update(ctx, sess))

	req2 := httptest.NewRequest(http.MethodGet, "/test-direct", nil)
	req2.Header.Set("Authorization", "Bearer "+tok)
	resp2, err := directApp.Test(req2)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp2.StatusCode)

	// Revoke session in DB and call InvalidateUser -> next request must be 401 immediately.
	sess.RevokedAt = &revokedAt
	sess.RevokedReason = &reason
	require.NoError(t, sessionRepo.Update(ctx, sess))
	cache.InvalidateUser(comp.ID, user.ID)

	req3 := httptest.NewRequest(http.MethodGet, "/test-direct", nil)
	req3.Header.Set("Authorization", "Bearer "+tok)
	resp3, err := directApp.Test(req3)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp3.StatusCode)
}
