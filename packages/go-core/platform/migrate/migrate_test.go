package migrate_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"testing"
	"testing/fstest"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

func openTestSQLDB(t *testing.T) *sql.DB {
	t.Helper()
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
	return db
}

func randomModuleName(t *testing.T) string {
	t.Helper()
	b := make([]byte, 4)
	_, err := rand.Read(b)
	require.NoError(t, err)
	return "t_" + hex.EncodeToString(b)
}

func registerCleanup(t *testing.T, db *sql.DB, modNames ...string) {
	t.Helper()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		for _, name := range modNames {
			_, _ = db.ExecContext(ctx, fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", name))
			_, _ = db.ExecContext(ctx, fmt.Sprintf("DROP TABLE IF EXISTS public.schema_migrations_%s", name))
		}
	})
}

func TestNew_RejectsBadModuleNames(t *testing.T) {
	t.Parallel()

	db := &sql.DB{}
	dummyFS := fstest.MapFS{"1_init.up.sql": {Data: []byte("SELECT 1;")}}

	cases := []struct {
		name    string
		modules []migrate.Module
	}{
		{
			name:    "empty name",
			modules: []migrate.Module{{Name: "", FS: dummyFS}},
		},
		{
			name:    "uppercase name",
			modules: []migrate.Module{{Name: "Org", FS: dummyFS}},
		},
		{
			name:    "starts with digit",
			modules: []migrate.Module{{Name: "1org", FS: dummyFS}},
		},
		{
			name:    "contains hyphen",
			modules: []migrate.Module{{Name: "go-core", FS: dummyFS}},
		},
		{
			name: "duplicate name",
			modules: []migrate.Module{
				{Name: "org", FS: dummyFS},
				{Name: "org", FS: dummyFS},
			},
		},
		{
			name:    "nil FS",
			modules: []migrate.Module{{Name: "org", FS: nil}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := migrate.New(db, tc.modules, zap.NewNop())
			require.Error(t, err)
		})
	}
}

func TestUp_AppliesModulesInOrder(t *testing.T) {
	db := openTestSQLDB(t)
	modA := randomModuleName(t)
	modB := randomModuleName(t)
	registerCleanup(t, db, modA, modB)

	fsA := fstest.MapFS{
		"1_init.up.sql":   {Data: []byte(fmt.Sprintf("CREATE SCHEMA %s; CREATE TABLE %s.parents (id INT PRIMARY KEY);", modA, modA))},
		"1_init.down.sql": {Data: []byte(fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE;", modA))},
	}
	fsB := fstest.MapFS{
		"1_init.up.sql":   {Data: []byte(fmt.Sprintf("CREATE SCHEMA %s; CREATE TABLE %s.children (id INT PRIMARY KEY REFERENCES %s.parents(id));", modB, modB, modA))},
		"1_init.down.sql": {Data: []byte(fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE;", modB))},
	}

	runner, err := migrate.New(db, []migrate.Module{
		{Name: modA, FS: fsA},
		{Name: modB, FS: fsB},
	}, zap.NewNop())
	require.NoError(t, err)

	ctx := context.Background()
	require.NoError(t, runner.Up(ctx))

	statuses, err := runner.Status(ctx)
	require.NoError(t, err)
	assert.Equal(t, []migrate.Status{
		{Module: modA, Version: 1, Dirty: false},
		{Module: modB, Version: 1, Dirty: false},
	}, statuses)
}

func TestUp_IsIdempotent(t *testing.T) {
	db := openTestSQLDB(t)
	modA := randomModuleName(t)
	registerCleanup(t, db, modA)

	fsA := fstest.MapFS{
		"1_init.up.sql":   {Data: []byte(fmt.Sprintf("CREATE SCHEMA %s;", modA))},
		"1_init.down.sql": {Data: []byte(fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE;", modA))},
	}

	runner, err := migrate.New(db, []migrate.Module{{Name: modA, FS: fsA}}, zap.NewNop())
	require.NoError(t, err)

	ctx := context.Background()
	require.NoError(t, runner.Up(ctx))
	require.NoError(t, runner.Up(ctx))

	statuses, err := runner.Status(ctx)
	require.NoError(t, err)
	assert.Equal(t, []migrate.Status{{Module: modA, Version: 1, Dirty: false}}, statuses)
}

func TestUp_StopsAtFailingModule(t *testing.T) {
	db := openTestSQLDB(t)
	modA := randomModuleName(t)
	modB := randomModuleName(t)
	modC := randomModuleName(t)
	registerCleanup(t, db, modA, modB, modC)

	fsA := fstest.MapFS{
		"1_init.up.sql":   {Data: []byte(fmt.Sprintf("CREATE SCHEMA %s;", modA))},
		"1_init.down.sql": {Data: []byte(fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE;", modA))},
	}
	fsB := fstest.MapFS{
		"1_bad.up.sql":   {Data: []byte("THIS IS INVALID SQL;")},
		"1_bad.down.sql": {Data: []byte("SELECT 1;")},
	}
	fsC := fstest.MapFS{
		"1_init.up.sql":   {Data: []byte(fmt.Sprintf("CREATE SCHEMA %s;", modC))},
		"1_init.down.sql": {Data: []byte(fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE;", modC))},
	}

	runner, err := migrate.New(db, []migrate.Module{
		{Name: modA, FS: fsA},
		{Name: modB, FS: fsB},
		{Name: modC, FS: fsC},
	}, zap.NewNop())
	require.NoError(t, err)

	ctx := context.Background()
	err = runner.Up(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), modB)
	assert.Equal(t, 0, db.Stats().InUse)

	statuses, err := runner.Status(ctx)
	require.NoError(t, err)
	assert.Equal(t, []migrate.Status{
		{Module: modA, Version: 1, Dirty: false},
		{Module: modB, Version: 1, Dirty: true},
		{Module: modC, Version: 0, Dirty: false},
	}, statuses)
	assert.Equal(t, 0, db.Stats().InUse)
}

func TestDown_OneModuleOnly(t *testing.T) {
	db := openTestSQLDB(t)
	modA := randomModuleName(t)
	modB := randomModuleName(t)
	registerCleanup(t, db, modA, modB)

	fsA := fstest.MapFS{
		"1_init.up.sql":   {Data: []byte(fmt.Sprintf("CREATE SCHEMA %s;", modA))},
		"1_init.down.sql": {Data: []byte(fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE;", modA))},
	}
	fsB := fstest.MapFS{
		"1_init.up.sql":    {Data: []byte(fmt.Sprintf("CREATE SCHEMA %s;", modB))},
		"1_init.down.sql":  {Data: []byte(fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE;", modB))},
		"2_table.up.sql":   {Data: []byte(fmt.Sprintf("CREATE TABLE %s.items (id INT);", modB))},
		"2_table.down.sql": {Data: []byte(fmt.Sprintf("DROP TABLE IF EXISTS %s.items;", modB))},
	}

	runner, err := migrate.New(db, []migrate.Module{
		{Name: modA, FS: fsA},
		{Name: modB, FS: fsB},
	}, zap.NewNop())
	require.NoError(t, err)

	ctx := context.Background()
	require.NoError(t, runner.Up(ctx))
	require.NoError(t, runner.Down(ctx, modB, 1))
	assert.Equal(t, 0, db.Stats().InUse)

	statuses, err := runner.Status(ctx)
	require.NoError(t, err)
	assert.Equal(t, []migrate.Status{
		{Module: modA, Version: 1, Dirty: false},
		{Module: modB, Version: 1, Dirty: false},
	}, statuses)
}

func TestForce_ClearsDirty(t *testing.T) {
	db := openTestSQLDB(t)
	modB := randomModuleName(t)
	registerCleanup(t, db, modB)

	fsB := fstest.MapFS{
		"1_bad.up.sql":   {Data: []byte("THIS IS INVALID SQL;")},
		"1_bad.down.sql": {Data: []byte("SELECT 1;")},
	}

	runner, err := migrate.New(db, []migrate.Module{{Name: modB, FS: fsB}}, zap.NewNop())
	require.NoError(t, err)

	ctx := context.Background()
	require.Error(t, runner.Up(ctx))
	require.NoError(t, runner.Force(ctx, modB, 1))

	statuses, err := runner.Status(ctx)
	require.NoError(t, err)
	assert.Equal(t, []migrate.Status{{Module: modB, Version: 1, Dirty: false}}, statuses)
}

func TestRunner_DoesNotCloseSharedDB(t *testing.T) {
	db := openTestSQLDB(t)
	db.SetMaxOpenConns(1)
	modA := randomModuleName(t)
	modB := randomModuleName(t)
	registerCleanup(t, db, modA, modB)

	fsA := fstest.MapFS{
		"1_init.up.sql":   {Data: []byte(fmt.Sprintf("CREATE SCHEMA %s;", modA))},
		"1_init.down.sql": {Data: []byte(fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE;", modA))},
	}
	fsB := fstest.MapFS{
		"1_init.up.sql":   {Data: []byte(fmt.Sprintf("CREATE SCHEMA %s;", modB))},
		"1_init.down.sql": {Data: []byte(fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE;", modB))},
	}

	runner, err := migrate.New(db, []migrate.Module{
		{Name: modA, FS: fsA},
		{Name: modB, FS: fsB},
	}, zap.NewNop())
	require.NoError(t, err)

	ctx := context.Background()
	require.NoError(t, runner.Up(ctx))
	_, err = runner.Status(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, db.Stats().InUse)
	require.NoError(t, db.PingContext(ctx))

	// When the only connection in the pool is held elsewhere, Status respects ctx deadline.
	heldConn, err := db.Conn(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = heldConn.Close() })

	statusCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	_, err = runner.Status(statusCtx)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}
