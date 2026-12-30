package infrastructure_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/migrations"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/infrastructure"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

func TestOrgRepositories_AndReaders(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db, err := database.Open(ctx, config.DB{
		URL:             dsn,
		MaxOpenConns:    5,
		MaxIdleConns:    2,
		ConnMaxLifetime: time.Minute,
	}, zap.NewNop())
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = db.Exec("TRUNCATE org.user_roles, org.role_permissions, org.roles, org.login_attempts, org.sessions, org.user_identities, org.users, org.locations, org.companies CASCADE").Error
		_ = database.Close(db)
	})

	sqlDB, err := db.DB()
	require.NoError(t, err)
	runner, err := migrate.New(sqlDB, []migrate.Module{
		migrations.Module("platform"),
		migrations.Module("org"),
	}, zap.NewNop())
	require.NoError(t, err)
	require.NoError(t, runner.Up(ctx))

	_ = db.Exec("TRUNCATE org.user_roles, org.role_permissions, org.roles, org.login_attempts, org.sessions, org.user_identities, org.users, org.locations, org.companies CASCADE").Error

	now := time.Now().UTC()
	companyRepo := infrastructure.NewCompanyRepository(db)
	userRepo := infrastructure.NewUserRepository(db)
	locRepo := infrastructure.NewLocationRepository(db)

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

	// Users: case-insensitive uniqueness + multiple NULL emails
	u1 := domain.NewUser(comp.ID, "Alice", "Alice.One", nil, false, nil, now)
	u2 := domain.NewUser(comp.ID, "Bob", "bob.two", nil, false, nil, now)
	require.NoError(t, userRepo.Create(ctx, u1))
	require.NoError(t, userRepo.Create(ctx, u2))

	uDup := domain.NewUser(comp.ID, "Alice Clone", "alice.one", nil, false, nil, now)
	require.ErrorIs(t, userRepo.Create(ctx, uDup), domain.ErrUsernameTaken)

	// UserReader GetByIDs + company filter
	users, err := userReader.GetByIDs(ctx, comp.ID, []string{u1.ID, u2.ID})
	require.NoError(t, err)
	assert.Len(t, users, 2)

	otherCompanyUsers, err := userReader.GetByIDs(ctx, "00000000-0000-0000-0000-000000000000", []string{u1.ID})
	require.NoError(t, err)
	assert.Empty(t, otherCompanyUsers)

	// LocationReader
	loc := domain.NewLocation(comp.ID, domain.LocationTypeWarehouse, "WH01", "Gudang Utama", now)
	require.NoError(t, locRepo.Create(ctx, loc))

	locs, err := locReader.ListActive(ctx, comp.ID, domain.LocationTypeWarehouse)
	require.NoError(t, err)
	require.Len(t, locs, 1)
	assert.Equal(t, "WH01", locs[0].Code)

	gotLocs, err := locReader.GetByIDs(ctx, comp.ID, []string{loc.ID})
	require.NoError(t, err)
	require.Len(t, gotLocs, 1)
}
