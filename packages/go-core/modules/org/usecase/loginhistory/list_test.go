package loginhistory_test

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/loginhistory"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
)

type fakeAttemptRepo struct {
	attempts []domain.LoginAttempt
	err      error
}

func (r *fakeAttemptRepo) Create(_ context.Context, a domain.LoginAttempt) error {
	r.attempts = append(r.attempts, a)
	return nil
}

func (r *fakeAttemptRepo) List(_ context.Context, companyID string, filter domain.LoginAttemptFilter, params domain.ListParams) ([]domain.LoginAttempt, int64, error) {
	if r.err != nil {
		return nil, 0, r.err
	}

	var matched []domain.LoginAttempt
	for _, a := range r.attempts {
		if a.CompanyID != companyID {
			continue
		}
		if filter.UserID != nil && (a.UserID == nil || *a.UserID != *filter.UserID) {
			continue
		}
		if filter.Succeeded != nil && a.Succeeded != *filter.Succeeded {
			continue
		}
		if filter.From != nil && a.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && a.CreatedAt.After(*filter.To) {
			continue
		}
		matched = append(matched, a)
	}

	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})

	total := int64(len(matched))
	start := params.Offset()
	if start >= len(matched) {
		return []domain.LoginAttempt{}, total, nil
	}
	end := start + params.PerPage
	if params.PerPage <= 0 || end > len(matched) {
		end = len(matched)
	}
	return matched[start:end], total, nil
}

type spyUserReader struct {
	users     map[string]domain.UserSummary
	calls     int
	lastIDs   []string
	returnErr error
}

func (r *spyUserReader) GetByIDs(_ context.Context, _ string, ids []string) ([]domain.UserSummary, error) {
	r.calls++
	r.lastIDs = append([]string(nil), ids...)
	if r.returnErr != nil {
		return nil, r.returnErr
	}
	out := make([]domain.UserSummary, 0, len(ids))
	for _, id := range ids {
		if u, ok := r.users[id]; ok {
			out = append(out, u)
		}
	}
	return out, nil
}

func strPtr(s string) *string { return &s }

func TestListUsecase_FiltersOrderingPaginationAndBatchUserLoad(t *testing.T) {
	ctx := context.Background()
	companyA := idgen.New()
	companyB := idgen.New()
	user1 := idgen.New()
	user2 := idgen.New()
	base := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)

	repo := &fakeAttemptRepo{
		attempts: []domain.LoginAttempt{
			{
				ID:            idgen.New(),
				CompanyID:     companyA,
				Identifier:    "unknown@example.com",
				UserID:        nil,
				Succeeded:     false,
				FailureReason: strPtr(domain.FailureReasonUnknownIdentifier),
				CreatedAt:     base.Add(1 * time.Minute),
			},
			{
				ID:            idgen.New(),
				CompanyID:     companyA,
				Identifier:    "andi",
				UserID:        &user1,
				Succeeded:     false,
				FailureReason: strPtr(domain.FailureReasonWrongPassword),
				CreatedAt:     base.Add(2 * time.Minute),
			},
			{
				ID:         idgen.New(),
				CompanyID:  companyA,
				Identifier: "andi",
				UserID:     &user1,
				Succeeded:  true,
				CreatedAt:  base.Add(3 * time.Minute),
			},
			{
				ID:         idgen.New(),
				CompanyID:  companyA,
				Identifier: "budi",
				UserID:     &user2,
				Succeeded:  true,
				CreatedAt:  base.Add(4 * time.Minute),
			},
			{
				ID:         idgen.New(),
				CompanyID:  companyB,
				Identifier: "other",
				UserID:     &user1,
				Succeeded:  true,
				CreatedAt:  base.Add(5 * time.Minute),
			},
		},
	}

	users := &spyUserReader{
		users: map[string]domain.UserSummary{
			user1: {ID: user1, Name: "Andi Pratama"},
			user2: {ID: user2, Name: "Budi Santoso"},
		},
	}

	uc := loginhistory.NewListUsecase(loginhistory.ListDeps{
		LoginAttempts: repo,
		Users:         users,
	})

	// All attempts for companyA: newest first, batch-loads user1 & user2 in 1 query,
	// deduplicates user1, and leaves unrecognized attempt with nil User.
	items, total, err := uc.List(ctx, companyA, domain.LoginAttemptFilter{}, domain.ListParams{Page: 1, PerPage: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(4), total)
	require.Len(t, items, 4)
	assert.Equal(t, 1, users.calls, "user names must be batch-loaded in one query")
	assert.ElementsMatch(t, []string{user1, user2}, users.lastIDs)

	assert.Equal(t, "budi", items[0].Attempt.Identifier)
	require.NotNil(t, items[0].User)
	assert.Equal(t, "Budi Santoso", items[0].User.Name)

	assert.Equal(t, "andi", items[1].Attempt.Identifier)
	assert.True(t, items[1].Attempt.Succeeded)
	require.NotNil(t, items[1].User)

	assert.Equal(t, "andi", items[2].Attempt.Identifier)
	assert.False(t, items[2].Attempt.Succeeded)
	require.NotNil(t, items[2].Attempt.FailureReason)
	assert.Equal(t, domain.FailureReasonWrongPassword, *items[2].Attempt.FailureReason)

	assert.Equal(t, "unknown@example.com", items[3].Attempt.Identifier)
	assert.Nil(t, items[3].User, "unrecognized identifier must have nil user")

	// Filter by user_id
	items, total, err = uc.List(ctx, companyA, domain.LoginAttemptFilter{UserID: &user1}, domain.ListParams{Page: 1, PerPage: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	require.Len(t, items, 2)

	// Filter by succeeded=false
	falseVal := false
	items, total, err = uc.List(ctx, companyA, domain.LoginAttemptFilter{Succeeded: &falseVal}, domain.ListParams{Page: 1, PerPage: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	require.Len(t, items, 2)

	// Filter by from/to
	from := base.Add(2 * time.Minute)
	to := base.Add(3 * time.Minute)
	items, total, err = uc.List(ctx, companyA, domain.LoginAttemptFilter{From: &from, To: &to}, domain.ListParams{Page: 1, PerPage: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	require.Len(t, items, 2)

	// Pagination: page 2, per_page 2
	items, total, err = uc.List(ctx, companyA, domain.LoginAttemptFilter{}, domain.ListParams{Page: 2, PerPage: 2})
	require.NoError(t, err)
	assert.Equal(t, int64(4), total)
	require.Len(t, items, 2)
	assert.Equal(t, "unknown@example.com", items[1].Attempt.Identifier)
}

func TestListUsecase_NoUserIDsSkipsUserReaderAndPropagatesErrors(t *testing.T) {
	ctx := context.Background()
	companyID := idgen.New()
	users := &spyUserReader{}

	repo := &fakeAttemptRepo{
		attempts: []domain.LoginAttempt{
			{
				ID:            idgen.New(),
				CompanyID:     companyID,
				Identifier:    "ghost",
				UserID:        nil,
				Succeeded:     false,
				FailureReason: strPtr(domain.FailureReasonUnknownIdentifier),
				CreatedAt:     time.Now().UTC(),
			},
		},
	}

	uc := loginhistory.NewListUsecase(loginhistory.ListDeps{
		LoginAttempts: repo,
		Users:         users,
	})

	items, total, err := uc.List(ctx, companyID, domain.LoginAttemptFilter{}, domain.ListParams{Page: 1, PerPage: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, items, 1)
	assert.Nil(t, items[0].User)
	assert.Equal(t, 0, users.calls, "should not query UserReader when no attempts have a UserID")

	// Empty result
	items, total, err = uc.List(ctx, idgen.New(), domain.LoginAttemptFilter{}, domain.ListParams{Page: 1, PerPage: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Empty(t, items)

	// Repo error
	repo.err = errors.New("db down")
	_, _, err = uc.List(ctx, companyID, domain.LoginAttemptFilter{}, domain.ListParams{Page: 1, PerPage: 20})
	require.Error(t, err)
}
