package migrations_test

import (
	"context"
	"database/sql"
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

func TestModule_Org(t *testing.T) {
	t.Parallel()

	mod := migrations.Module("org")
	assert.Equal(t, "org", mod.Name)
	assert.NotNil(t, mod.FS)
}

func TestOrgMigration_UpAndDown(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	db, err := sql.Open("pgx", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	require.NoError(t, db.PingContext(ctx))

	runner, err := migrate.New(db, []migrate.Module{
		migrations.Module("platform"),
		migrations.Module("org"),
	}, zap.NewNop())
	require.NoError(t, err)
	require.NoError(t, runner.Up(ctx))

	var permCount int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM org.permissions WHERE module = 'org'").Scan(&permCount))
	assert.Equal(t, 8, permCount)

	var roleCount int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM org.builtin_roles").Scan(&roleCount))
	assert.GreaterOrEqual(t, roleCount, 6)

	var adminGrantCount int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM org.builtin_role_permissions WHERE role_code = 'admin'").Scan(&adminGrantCount))
	assert.Equal(t, 7, adminGrantCount)

	require.NoError(t, runner.Down(ctx, "org", 3))

	var schemaExists bool
	require.NoError(t, db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'org')").Scan(&schemaExists))
	assert.False(t, schemaExists)

	// Restore org schema so other tests in the suite can rely on it if needed.
	require.NoError(t, runner.Up(ctx))
}
