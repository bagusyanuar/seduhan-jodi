package org_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/infrastructure"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/role"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/user"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

type barrierUserRoleRepo struct {
	domain.UserRoleRepository
	afterCounted chan struct{}
	proceed      chan struct{}
}

func (b *barrierUserRoleRepo) CountActiveUsersByRole(ctx context.Context, companyID, roleID string) (int64, error) {
	n, err := b.UserRoleRepository.CountActiveUsersByRole(ctx, companyID, roleID)
	if err == nil {
		close(b.afterCounted)
		<-b.proceed
	}
	return n, err
}

type signalRoleRepo struct {
	domain.RoleRepository
	beforeShare chan struct{}
}

func (s *signalRoleRepo) GetByIDsForShare(ctx context.Context, companyID string, ids []string) ([]domain.Role, error) {
	close(s.beforeShare)
	return s.RoleRepository.GetByIDsForShare(ctx, companyID, ids)
}

// TestRoleDeactivate_ConcurrentWithUserAssignment_Postgres verifies ORG-C-02 / BR-CORE-ORG-023:
// deactivating a role while another transaction assigns it to an active user cannot leave
// an inactive role assigned to an active user.
func TestRoleDeactivate_ConcurrentWithUserAssignment_Postgres(t *testing.T) {
	db := openIsolatedGormDB(t, zap.NewNop())
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	now := time.Now().UTC()
	companyRepo := infrastructure.NewCompanyRepository(db)
	userRepo := infrastructure.NewUserRepository(db)
	roleRepo := infrastructure.NewRoleRepository(db)
	userRoleRepo := infrastructure.NewUserRoleRepository(db)
	permRepo := infrastructure.NewPermissionRepository(db)
	sessionRepo := infrastructure.NewSessionRepository(db)
	txMgr := trx.NewGormManager(db)
	aud := audit.NewRecorder(db)

	comp := domain.NewCompany("Seduhan Jodi", now)
	require.NoError(t, companyRepo.Create(ctx, comp))

	actorID := idgen.New()
	ctx = contextutil.WithScope(ctx, contextutil.Scope{
		CompanyID: comp.ID,
		UserID:    actorID,
	})
	targetRole := domain.NewRole(comp.ID, nil, "Kasir", nil, &actorID, now)
	otherRole := domain.NewRole(comp.ID, nil, "Barista", nil, &actorID, now)
	require.NoError(t, roleRepo.Create(ctx, targetRole))
	require.NoError(t, roleRepo.Create(ctx, otherRole))

	activeUser := domain.NewUser(comp.ID, "Budi", "budi", nil, false, &actorID, now)
	require.NoError(t, userRepo.Create(ctx, activeUser))
	require.NoError(t, userRoleRepo.ReplaceUserRoles(ctx, comp.ID, activeUser.ID, []string{otherRole.ID}, &actorID, now))

	afterCounted := make(chan struct{})
	proceed := make(chan struct{})
	beforeShare := make(chan struct{})

	roleSvc := role.NewService(role.Deps{
		Tx:          txMgr,
		Audit:       aud,
		Roles:       roleRepo,
		UserRoles:   &barrierUserRoleRepo{UserRoleRepository: userRoleRepo, afterCounted: afterCounted, proceed: proceed},
		Permissions: permRepo,
		Invalidator: domain.NoopAccessInvalidator{},
		Log:         zap.NewNop(),
	})

	updateUserUC := user.NewUpdateUsecase(user.UpdateDeps{
		Tx:          txMgr,
		Audit:       aud,
		Users:       userRepo,
		Roles:       &signalRoleRepo{RoleRepository: roleRepo, beforeShare: beforeShare},
		UserRoles:   userRoleRepo,
		Sessions:    sessionRepo,
		Invalidator: domain.NoopAccessInvalidator{},
	})

	deactErrCh := make(chan error, 1)
	go func() {
		_, err := roleSvc.Deactivate(ctx, comp.ID, actorID, true, targetRole.ID)
		deactErrCh <- err
	}()

	// Wait until tx A has counted active users (0) and holds the role lock.
	<-afterCounted

	assignErrCh := make(chan error, 1)
	go func() {
		_, err := updateUserUC.Update(ctx, comp.ID, actorID, true, activeUser.ID, user.UpdateInput{
			Name:     activeUser.Name,
			Username: activeUser.Username,
			RoleIDs:  []string{targetRole.ID},
			Version:  activeUser.Version,
		})
		assignErrCh <- err
	}()

	// Wait until tx B is about to acquire FOR SHARE on targetRole, then give it a moment to block on the row lock.
	select {
	case <-beforeShare:
		time.Sleep(100 * time.Millisecond)
		close(proceed)
	case err := <-assignErrCh:
		close(proceed)
		t.Fatalf("assign returned early before GetByIDsForShare: %v", err)
	}

	deactErr := <-deactErrCh
	assignErr := <-assignErrCh

	// tx A acquired FOR UPDATE first and deactivated the role; tx B blocked on FOR SHARE
	// and then observed status = inactive, so tx B must fail with ErrInvalidRoles.
	require.NoError(t, deactErr)
	require.ErrorIs(t, assignErr, user.ErrInvalidRoles)

	finalRole, err := roleRepo.GetByID(ctx, comp.ID, targetRole.ID)
	require.NoError(t, err)
	activeCount, err := userRoleRepo.CountActiveUsersByRole(ctx, comp.ID, targetRole.ID)
	require.NoError(t, err)
	assert.False(t, finalRole.Status == domain.RoleStatusInactive && activeCount > 0, "inactive role must not remain assigned to an active user")
}
