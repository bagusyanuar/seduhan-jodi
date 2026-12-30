package migrations_test

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/migrations"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

func TestModule_Org(t *testing.T) {
	t.Parallel()

	mod := migrations.Module("org")
	assert.Equal(t, "org", mod.Name)
	assert.NotNil(t, mod.FS)
}

func openIsolatedTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	adminDB, err := sql.Open("pgx", dsn)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	require.NoError(t, adminDB.PingContext(ctx))

	dbName := "test_org_mig_" + strings.ReplaceAll(idgen.New(), "-", "")
	_, err = adminDB.ExecContext(ctx, fmt.Sprintf("CREATE DATABASE %s", dbName))
	require.NoError(t, err)

	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanCancel()
		_, _ = adminDB.ExecContext(cleanCtx, fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", dbName))
		_ = adminDB.Close()
	})

	u, err := url.Parse(dsn)
	require.NoError(t, err)
	u.Path = "/" + dbName

	testDB, err := sql.Open("pgx", u.String())
	require.NoError(t, err)
	t.Cleanup(func() { _ = testDB.Close() })
	require.NoError(t, testDB.PingContext(ctx))
	return testDB
}

func TestOrgMigration_UpAndDown(t *testing.T) {
	db := openIsolatedTestDB(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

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
}
