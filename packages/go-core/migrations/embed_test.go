package migrations_test

import (
	"context"
	"database/sql"
	"io/fs"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/migrations"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

func TestModule_Platform(t *testing.T) {
	t.Parallel()

	mod := migrations.Module("platform")
	assert.Equal(t, "platform", mod.Name)

	entries, err := fs.ReadDir(mod.FS, ".")
	require.NoError(t, err)

	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	assert.Contains(t, names, "20261226090000_create_platform_schema.up.sql")
	assert.Contains(t, names, "20261226090000_create_platform_schema.down.sql")
}

func TestPlatformMigration_CreatesSchema(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	db, err := sql.Open("pgx", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	require.NoError(t, db.PingContext(ctx))

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		_, _ = db.ExecContext(cleanupCtx, "DROP SCHEMA IF EXISTS platform CASCADE")
		_, _ = db.ExecContext(cleanupCtx, "DROP TABLE IF EXISTS public.schema_migrations_platform")
	})

	runner, err := migrate.New(db, []migrate.Module{migrations.Module("platform")}, zap.NewNop())
	require.NoError(t, err)
	require.NoError(t, runner.Up(ctx))

	var schemaName string
	err = db.QueryRowContext(ctx, "SELECT schema_name FROM information_schema.schemata WHERE schema_name = 'platform'").Scan(&schemaName)
	require.NoError(t, err)
	assert.Equal(t, "platform", schemaName)
}
