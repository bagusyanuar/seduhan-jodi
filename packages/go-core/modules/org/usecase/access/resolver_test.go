package access_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/access"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

type fakeSessionRepo struct {
	domain.SessionRepository
	getFn func(ctx context.Context, companyID, id string) (domain.Session, error)
}

func (f fakeSessionRepo) GetByID(ctx context.Context, companyID, id string) (domain.Session, error) {
	return f.getFn(ctx, companyID, id)
}

type fakeUserRepo struct {
	domain.UserRepository
	getFn func(ctx context.Context, companyID, id string) (domain.User, error)
}

func (f fakeUserRepo) GetByID(ctx context.Context, companyID, id string) (domain.User, error) {
	return f.getFn(ctx, companyID, id)
}

type fakeUserRoleRepo struct {
	domain.UserRoleRepository
	listFn func(ctx context.Context, companyID, userID, outletID string) ([]domain.Role, error)
}

func (f fakeUserRoleRepo) ListActiveBySubject(ctx context.Context, companyID, userID, outletID string) ([]domain.Role, error) {
	return f.listFn(ctx, companyID, userID, outletID)
}

type fakeRoleRepo struct {
	domain.RoleRepository
	permsFn func(ctx context.Context, roleIDs []string) ([]string, error)
}

func (f fakeRoleRepo) GetPermissionsByRoleIDs(ctx context.Context, roleIDs []string) ([]string, error) {
	return f.permsFn(ctx, roleIDs)
}

func TestResolver_UnionRolesAndOutletScoping(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	subjNoOutlet := middleware.Subject{CompanyID: "comp-1", UserID: "user-1", SessionID: "sess-1"}
	subjWithOutlet := middleware.Subject{CompanyID: "comp-1", UserID: "user-1", SessionID: "sess-1", OutletID: "outlet-1"}

	resolver := access.NewResolver(access.Deps{
		SessionIdleTTL: 30 * time.Minute,
		Now:            func() time.Time { return now },
		Sessions: fakeSessionRepo{
			getFn: func(_ context.Context, companyID, id string) (domain.Session, error) {
				return domain.Session{
					ID:         id,
					CompanyID:  companyID,
					UserID:     "user-1",
					LastUsedAt: now.Add(-5 * time.Minute),
					ExpiresAt:  now.Add(24 * time.Hour),
				}, nil
			},
		},
		Users: fakeUserRepo{
			getFn: func(_ context.Context, companyID, id string) (domain.User, error) {
				return domain.User{
					ID:        id,
					CompanyID: companyID,
					Status:    domain.UserStatusActive,
				}, nil
			},
		},
		UserRoles: fakeUserRoleRepo{
			listFn: func(_ context.Context, _, _, outletID string) ([]domain.Role, error) {
				roles := []domain.Role{
					{ID: "role-1", Status: domain.RoleStatusActive},
					{ID: "role-2", Status: domain.RoleStatusActive},
				}
				if outletID == "outlet-1" {
					roles = append(roles, domain.Role{ID: "role-outlet", Status: domain.RoleStatusActive})
				}
				return roles, nil
			},
		},
		Roles: fakeRoleRepo{
			permsFn: func(_ context.Context, roleIDs []string) ([]string, error) {
				var out []string
				for _, id := range roleIDs {
					switch id {
					case "role-1":
						out = append(out, "org.user.view")
					case "role-2":
						out = append(out, "org.role.view", "org.user.view")
					case "role-outlet":
						out = append(out, "pos.order.create")
					}
				}
				return out, nil
			},
		},
	})

	accNoOutlet, err := resolver.Resolve(context.Background(), subjNoOutlet)
	require.NoError(t, err)
	assert.True(t, accNoOutlet.Active)
	assert.False(t, accNoOutlet.IsOwner)
	assert.True(t, accNoOutlet.Has("org.user.view"))
	assert.True(t, accNoOutlet.Has("org.role.view"))
	assert.False(t, accNoOutlet.Has("pos.order.create"))

	accWithOutlet, err := resolver.Resolve(context.Background(), subjWithOutlet)
	require.NoError(t, err)
	assert.True(t, accWithOutlet.Has("pos.order.create"))
}

func TestResolver_CacheHitAndInvalidation(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	cache := access.NewCache(5*time.Minute, access.WithClock(clock))

	var dbCalls atomic.Int32
	perm := "org.user.view"

	resolver := access.NewResolver(access.Deps{
		SessionIdleTTL: 30 * time.Minute,
		Now:            clock,
		Cache:          cache,
		Sessions: fakeSessionRepo{
			getFn: func(_ context.Context, companyID, id string) (domain.Session, error) {
				dbCalls.Add(1)
				return domain.Session{
					ID: id, CompanyID: companyID, UserID: "user-1",
					LastUsedAt: now, ExpiresAt: now.Add(time.Hour),
				}, nil
			},
		},
		Users: fakeUserRepo{
			getFn: func(_ context.Context, companyID, id string) (domain.User, error) {
				return domain.User{ID: id, CompanyID: companyID, Status: domain.UserStatusActive}, nil
			},
		},
		UserRoles: fakeUserRoleRepo{
			listFn: func(_ context.Context, _, _, _ string) ([]domain.Role, error) {
				return []domain.Role{{ID: "role-1", Status: domain.RoleStatusActive}}, nil
			},
		},
		Roles: fakeRoleRepo{
			permsFn: func(_ context.Context, _ []string) ([]string, error) {
				return []string{perm}, nil
			},
		},
	})

	subj := middleware.Subject{CompanyID: "comp-1", UserID: "user-1", SessionID: "sess-1"}

	// First call hits DB
	acc1, err := resolver.Resolve(context.Background(), subj)
	require.NoError(t, err)
	assert.True(t, acc1.Has("org.user.view"))
	assert.Equal(t, int32(1), dbCalls.Load())

	// Second call hits cache (no DB call)
	acc2, err := resolver.Resolve(context.Background(), subj)
	require.NoError(t, err)
	assert.True(t, acc2.Has("org.user.view"))
	assert.Equal(t, int32(1), dbCalls.Load())

	// InvalidateUser forces next call to read DB
	perm = "org.user.manage"
	cache.InvalidateUser("comp-1", "user-1")

	acc3, err := resolver.Resolve(context.Background(), subj)
	require.NoError(t, err)
	assert.False(t, acc3.Has("org.user.view"))
	assert.True(t, acc3.Has("org.user.manage"))
	assert.Equal(t, int32(2), dbCalls.Load())

	// InvalidateCompany forces next call to read DB
	perm = "org.role.manage"
	cache.InvalidateCompany("comp-1")

	acc4, err := resolver.Resolve(context.Background(), subj)
	require.NoError(t, err)
	assert.True(t, acc4.Has("org.role.manage"))
	assert.Equal(t, int32(3), dbCalls.Load())

	// TTL expiration forces next call to read DB
	now = now.Add(6 * time.Minute)
	acc5, err := resolver.Resolve(context.Background(), subj)
	require.NoError(t, err)
	assert.True(t, acc5.Has("org.role.manage"))
	assert.Equal(t, int32(4), dbCalls.Load())
}

func TestResolver_GenerationRacePreventsStaleCacheWrite(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	cache := access.NewCache(5*time.Minute, access.WithClock(clock))

	var dbCalls atomic.Int32
	inRead := make(chan struct{})
	proceedRead := make(chan struct{})
	var perm atomic.Value
	perm.Store("stale.perm")

	resolver := access.NewResolver(access.Deps{
		SessionIdleTTL: 30 * time.Minute,
		Now:            clock,
		Cache:          cache,
		Sessions: fakeSessionRepo{
			getFn: func(_ context.Context, companyID, id string) (domain.Session, error) {
				dbCalls.Add(1)
				return domain.Session{
					ID: id, CompanyID: companyID, UserID: "user-1",
					LastUsedAt: now, ExpiresAt: now.Add(time.Hour),
				}, nil
			},
		},
		Users: fakeUserRepo{
			getFn: func(_ context.Context, companyID, id string) (domain.User, error) {
				return domain.User{ID: id, CompanyID: companyID, Status: domain.UserStatusActive}, nil
			},
		},
		UserRoles: fakeUserRoleRepo{
			listFn: func(_ context.Context, _, _, _ string) ([]domain.Role, error) {
				return []domain.Role{{ID: "role-1", Status: domain.RoleStatusActive}}, nil
			},
		},
		Roles: fakeRoleRepo{
			permsFn: func(_ context.Context, _ []string) ([]string, error) {
				p := perm.Load().(string)
				if dbCalls.Load() == 1 {
					close(inRead)
					<-proceedRead
				}
				return []string{p}, nil
			},
		},
	})

	subj := middleware.Subject{CompanyID: "comp-1", UserID: "user-1", SessionID: "sess-1"}

	done := make(chan struct {
		acc middleware.Access
		err error
	}, 1)
	go func() {
		acc, err := resolver.Resolve(context.Background(), subj)
		done <- struct {
			acc middleware.Access
			err error
		}{acc: acc, err: err}
	}()

	// Wait until the first Resolve has captured generations and is mid-DB-read
	<-inRead
	perm.Store("fresh.perm")
	cache.InvalidateUser("comp-1", "user-1")
	close(proceedRead)

	res := <-done
	require.NoError(t, res.err)
	assert.True(t, res.acc.Has("stale.perm"))

	// Because InvalidateUser happened between generation capture and store,
	// the stale result must NOT have been cached. Next Resolve must read fresh data.
	secondAcc, err := resolver.Resolve(context.Background(), subj)
	require.NoError(t, err)
	assert.False(t, secondAcc.Has("stale.perm"))
	assert.True(t, secondAcc.Has("fresh.perm"))
	assert.Equal(t, int32(2), dbCalls.Load())
}

func TestResolver_OwnerPassesAllPermissionsAndSkipsRolePermissionsQuery(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	ownerCode := domain.BuiltinRoleOwner

	resolver := access.NewResolver(access.Deps{
		SessionIdleTTL: 30 * time.Minute,
		Now:            func() time.Time { return now },
		Sessions: fakeSessionRepo{
			getFn: func(_ context.Context, companyID, id string) (domain.Session, error) {
				return domain.Session{
					ID: id, CompanyID: companyID, UserID: "owner-1",
					LastUsedAt: now, ExpiresAt: now.Add(time.Hour),
				}, nil
			},
		},
		Users: fakeUserRepo{
			getFn: func(_ context.Context, companyID, id string) (domain.User, error) {
				return domain.User{ID: id, CompanyID: companyID, Status: domain.UserStatusActive}, nil
			},
		},
		UserRoles: fakeUserRoleRepo{
			listFn: func(_ context.Context, _, _, _ string) ([]domain.Role, error) {
				return []domain.Role{
					{ID: "role-owner", Code: &ownerCode, Status: domain.RoleStatusActive},
				}, nil
			},
		},
		Roles: fakeRoleRepo{
			permsFn: func(_ context.Context, _ []string) ([]string, error) {
				t.Fatal("GetPermissionsByRoleIDs must not be called when subject is owner")
				return nil, nil
			},
		},
	})

	acc, err := resolver.Resolve(context.Background(), middleware.Subject{
		CompanyID: "comp-1",
		UserID:    "owner-1",
		SessionID: "sess-1",
	})
	require.NoError(t, err)
	assert.True(t, acc.Active)
	assert.True(t, acc.IsOwner)
	assert.True(t, acc.Has("kode.baru.apa.saja"))
	assert.True(t, acc.Has("org.user.manage"))
}
