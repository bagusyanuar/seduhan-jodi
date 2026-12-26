package database_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
)

func testDatabaseURL(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	return dsn
}

func TestOpen_PingsAndSetsPool(t *testing.T) {
	dsn := testDatabaseURL(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.Open(ctx, config.DB{
		URL:             dsn,
		MaxOpenConns:    12,
		MaxIdleConns:    4,
		ConnMaxLifetime: 5 * time.Minute,
	}, zap.NewNop())
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })

	sqlDB, err := db.DB()
	require.NoError(t, err)
	assert.Equal(t, 12, sqlDB.Stats().MaxOpenConnections)
	require.NoError(t, database.Ping(ctx, db))
}

func TestOpen_BadURL_ErrorHasNoPassword(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := database.Open(ctx, config.DB{
		URL:          "postgres://u:s3cret@127.0.0.1:1/nonexistent?sslmode=disable",
		MaxOpenConns: 5,
		MaxIdleConns: 2,
	}, zap.NewNop())
	require.Error(t, err)
	assert.False(t, strings.Contains(err.Error(), "s3cret"), "error must not leak database password")
}

func TestPing_FailsAfterClose(t *testing.T) {
	dsn := testDatabaseURL(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.Open(ctx, config.DB{
		URL:          dsn,
		MaxOpenConns: 5,
		MaxIdleConns: 2,
	}, zap.NewNop())
	require.NoError(t, err)

	require.NoError(t, database.Close(db))
	err = database.Ping(ctx, db)
	require.Error(t, err)
}
