package infrastructure_test

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/migrations"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/infrastructure"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/ptr"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

func openIsolatedGormDB(t *testing.T) *gorm.DB {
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

	dbName := "test_org_repo_" + strings.ReplaceAll(idgen.New(), "-", "")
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
		MaxOpenConns:    5,
		MaxIdleConns:    2,
		ConnMaxLifetime: time.Minute,
	}, zap.NewNop())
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

func TestOrgRepositories_AndReaders(t *testing.T) {
	db := openIsolatedGormDB(t)

	var queryCount atomic.Int64
	require.NoError(t, db.Callback().Query().Before("gorm:query").Register("test:count_queries", func(*gorm.DB) {
		queryCount.Add(1)
	}))

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	now := time.Now().UTC()
	companyRepo := infrastructure.NewCompanyRepository(db)
	userRepo := infrastructure.NewUserRepository(db)
	locRepo := infrastructure.NewLocationRepository(db)
	roleRepo := infrastructure.NewRoleRepository(db)
	userRoleRepo := infrastructure.NewUserRoleRepository(db)

	companyReader := infrastructure.NewCompanyReader(db, time.UTC)
	locReader := infrastructure.NewLocationReader(db)
	userReader := infrastructure.NewUserReader(db)

	// Singleton company
	comp := domain.NewCompany("Yuli Warehouse", now)
	require.NoError(t, companyRepo.Create(ctx, comp))

	comp2 := domain.NewCompany("Second Company", now)
	require.Error(t, companyRepo.Create(ctx, comp2))

	prof, err := companyReader.Default(ctx)
	require.NoError(t, err)
	assert.Equal(t, comp.ID, prof.ID)

	// Users: case-insensitive uniqueness for username and email, plus multiple NULL emails
	u1 := domain.NewUser(comp.ID, "Alice_One", "Alice.One", ptr.Ptr("Alice@Example.ID"), false, nil, now)
	u2 := domain.NewUser(comp.ID, "Bob", "bob.two", nil, false, nil, now)
	u3 := domain.NewUser(comp.ID, "Charlie", "charlie.three", nil, false, nil, now)
	require.NoError(t, userRepo.Create(ctx, u1))
	require.NoError(t, userRepo.Create(ctx, u2))
	require.NoError(t, userRepo.Create(ctx, u3))

	uDupUser := domain.NewUser(comp.ID, "Alice Clone", "alice.one", nil, false, nil, now)
	require.ErrorIs(t, userRepo.Create(ctx, uDupUser), domain.ErrUsernameTaken)

	uDupEmail := domain.NewUser(comp.ID, "Alice Email Clone", "alice.other", ptr.Ptr("alice@example.id"), false, nil, now)
	require.ErrorIs(t, userRepo.Create(ctx, uDupEmail), domain.ErrEmailTaken)

	// Search with LIKE wildcards ("_") must be escaped
	foundUsers, total, err := userRepo.List(ctx, comp.ID, domain.UserFilter{Search: "_"}, domain.ListParams{Page: 1, PerPage: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, foundUsers, 1)
	assert.Equal(t, u1.ID, foundUsers[0].ID)

	// UserReader GetByIDs executes one query + filters by company
	queryCount.Store(0)
	users, err := userReader.GetByIDs(ctx, comp.ID, []string{u1.ID, u2.ID})
	require.NoError(t, err)
	assert.Len(t, users, 2)
	assert.Equal(t, int64(1), queryCount.Load())

	otherCompanyID := "00000000-0000-0000-0000-000000000000"
	otherCompanyUsers, err := userReader.GetByIDs(ctx, otherCompanyID, []string{u1.ID})
	require.NoError(t, err)
	assert.Empty(t, otherCompanyUsers)

	// LocationReader: ListActive, Get, GetByIDs (1 query + company filter)
	loc1 := domain.NewLocation(comp.ID, domain.LocationTypeWarehouse, "WH01", "Gudang Utama", now)
	loc2 := domain.NewLocation(comp.ID, domain.LocationTypeWarehouse, "WH02", "Gudang Cabang", now)
	require.NoError(t, locRepo.Create(ctx, loc1))
	require.NoError(t, locRepo.Create(ctx, loc2))

	locs, err := locReader.ListActive(ctx, comp.ID, domain.LocationTypeWarehouse)
	require.NoError(t, err)
	require.Len(t, locs, 2)

	gotLoc, err := locReader.Get(ctx, comp.ID, loc1.ID)
	require.NoError(t, err)
	assert.Equal(t, "WH01", gotLoc.Code)

	_, err = locReader.Get(ctx, otherCompanyID, loc1.ID)
	require.ErrorIs(t, err, domain.ErrLocationNotFound)

	queryCount.Store(0)
	gotLocs, err := locReader.GetByIDs(ctx, comp.ID, []string{loc1.ID, loc2.ID})
	require.NoError(t, err)
	require.Len(t, gotLocs, 2)
	assert.Equal(t, int64(1), queryCount.Load())

	otherLocs, err := locReader.GetByIDs(ctx, otherCompanyID, []string{loc1.ID})
	require.NoError(t, err)
	assert.Empty(t, otherLocs)

	// UserRoleRepository.ListByUsers returns populated Role ID and Name
	role := domain.NewRole(comp.ID, nil, "Supervisor_Ops", nil, nil, now)
	require.NoError(t, roleRepo.Create(ctx, role))
	require.NoError(t, userRoleRepo.ReplaceUserRoles(ctx, comp.ID, u1.ID, []string{role.ID}, nil, now))

	rolesByUser, err := userRoleRepo.ListByUsers(ctx, comp.ID, []string{u1.ID, u2.ID})
	require.NoError(t, err)
	require.Len(t, rolesByUser[u1.ID], 1)
	assert.Equal(t, role.ID, rolesByUser[u1.ID][0].ID)
	assert.Equal(t, "Supervisor_Ops", rolesByUser[u1.ID][0].Name)
	assert.Empty(t, rolesByUser[u2.ID])

	// RoleRepository.List escapes LIKE wildcards ("_")
	foundRoles, roleTotal, err := roleRepo.List(ctx, comp.ID, domain.RoleFilter{Search: "_"}, domain.ListParams{Page: 1, PerPage: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), roleTotal)
	require.Len(t, foundRoles, 1)
	assert.Equal(t, role.ID, foundRoles[0].ID)

	// UserRepository.List: RoleID filter, NameOnly search, all sort_by columns, sort_order=desc, and id tie-breaker
	role2 := domain.NewRole(comp.ID, nil, "Cashier", nil, nil, now)
	require.NoError(t, roleRepo.Create(ctx, role2))
	require.NoError(t, userRoleRepo.ReplaceUserRoles(ctx, comp.ID, u2.ID, []string{role2.ID}, nil, now))

	byRole, roleFilterTotal, err := userRepo.List(ctx, comp.ID, domain.UserFilter{RoleID: role.ID}, domain.ListParams{Page: 1, PerPage: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), roleFilterTotal)
	require.Len(t, byRole, 1)
	assert.Equal(t, u1.ID, byRole[0].ID)

	// NameOnly search must not match username or email
	nameOnlyMiss, nameOnlyMissTotal, err := userRepo.List(ctx, comp.ID, domain.UserFilter{Search: "example.id", NameOnly: true}, domain.ListParams{Page: 1, PerPage: 10})
	require.NoError(t, err)
	assert.Zero(t, nameOnlyMissTotal)
	assert.Empty(t, nameOnlyMiss)

	nameOnlyHit, nameOnlyHitTotal, err := userRepo.List(ctx, comp.ID, domain.UserFilter{Search: "bob", NameOnly: true}, domain.ListParams{Page: 1, PerPage: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), nameOnlyHitTotal)
	require.Len(t, nameOnlyHit, 1)
	assert.Equal(t, u2.ID, nameOnlyHit[0].ID)

	// Update timestamps/last_login_at for deterministic sort checks
	t1 := now.Add(-2 * time.Hour)
	t2 := now.Add(-1 * time.Hour)
	u2.LastLoginAt = &t1
	require.NoError(t, userRepo.Update(ctx, u2))
	u3.LastLoginAt = &t2
	require.NoError(t, userRepo.Update(ctx, u3))

	for _, tc := range []struct {
		sortBy    string
		sortOrder string
	}{
		{"name", "asc"},
		{"name", "desc"},
		{"username", "asc"},
		{"username", "desc"},
		{"created_at", "asc"},
		{"created_at", "desc"},
		{"last_login_at", "asc"},
		{"last_login_at", "desc"},
	} {
		sorted, sortTotal, sortErr := userRepo.List(ctx, comp.ID, domain.UserFilter{}, domain.ListParams{
			Page:      1,
			PerPage:   10,
			SortBy:    tc.sortBy,
			SortOrder: tc.sortOrder,
		})
		require.NoError(t, sortErr, "sort_by=%s sort_order=%s", tc.sortBy, tc.sortOrder)
		assert.Equal(t, int64(3), sortTotal)
		require.Len(t, sorted, 3)
		if tc.sortBy == "name" && tc.sortOrder == "desc" {
			assert.Equal(t, u3.ID, sorted[0].ID)
			assert.Equal(t, u1.ID, sorted[2].ID)
		}
		if tc.sortBy == "username" && tc.sortOrder == "desc" {
			assert.Equal(t, u3.ID, sorted[0].ID)
			assert.Equal(t, u1.ID, sorted[2].ID)
		}
	}

	// Tie-breaker: two users with identical name are ordered deterministically by id across pages
	uTie1 := domain.NewUser(comp.ID, "SameName", "same.one", nil, false, nil, now)
	uTie2 := domain.NewUser(comp.ID, "SameName", "same.two", nil, false, nil, now)
	require.NoError(t, userRepo.Create(ctx, uTie1))
	require.NoError(t, userRepo.Create(ctx, uTie2))
	p1, _, err := userRepo.List(ctx, comp.ID, domain.UserFilter{Search: "SameName"}, domain.ListParams{Page: 1, PerPage: 1, SortBy: "name", SortOrder: "asc"})
	require.NoError(t, err)
	p2, _, err := userRepo.List(ctx, comp.ID, domain.UserFilter{Search: "SameName"}, domain.ListParams{Page: 2, PerPage: 1, SortBy: "name", SortOrder: "asc"})
	require.NoError(t, err)
	require.Len(t, p1, 1)
	require.Len(t, p2, 1)
	assert.NotEqual(t, p1[0].ID, p2[0].ID)
	assert.Less(t, p1[0].ID, p2[0].ID)
}
