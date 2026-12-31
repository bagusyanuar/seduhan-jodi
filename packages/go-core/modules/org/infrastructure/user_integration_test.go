package infrastructure_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/infrastructure"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/user"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/ptr"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/outbox"
)

type failingAuditRecorder struct {
	err error
}

func (f failingAuditRecorder) Record(context.Context, audit.Entry) error {
	return f.err
}

// barrierUserRoleRepo wraps domain.UserRoleRepository and pauses in CountActiveOwners
// until a second caller arrives (or timeout elapses). With ORG-C-01 FOR UPDATE in place,
// the second tx blocks on the row lock so the first times out and commits before the second
// reads CountActiveOwners; without the lock, both meet at the barrier and read 2 owners.
type barrierUserRoleRepo struct {
	domain.UserRoleRepository
	arrivals atomic.Int32
	bothIn   chan struct{}
	once     sync.Once
	timeout  time.Duration
}

func newBarrierUserRoleRepo(inner domain.UserRoleRepository, timeout time.Duration) *barrierUserRoleRepo {
	return &barrierUserRoleRepo{
		UserRoleRepository: inner,
		bothIn:             make(chan struct{}),
		timeout:            timeout,
	}
}

func (b *barrierUserRoleRepo) CountActiveOwners(ctx context.Context, companyID string) (int64, error) {
	if b.arrivals.Add(1) >= 2 {
		b.once.Do(func() { close(b.bothIn) })
	}
	select {
	case <-b.bothIn:
	case <-time.After(b.timeout):
	case <-ctx.Done():
		return 0, ctx.Err()
	}
	return b.UserRoleRepository.CountActiveOwners(ctx, companyID)
}

func TestDeactivate_ConcurrentTwoOwnersLeavesOneOwner_Postgres(t *testing.T) {
	db := openIsolatedGormDB(t)
	txMgr := trx.NewGormManager(db)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	now := time.Now().UTC()
	companyRepo := infrastructure.NewCompanyRepository(db)
	userRepo := infrastructure.NewUserRepository(db)
	roleRepo := infrastructure.NewRoleRepository(db)
	userRoleRepo := infrastructure.NewUserRoleRepository(db)
	sessionRepo := infrastructure.NewSessionRepository(db)

	comp := domain.NewCompany("Yuli Warehouse", now)
	require.NoError(t, companyRepo.Create(ctx, comp))

	ownerRole := domain.NewRole(comp.ID, ptr.Ptr(domain.BuiltinRoleOwner), "Owner", nil, nil, now)
	require.NoError(t, roleRepo.Create(ctx, ownerRole))

	owner1 := domain.NewUser(comp.ID, "Owner Satu", "owner.one", nil, false, nil, now)
	owner2 := domain.NewUser(comp.ID, "Owner Dua", "owner.two", nil, false, nil, now)
	require.NoError(t, userRepo.Create(ctx, owner1))
	require.NoError(t, userRepo.Create(ctx, owner2))
	require.NoError(t, userRoleRepo.ReplaceUserRoles(ctx, comp.ID, owner1.ID, []string{ownerRole.ID}, nil, now))
	require.NoError(t, userRoleRepo.ReplaceUserRoles(ctx, comp.ID, owner2.ID, []string{ownerRole.ID}, nil, now))

	uc := user.NewDeactivateUsecase(user.DeactivateDeps{
		Tx:        txMgr,
		Audit:     audit.NewRecorder(db),
		Outbox:    outbox.NewPublisher(db),
		Users:     userRepo,
		Roles:     roleRepo,
		UserRoles: newBarrierUserRoleRepo(userRoleRepo, 500*time.Millisecond),
		Sessions:  sessionRepo,
	})

	start := make(chan struct{})
	errs := make([]error, 2)
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		<-start
		_, errs[0] = uc.Deactivate(ctx, comp.ID, owner1.ID, true, owner2.ID)
	}()
	go func() {
		defer wg.Done()
		<-start
		_, errs[1] = uc.Deactivate(ctx, comp.ID, owner2.ID, true, owner1.ID)
	}()

	close(start)
	wg.Wait()

	var successes, lastOwnerErrs int
	for _, err := range errs {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, domain.ErrLastOwner):
			lastOwnerErrs++
		default:
			t.Fatalf("unexpected error from concurrent deactivate: %v", err)
		}
	}
	assert.Equal(t, 1, successes, "expected exactly one deactivation to succeed")
	assert.Equal(t, 1, lastOwnerErrs, "expected the other deactivation to fail with ErrLastOwner")

	activeOwners, err := userRoleRepo.CountActiveOwners(ctx, comp.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), activeOwners)
}

func TestDeactivate_EventRolledBackWhenTransactionFails_Postgres(t *testing.T) {
	db := openIsolatedGormDB(t)
	txMgr := trx.NewGormManager(db)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	now := time.Now().UTC()
	companyRepo := infrastructure.NewCompanyRepository(db)
	userRepo := infrastructure.NewUserRepository(db)
	roleRepo := infrastructure.NewRoleRepository(db)
	userRoleRepo := infrastructure.NewUserRoleRepository(db)
	sessionRepo := infrastructure.NewSessionRepository(db)

	comp := domain.NewCompany("Yuli Warehouse", now)
	require.NoError(t, companyRepo.Create(ctx, comp))

	ownerRole := domain.NewRole(comp.ID, ptr.Ptr(domain.BuiltinRoleOwner), "Owner", nil, nil, now)
	staffRole := domain.NewRole(comp.ID, nil, "Staff", nil, nil, now)
	require.NoError(t, roleRepo.Create(ctx, ownerRole))
	require.NoError(t, roleRepo.Create(ctx, staffRole))

	actor := domain.NewUser(comp.ID, "Owner", "owner.one", nil, false, nil, now)
	target := domain.NewUser(comp.ID, "Staff", "staff.one", nil, false, nil, now)
	require.NoError(t, userRepo.Create(ctx, actor))
	require.NoError(t, userRepo.Create(ctx, target))
	require.NoError(t, userRoleRepo.ReplaceUserRoles(ctx, comp.ID, actor.ID, []string{ownerRole.ID}, nil, now))
	require.NoError(t, userRoleRepo.ReplaceUserRoles(ctx, comp.ID, target.ID, []string{staffRole.ID}, nil, now))

	auditErr := errors.New("audit insert failed")
	uc := user.NewDeactivateUsecase(user.DeactivateDeps{
		Tx:        txMgr,
		Audit:     failingAuditRecorder{err: auditErr},
		Outbox:    outbox.NewPublisher(db),
		Users:     userRepo,
		Roles:     roleRepo,
		UserRoles: userRoleRepo,
		Sessions:  sessionRepo,
	})

	_, err := uc.Deactivate(ctx, comp.ID, actor.ID, true, target.ID)
	require.ErrorIs(t, err, auditErr)

	var outboxCount int64
	require.NoError(t, db.Table("platform.outbox").Count(&outboxCount).Error)
	assert.Zero(t, outboxCount, "outbox event must be rolled back when transaction fails")

	got, err := userRepo.GetByID(ctx, comp.ID, target.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.UserStatusActive, got.Status, "user status must remain active after rollback")
}
