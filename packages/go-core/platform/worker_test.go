package platform_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
)

func TestWorker_RunStopsOnCancel(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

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
