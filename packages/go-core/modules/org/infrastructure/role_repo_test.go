package infrastructure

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
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/migrations"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

func TestUserRoleRepository_ListSQLUsesTableAlias(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  "host=localhost user=test dbname=test",
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)

	var lastSQL string
	require.NoError(t, db.Callback().Query().After("gorm:query").Register("test:capture_sql", func(tx *gorm.DB) {
		lastSQL = tx.Statement.SQL.String()
	}))

	repo := NewUserRoleRepository(db)

	_, err = repo.ListByUser(context.Background(), "comp-1", "user-1")
	require.NoError(t, err)
	assert.Contains(t, lastSQL, `FROM org.roles AS r`)

	_, err = repo.ListByUsers(context.Background(), "comp-1", []string{"user-1", "user-2"})
	require.NoError(t, err)
	assert.Contains(t, lastSQL, `FROM org.roles AS r`)
}

func TestUserRoleRepository_ListActiveBySubject_And_GetPermissionsByRoleIDs_Postgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	adminSQL, err := sql.Open("pgx", dsn)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	require.NoError(t, adminSQL.PingContext(ctx))

	dbName := "test_org_role_repo_" + strings.ReplaceAll(idgen.New(), "-", "")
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
	companyRepo := NewCompanyRepository(db)
	locationRepo := NewLocationRepository(db)
	userRepo := NewUserRepository(db)
	roleRepo := NewRoleRepository(db)
	userRoleRepo := NewUserRoleRepository(db)

	comp := domain.NewCompany("Seduhan Jodi", now)
	require.NoError(t, companyRepo.Create(ctx, comp))

	outlet1 := domain.NewLocation(comp.ID, domain.LocationTypeOutlet, "OUT1", "Outlet 1", now)
	outlet2 := domain.NewLocation(comp.ID, domain.LocationTypeOutlet, "OUT2", "Outlet 2", now)
	require.NoError(t, locationRepo.Create(ctx, outlet1))
	require.NoError(t, locationRepo.Create(ctx, outlet2))

	user := domain.NewUser(comp.ID, "Kasir", "kasir", nil, false, nil, now)
	require.NoError(t, userRepo.Create(ctx, user))

	roleCompany := domain.NewRole(comp.ID, nil, "Company Role", nil, nil, now)
	roleOutlet1 := domain.NewRole(comp.ID, nil, "Outlet 1 Role", nil, nil, now)
	roleOutlet2 := domain.NewRole(comp.ID, nil, "Outlet 2 Role", nil, nil, now)
	roleInactive := domain.NewRole(comp.ID, nil, "Inactive Role", nil, nil, now)
	roleInactive.Status = domain.RoleStatusInactive

	for _, r := range []domain.Role{roleCompany, roleOutlet1, roleOutlet2, roleInactive} {
		require.NoError(t, roleRepo.Create(ctx, r))
	}

	// Assign permissions (seeded by org migrations) with overlap between roleCompany and roleOutlet1.
	require.NoError(t, roleRepo.ReplacePermissions(ctx, roleCompany.ID, []string{"org.user.view", "org.role.view"}))
	require.NoError(t, roleRepo.ReplacePermissions(ctx, roleOutlet1.ID, []string{"org.user.view", "org.user.manage"}))

	// Assign roles to user (company-wide, outlet1, outlet2, and inactive).
	assignments := []userRoleModel{
		{ID: idgen.New(), CompanyID: comp.ID, UserID: user.ID, RoleID: roleCompany.ID, OutletID: nil, CreatedAt: now},
		{ID: idgen.New(), CompanyID: comp.ID, UserID: user.ID, RoleID: roleOutlet1.ID, OutletID: &outlet1.ID, CreatedAt: now},
		{ID: idgen.New(), CompanyID: comp.ID, UserID: user.ID, RoleID: roleOutlet2.ID, OutletID: &outlet2.ID, CreatedAt: now},
		{ID: idgen.New(), CompanyID: comp.ID, UserID: user.ID, RoleID: roleInactive.ID, OutletID: nil, CreatedAt: now},
	}
	require.NoError(t, db.WithContext(ctx).Create(&assignments).Error)

	// Subject without outlet gets only active company-wide role.
	noOutletRoles, err := userRoleRepo.ListActiveBySubject(ctx, comp.ID, user.ID, "")
	require.NoError(t, err)
	require.Len(t, noOutletRoles, 1)
	assert.Equal(t, roleCompany.ID, noOutletRoles[0].ID)

	// Subject with outlet1 gets active company-wide + outlet1 roles (not outlet2 or inactive).
	outlet1Roles, err := userRoleRepo.ListActiveBySubject(ctx, comp.ID, user.ID, outlet1.ID)
	require.NoError(t, err)
	require.Len(t, outlet1Roles, 2)
	gotIDs := []string{outlet1Roles[0].ID, outlet1Roles[1].ID}
	assert.ElementsMatch(t, []string{roleCompany.ID, roleOutlet1.ID}, gotIDs)

	// GetPermissionsByRoleIDs returns distinct union across both roles.
	perms, err := roleRepo.GetPermissionsByRoleIDs(ctx, gotIDs)
	require.NoError(t, err)
	assert.Equal(t, []string{"org.role.view", "org.user.manage", "org.user.view"}, perms)
}

func TestRoleAndPermissionCountQueries_Postgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	adminSQL, err := sql.Open("pgx", dsn)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	require.NoError(t, adminSQL.PingContext(ctx))

	dbName := "test_org_role_counts_" + strings.ReplaceAll(idgen.New(), "-", "")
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
	companyRepo := NewCompanyRepository(db)
	locationRepo := NewLocationRepository(db)
	userRepo := NewUserRepository(db)
	roleRepo := NewRoleRepository(db)
	userRoleRepo := NewUserRoleRepository(db)
	permRepo := NewPermissionRepository(db)

	comp1 := domain.NewCompany("Seduhan Jodi", now)
	comp2 := domain.NewCompany("Yuli", now)
	require.NoError(t, companyRepo.Create(ctx, comp1))
	require.NoError(t, companyRepo.Create(ctx, comp2))

	outlet1 := domain.NewLocation(comp1.ID, domain.LocationTypeOutlet, "OUT1", "Outlet 1", now)
	outlet2 := domain.NewLocation(comp1.ID, domain.LocationTypeOutlet, "OUT2", "Outlet 2", now)
	require.NoError(t, locationRepo.Create(ctx, outlet1))
	require.NoError(t, locationRepo.Create(ctx, outlet2))

	activeUser := domain.NewUser(comp1.ID, "Aktif", "aktif", nil, false, nil, now)
	inactiveUser := domain.NewUser(comp1.ID, "Nonaktif", "nonaktif", nil, false, nil, now)
	inactiveUser.Status = domain.UserStatusInactive
	otherUser := domain.NewUser(comp2.ID, "Other", "other", nil, false, nil, now)
	for _, usr := range []domain.User{activeUser, inactiveUser, otherUser} {
		require.NoError(t, userRepo.Create(ctx, usr))
	}

	roleWithPerms := domain.NewRole(comp1.ID, nil, "Kasir", nil, nil, now)
	roleNoPerms := domain.NewRole(comp1.ID, nil, "Kosong", nil, nil, now)
	otherRole := domain.NewRole(comp2.ID, nil, "Other", nil, nil, now)
	for _, rl := range []domain.Role{roleWithPerms, roleNoPerms, otherRole} {
		require.NoError(t, roleRepo.Create(ctx, rl))
	}
	require.NoError(t, roleRepo.ReplacePermissions(ctx, roleWithPerms.ID, []string{"org.user.view", "org.role.view"}))

	// activeUser holds roleWithPerms across two outlets (two user_roles rows); inactiveUser holds it once.
	assignments := []userRoleModel{
		{ID: idgen.New(), CompanyID: comp1.ID, UserID: activeUser.ID, RoleID: roleWithPerms.ID, OutletID: &outlet1.ID, CreatedAt: now},
		{ID: idgen.New(), CompanyID: comp1.ID, UserID: activeUser.ID, RoleID: roleWithPerms.ID, OutletID: &outlet2.ID, CreatedAt: now},
		{ID: idgen.New(), CompanyID: comp1.ID, UserID: inactiveUser.ID, RoleID: roleWithPerms.ID, OutletID: nil, CreatedAt: now},
		{ID: idgen.New(), CompanyID: comp2.ID, UserID: otherUser.ID, RoleID: otherRole.ID, OutletID: nil, CreatedAt: now},
	}
	require.NoError(t, db.WithContext(ctx).Create(&assignments).Error)

	permCounts, err := roleRepo.CountPermissionsByRoleIDs(ctx, []string{roleWithPerms.ID, roleNoPerms.ID})
	require.NoError(t, err)
	assert.Equal(t, 2, permCounts[roleWithPerms.ID])
	assert.Equal(t, 0, permCounts[roleNoPerms.ID])

	userCounts, err := userRoleRepo.CountUsersByRoleIDs(ctx, comp1.ID, []string{roleWithPerms.ID, roleNoPerms.ID, otherRole.ID})
	require.NoError(t, err)
	assert.Equal(t, 2, userCounts[roleWithPerms.ID])
	assert.Equal(t, 0, userCounts[roleNoPerms.ID])
	assert.Equal(t, 0, userCounts[otherRole.ID])

	activeCount, err := userRoleRepo.CountActiveUsersByRole(ctx, comp1.ID, roleWithPerms.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), activeCount)

	listedUsers, total, err := userRoleRepo.ListUsersByRole(ctx, comp1.ID, roleWithPerms.ID, domain.ListParams{Page: 1, PerPage: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, listedUsers, 2)

	allPerms, err := permRepo.ListAll(ctx)
	require.NoError(t, err)
	totalPerms, err := permRepo.CountAll(ctx)
	require.NoError(t, err)
	assert.Equal(t, len(allPerms), totalPerms)
	assert.Greater(t, totalPerms, 0)
}
