package org_test

import (
	"context"
	"database/sql"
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
	"go.uber.org/zap/zaptest/observer"
	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/migrations"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/infrastructure"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/password"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

func openIsolatedGormDB(t *testing.T, log *zap.Logger) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	adminSQL, err := sql.Open("pgx", dsn)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	require.NoError(t, adminSQL.PingContext(ctx))

	dbName := "test_org_setup_" + strings.ReplaceAll(idgen.New(), "-", "")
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

	if log == nil {
		log = zap.NewNop()
	}

	db, err := database.Open(ctx, config.DB{
		URL:             u.String(),
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: time.Minute,
	}, log)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })

	sqlDB, err := db.DB()
	require.NoError(t, err)
	runner, err := migrate.New(sqlDB, []migrate.Module{
		migrations.Module("platform"),
		migrations.Module("org"),
	}, zap.NewNop())
	require.NoError(t, err)
	require.NoError(t, runner.Up(ctx))

	return db
}

func warehouseOptions() org.Options {
	return org.Options{
		BuiltinRoles: []string{
			domain.BuiltinRoleOwner,
			domain.BuiltinRoleAdmin,
			"warehouse_staff",
			"purchasing",
			"sales_admin",
			"finance",
		},
		LocationType: domain.LocationTypeWarehouse,
	}
}

func countTableRows(t *testing.T, ctx context.Context, db *gorm.DB, table string) int64 {
	t.Helper()
	var count int64
	require.NoError(t, db.WithContext(ctx).Raw("SELECT COUNT(*) FROM "+table).Scan(&count).Error)
	return count
}

func TestRunSetup_Integration(t *testing.T) {
	core, logs := observer.New(zap.DebugLevel)
	obsLog := zap.New(core)
	db := openIsolatedGormDB(t, obsLog)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	opts := warehouseOptions()
	in := org.SetupInput{
		CompanyName:   "Yuli",
		LocationCode:  "GDG",
		LocationName:  "Gudang Utama",
		LocationType:  domain.LocationTypeWarehouse,
		OwnerName:     "Owner",
		OwnerUsername: "Owner",
		OwnerEmail:    "Owner@Yuli.ID",
	}

	res, err := org.RunSetup(ctx, db, opts, in)
	require.NoError(t, err)
	assert.NotEmpty(t, res.CompanyID)
	assert.NotEmpty(t, res.LocationID)
	assert.NotEmpty(t, res.OwnerID)
	assert.Len(t, res.TemporaryPassword, 12)
	assert.False(t, strings.ContainsAny(res.TemporaryPassword, "0Ol1I"))

	// Verify company, location, owner, identity, roles, and audit
	comp, err := infrastructure.NewCompanyRepository(db).GetByID(ctx, res.CompanyID)
	require.NoError(t, err)
	assert.Equal(t, "Yuli", comp.Name)

	loc, err := infrastructure.NewLocationRepository(db).GetByID(ctx, res.CompanyID, res.LocationID)
	require.NoError(t, err)
	assert.Equal(t, "GDG", loc.Code)
	assert.Equal(t, domain.LocationTypeWarehouse, loc.Type)

	owner, err := infrastructure.NewUserRepository(db).GetByID(ctx, res.CompanyID, res.OwnerID)
	require.NoError(t, err)
	assert.Equal(t, "owner", owner.Username)
	require.NotNil(t, owner.Email)
	assert.Equal(t, "owner@yuli.id", *owner.Email)
	assert.True(t, owner.MustChangePassword)

	idn, err := infrastructure.NewUserIdentityRepository(db).GetByUserAndProvider(ctx, res.CompanyID, res.OwnerID, domain.IdentityProviderPassword)
	require.NoError(t, err)
	require.NotNil(t, idn.PasswordHash)
	require.NoError(t, password.Compare(*idn.PasswordHash, res.TemporaryPassword))

	// Temporary password and its hash must never be logged at any level (including Debug).
	for _, entry := range logs.All() {
		assert.NotContains(t, entry.Message, res.TemporaryPassword)
		assert.NotContains(t, entry.Message, *idn.PasswordHash)
		for _, field := range entry.Context {
			rendered := fmt.Sprintf("%v", field)
			assert.NotContains(t, rendered, res.TemporaryPassword)
			assert.NotContains(t, rendered, *idn.PasswordHash)
		}
	}

	userRoles, err := infrastructure.NewUserRoleRepository(db).ListByUser(ctx, res.CompanyID, res.OwnerID)
	require.NoError(t, err)
	require.Len(t, userRoles, 1)
	require.NotNil(t, userRoles[0].Code)
	assert.Equal(t, domain.BuiltinRoleOwner, *userRoles[0].Code)

	ownerPerms, err := infrastructure.NewRoleRepository(db).GetPermissions(ctx, userRoles[0].ID)
	require.NoError(t, err)
	assert.Empty(t, ownerPerms)

	var auditRow struct {
		CompanyID string
		ActorID   *string
		Action    string
		After     *string
	}
	require.NoError(t, db.WithContext(ctx).
		Raw("SELECT company_id, actor_id, action, after FROM platform.audit_logs WHERE action = ?", "org.system.setup").
		Scan(&auditRow).Error)
	assert.Equal(t, res.CompanyID, auditRow.CompanyID)
	assert.Nil(t, auditRow.ActorID)
	if auditRow.After != nil {
		assert.NotContains(t, *auditRow.After, res.TemporaryPassword)
		assert.NotContains(t, *auditRow.After, *idn.PasswordHash)
	}

	// Second run returns ErrAlreadySetUp and changes nothing across all org/audit tables.
	beforeCompanies := countTableRows(t, ctx, db, "org.companies")
	beforeUsers := countTableRows(t, ctx, db, "org.users")
	beforeLocations := countTableRows(t, ctx, db, "org.locations")
	beforeRoles := countTableRows(t, ctx, db, "org.roles")
	beforeAudits := countTableRows(t, ctx, db, "platform.audit_logs")

	_, err = org.RunSetup(ctx, db, opts, in)
	assert.ErrorIs(t, err, org.ErrAlreadySetUp)

	assert.Equal(t, beforeCompanies, countTableRows(t, ctx, db, "org.companies"))
	assert.Equal(t, beforeUsers, countTableRows(t, ctx, db, "org.users"))
	assert.Equal(t, beforeLocations, countTableRows(t, ctx, db, "org.locations"))
	assert.Equal(t, beforeRoles, countTableRows(t, ctx, db, "org.roles"))
	assert.Equal(t, beforeAudits, countTableRows(t, ctx, db, "platform.audit_logs"))
}

func TestRunSetup_ConcurrentIntegration(t *testing.T) {
	db := openIsolatedGormDB(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	opts := warehouseOptions()
	in := org.SetupInput{
		CompanyName:   "Yuli",
		LocationCode:  "GDG",
		LocationName:  "Gudang Utama",
		OwnerName:     "Owner",
		OwnerUsername: "owner",
	}

	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		success int
		already int
		other   []error
	)

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := org.RunSetup(ctx, db, opts, in)
			mu.Lock()
			defer mu.Unlock()
			switch err {
			case nil:
				success++
			case org.ErrAlreadySetUp:
				already++
			default:
				other = append(other, err)
			}
		}()
	}
	wg.Wait()

	assert.Empty(t, other)
	assert.Equal(t, 1, success)
	assert.Equal(t, 1, already)

	assert.Equal(t, int64(1), countTableRows(t, ctx, db, "org.companies"))
}

func TestReconcileBuiltinRoles_Integration(t *testing.T) {
	db := openIsolatedGormDB(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Setup with only owner first
	initialOpts := org.Options{
		BuiltinRoles: []string{domain.BuiltinRoleOwner},
		LocationType: domain.LocationTypeWarehouse,
	}
	res, err := org.RunSetup(ctx, db, initialOpts, org.SetupInput{
		CompanyName:   "Yuli",
		LocationCode:  "GDG",
		LocationName:  "Gudang Utama",
		OwnerName:     "Owner",
		OwnerUsername: "owner",
	})
	require.NoError(t, err)

	// Reconcile with full warehouse roles -> creates only the 5 missing roles
	created, err := org.ReconcileBuiltinRoles(ctx, db, warehouseOptions())
	require.NoError(t, err)
	assert.Equal(t, []string{domain.BuiltinRoleAdmin, "warehouse_staff", "purchasing", "sales_admin", "finance"}, created)

	// Newly created admin role must receive its default grants from org.builtin_role_permissions
	roleRepo := infrastructure.NewRoleRepository(db)
	adminRole, err := roleRepo.GetByCode(ctx, res.CompanyID, domain.BuiltinRoleAdmin)
	require.NoError(t, err)
	expectedPerms, err := roleRepo.GetBuiltinRolePermissions(ctx, domain.BuiltinRoleAdmin)
	require.NoError(t, err)
	actualPerms, err := roleRepo.GetPermissions(ctx, adminRole.ID)
	require.NoError(t, err)
	assert.NotEmpty(t, actualPerms)
	assert.ElementsMatch(t, expectedPerms, actualPerms)

	// Second reconcile -> no-op
	created2, err := org.ReconcileBuiltinRoles(ctx, db, warehouseOptions())
	require.NoError(t, err)
	assert.Empty(t, created2)
}
