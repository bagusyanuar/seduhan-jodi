package infrastructure_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/infrastructure"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
)

func TestLoginAttemptRepository_ListPostgres(t *testing.T) {
	db := openIsolatedGormDB(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	companyRepo := infrastructure.NewCompanyRepository(db)
	userRepo := infrastructure.NewUserRepository(db)
	attemptRepo := infrastructure.NewLoginAttemptRepository(db)

	base := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	comp := domain.NewCompany("PT Seduhan", base)
	require.NoError(t, companyRepo.Create(ctx, comp))

	u1 := domain.NewUser(comp.ID, "Andi", "andi", nil, false, nil, base)
	u2 := domain.NewUser(comp.ID, "Budi", "budi", nil, false, nil, base)
	require.NoError(t, userRepo.Create(ctx, u1))
	require.NoError(t, userRepo.Create(ctx, u2))

	reasonUnknown := domain.FailureReasonUnknownIdentifier
	reasonWrong := domain.FailureReasonWrongPassword
	ip := "127.0.0.1"
	ua := "TestAgent/1.0"

	t1 := base.Add(1 * time.Minute)
	t2 := base.Add(2 * time.Minute)
	t3 := base.Add(3 * time.Minute)
	t4 := base.Add(4 * time.Minute)

	rows := []domain.LoginAttempt{
		domain.NewLoginAttempt(comp.ID, "ghost@example.com", nil, false, &reasonUnknown, &ip, &ua, t1),
		domain.NewLoginAttempt(comp.ID, "andi", &u1.ID, false, &reasonWrong, &ip, &ua, t2),
		domain.NewLoginAttempt(comp.ID, "andi", &u1.ID, true, nil, &ip, &ua, t3),
		domain.NewLoginAttempt(comp.ID, "budi", &u2.ID, true, nil, &ip, &ua, t4),
	}
	for _, row := range rows {
		require.NoError(t, attemptRepo.Create(ctx, row))
	}

	// Unfiltered: newest first
	all, total, err := attemptRepo.List(ctx, comp.ID, domain.LoginAttemptFilter{}, domain.ListParams{Page: 1, PerPage: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(4), total)
	require.Len(t, all, 4)
	assert.Equal(t, rows[3].ID, all[0].ID)
	assert.Equal(t, rows[2].ID, all[1].ID)
	assert.Equal(t, rows[1].ID, all[2].ID)
	assert.Equal(t, rows[0].ID, all[3].ID)

	// Filter by user_id
	byUser, total, err := attemptRepo.List(ctx, comp.ID, domain.LoginAttemptFilter{UserID: &u1.ID}, domain.ListParams{Page: 1, PerPage: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	require.Len(t, byUser, 2)
	assert.Equal(t, rows[2].ID, byUser[0].ID)
	assert.Equal(t, rows[1].ID, byUser[1].ID)

	// Filter by succeeded=false
	falseVal := false
	failed, total, err := attemptRepo.List(ctx, comp.ID, domain.LoginAttemptFilter{Succeeded: &falseVal}, domain.ListParams{Page: 1, PerPage: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	require.Len(t, failed, 2)
	assert.Equal(t, rows[1].ID, failed[0].ID)
	assert.Equal(t, rows[0].ID, failed[1].ID)

	// Filter by succeeded=true
	trueVal := true
	succeeded, total, err := attemptRepo.List(ctx, comp.ID, domain.LoginAttemptFilter{Succeeded: &trueVal}, domain.ListParams{Page: 1, PerPage: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	require.Len(t, succeeded, 2)
	assert.Equal(t, rows[3].ID, succeeded[0].ID)
	assert.Equal(t, rows[2].ID, succeeded[1].ID)

	// Filter by from and to (inclusive boundaries)
	ranged, total, err := attemptRepo.List(ctx, comp.ID, domain.LoginAttemptFilter{From: &t2, To: &t3}, domain.ListParams{Page: 1, PerPage: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	require.Len(t, ranged, 2)
	assert.Equal(t, rows[2].ID, ranged[0].ID)
	assert.Equal(t, rows[1].ID, ranged[1].ID)

	// Pagination: page 2, per_page 2
	page2, total, err := attemptRepo.List(ctx, comp.ID, domain.LoginAttemptFilter{}, domain.ListParams{Page: 2, PerPage: 2})
	require.NoError(t, err)
	assert.Equal(t, int64(4), total)
	require.Len(t, page2, 2)
	assert.Equal(t, rows[1].ID, page2[0].ID)
	assert.Equal(t, rows[0].ID, page2[1].ID)

	// Company isolation: random company ID returns empty
	other, total, err := attemptRepo.List(ctx, idgen.New(), domain.LoginAttemptFilter{}, domain.ListParams{Page: 1, PerPage: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Empty(t, other)
}
