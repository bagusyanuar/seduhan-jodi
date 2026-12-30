package auth_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/migrations"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/infrastructure"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/auth"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

func TestRefresh_ParallelRace_Postgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	adminSQL, err := sql.Open("pgx", dsn)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	require.NoError(t, adminSQL.PingContext(ctx))

	dbName := "test_org_auth_" + strings.ReplaceAll(idgen.New(), "-", "")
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

	now := time.Now().UTC()
	companyRepo := infrastructure.NewCompanyRepository(db)
	userRepo := infrastructure.NewUserRepository(db)
	sessionRepo := infrastructure.NewSessionRepository(db)

	comp := domain.NewCompany("Yuli", now)
	require.NoError(t, companyRepo.Create(ctx, comp))
	user := domain.NewUser(comp.ID, "Owner", "owner", nil, false, nil, now)
	require.NoError(t, userRepo.Create(ctx, user))

	priv, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	jwtMgr, err := jwt.NewManager(jwt.Config{
		Issuer:     "warehouse-api",
		Audience:   "warehouse-api",
		SigningKey: priv,
	})
	require.NoError(t, err)

	starter := auth.NewSessionStarter(auth.SessionStarterDeps{
		Sessions:       sessionRepo,
		Users:          userRepo,
		Tokens:         jwtMgr,
		AccessTokenTTL: 15 * time.Minute,
		SessionMaxTTL:  30 * 24 * time.Hour,
	})
	initial, err := starter.Start(ctx, comp.ID, user.ID, auth.ClientInfo{IP: "127.0.0.1"})
	require.NoError(t, err)

	refreshUC := auth.NewRefreshUsecase(auth.RefreshDeps{
		Tx:             trx.NewGormManager(db),
		Audit:          audit.NewRecorder(db),
		Sessions:       sessionRepo,
		Users:          userRepo,
		Tokens:         jwtMgr,
		Invalidator:    domain.NoopAccessInvalidator{},
		Log:            zap.NewNop(),
		AccessTokenTTL: 15 * time.Minute,
		SessionIdleTTL: 7 * 24 * time.Hour,
	})

	var (
		wg      sync.WaitGroup
		results = make([]auth.Tokens, 2)
		errs    = make([]error, 2)
	)
	gate := make(chan struct{})
	for i := range 2 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-gate
			results[idx], errs[idx] = refreshUC.Refresh(ctx, initial.RefreshToken)
		}(i)
	}
	close(gate)
	wg.Wait()

	var okCount, supersededCount int
	var rotated string
	for i := range 2 {
		if errs[i] == nil {
			okCount++
			rotated = results[i].RefreshToken
		} else if errors.Is(errs[i], domain.ErrRefreshSuperseded) {
			supersededCount++
		} else {
			t.Fatalf("unexpected error: %v", errs[i])
		}
	}
	assert.Equal(t, 1, okCount)
	assert.Equal(t, 1, supersededCount)

	// Session remains active and rotated token works.
	_, err = refreshUC.Refresh(ctx, rotated)
	require.NoError(t, err)
}
