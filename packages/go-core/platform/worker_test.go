package platform_test

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/migrations"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

// createIsolatedDB creates a temporary database from baseDSN so Worker.Run tests
// do not race with other packages sharing TEST_DATABASE_URL.
// baseDSN must be a postgres:// (or postgresql://) URL whose role has CREATEDB.
func createIsolatedDB(t *testing.T, baseDSN string) string {
	t.Helper()

	u, err := url.Parse(baseDSN)
	require.NoError(t, err)
	require.True(t, (u.Scheme == "postgres" || u.Scheme == "postgresql") && u.Host != "",
		"TEST_DATABASE_URL must be a postgres:// URL with CREATEDB privilege")

	dbName := fmt.Sprintf("test_worker_%d", time.Now().UnixNano())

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

func TestWorker_RunStopsOnCancel(t *testing.T) {
	baseDSN := os.Getenv("TEST_DATABASE_URL")
	if baseDSN == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	dsn := createIsolatedDB(t, baseDSN)

	openCtx, openCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer openCancel()

	cfg := config.Config{
		App: config.App{
			Env:             "development",
			Name:            "test-worker",
			ShutdownTimeout: 2 * time.Second,
		},
		DB: config.DB{
			URL:             dsn,
			MaxOpenConns:    5,
			MaxIdleConns:    2,
			ConnMaxLifetime: 5 * time.Minute,
		},
		Outbox: config.Outbox{
			PollInterval: 20 * time.Millisecond,
			BatchSize:    10,
			MaxAttempts:  3,
			BackoffBase:  10 * time.Millisecond,
			BackoffMax:   50 * time.Millisecond,
		},
	}

	db, err := database.Open(openCtx, cfg.DB, zap.NewNop())
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })

	sqlDB, err := db.DB()
	require.NoError(t, err)
	runner, err := migrate.New(sqlDB, []migrate.Module{migrations.Module("platform")}, zap.NewNop())
	require.NoError(t, err)
	require.NoError(t, runner.Up(openCtx))

	w := platform.NewWorker(cfg, zap.NewNop(), db)

	runCtx, runCancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- w.Run(runCtx)
	}()

	time.Sleep(50 * time.Millisecond)
	runCancel()

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("worker did not stop within timeout after cancel")
	}
}
