package auth_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/auth"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/limiter"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/password"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

type stubCompanyReader struct {
	profile domain.CompanyProfile
}

func (r stubCompanyReader) Default(context.Context) (domain.CompanyProfile, error) {
	return r.profile, nil
}

func (r stubCompanyReader) Get(_ context.Context, companyID string) (domain.CompanyProfile, error) {
	if r.profile.ID != companyID {
		return domain.CompanyProfile{}, domain.ErrCompanyNotFound
	}
	return r.profile, nil
}

func (r stubCompanyReader) TaxStatus(context.Context, string) (domain.TaxStatus, error) {
	return domain.TaxStatus{}, nil
}

type stubPermissionRepo struct {
	perms []domain.Permission
}

func (r stubPermissionRepo) ListAll(context.Context) ([]domain.Permission, error) {
	return r.perms, nil
}

func (r stubPermissionRepo) ListByCodes(context.Context, []string) ([]domain.Permission, error) {
	return r.perms, nil
}

func (r stubPermissionRepo) CountAll(context.Context) (int, error) {
	return len(r.perms), nil
}

type spyInvalidator struct {
	users []string
}

func (s *spyInvalidator) InvalidateUser(_, userID string) {
	s.users = append(s.users, userID)
}

func (s *spyInvalidator) InvalidateCompany(string) {}

func TestMeUsecase_Get(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	companyID := idgen.New()
	user := domain.NewUser(companyID, "Budi", "budi", nil, false, nil, now)

	users := newMemUserRepo()
	users.users[user.ID] = user

	uc := auth.NewMeUsecase(auth.MeDeps{
		Users:     users,
		Companies: stubCompanyReader{profile: domain.CompanyProfile{ID: companyID, Name: "PT Yuli"}},
		Permissions: stubPermissionRepo{perms: []domain.Permission{
			{Code: "org.user.view"},
			{Code: "org.user.manage"},
			{Code: "org.role.view"},
		}},
	})

	t.Run("non-owner gets sorted effective permissions", func(t *testing.T) {
		t.Parallel()
		res, err := uc.Get(context.Background(), companyID, user.ID, middleware.Access{
			Active: true,
			Permissions: map[string]struct{}{
				"org.user.view": {},
				"org.role.view": {},
			},
		})
		require.NoError(t, err)
		assert.Equal(t, user.ID, res.User.ID)
		assert.Equal(t, "PT Yuli", res.Company.Name)
		assert.False(t, res.IsOwner)
		assert.Equal(t, []string{"org.role.view", "org.user.view"}, res.Permissions)
	})

	t.Run("owner gets full catalog permissions", func(t *testing.T) {
		t.Parallel()
		res, err := uc.Get(context.Background(), companyID, user.ID, middleware.Access{
			Active:  true,
			IsOwner: true,
		})
		require.NoError(t, err)
		assert.True(t, res.IsOwner)
		assert.Equal(t, []string{"org.user.view", "org.user.manage", "org.role.view"}, res.Permissions)
	})
}

type updatableIdentityRepo struct {
	memIdentityRepo
}

func (r *updatableIdentityRepo) Update(_ context.Context, idn domain.UserIdentity) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.identities {
		if r.identities[i].ID == idn.ID {
			r.identities[i] = idn
			return nil
		}
	}
	return domain.ErrIdentityNotFound
}

type updatableSessionRepo struct {
	memSessionRepo
}

func (r *updatableSessionRepo) ListActiveByUser(_ context.Context, companyID, userID string, now time.Time, idleTTL time.Duration) ([]domain.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Session
	for _, s := range r.sessions {
		if s.CompanyID == companyID && s.UserID == userID && s.IsActive(now, idleTTL) {
			out = append(out, s)
		}
	}
	return out, nil
}

func (r *updatableSessionRepo) RevokeByUser(_ context.Context, companyID, userID, reason string, at time.Time, exceptSessionID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, s := range r.sessions {
		if s.CompanyID == companyID && s.UserID == userID && s.RevokedAt == nil && id != exceptSessionID {
			s.RevokedAt = &at
			s.RevokedReason = &reason
			r.sessions[id] = s
		}
	}
	return nil
}

func TestChangePasswordUsecase(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	companyID := idgen.New()
	oldHash, err := password.HashWithCost("OldPass1!", 4)
	require.NoError(t, err)

	setupFixture := func(mustChange bool) (*auth.ChangePasswordUsecase, *memUserRepo, *updatableIdentityRepo, *updatableSessionRepo, *stubAudit, *spyInvalidator, domain.User, string, string) {
		users := newMemUserRepo()
		idns := &updatableIdentityRepo{}
		sessions := &updatableSessionRepo{memSessionRepo: *newMemSessionRepo()}
		aud := &stubAudit{}
		inv := &spyInvalidator{}

		u := domain.NewUser(companyID, "Budi", "budi", nil, mustChange, nil, now)
		users.users[u.ID] = u
		idns.identities = append(idns.identities, domain.NewPasswordIdentity(companyID, u.ID, oldHash, now))

		curSess := domain.NewSession(companyID, u.ID, "hash1", nil, nil, now, now.Add(24*time.Hour))
		otherSess := domain.NewSession(companyID, u.ID, "hash2", nil, nil, now, now.Add(24*time.Hour))
		sessions.sessions[curSess.ID] = curSess
		sessions.sessions[otherSess.ID] = otherSess

		lim := limiter.NewMemoryRateLimiter(limiter.WithNow(func() time.Time { return now }))

		uc := auth.NewChangePasswordUsecase(auth.ChangePasswordDeps{
			Tx:                 noopTx{},
			Audit:              aud,
			Users:              users,
			Identities:         idns,
			Sessions:           sessions,
			Limiter:            lim,
			Invalidator:        inv,
			LockoutMaxAttempts: 3,
			LockoutDuration:    15 * time.Minute,
			Now:                func() time.Time { return now },
		})
		return uc, users, idns, sessions, aud, inv, u, curSess.ID, otherSess.ID
	}

	t.Run("success clears must_change_password and revokes only other sessions", func(t *testing.T) {
		t.Parallel()
		uc, users, idns, sessions, aud, inv, u, curID, otherID := setupFixture(true)

		err := uc.ChangePassword(context.Background(), companyID, u.ID, curID, "OldPass1!", "NewPass2@")
		require.NoError(t, err)

		updatedUser := users.users[u.ID]
		assert.False(t, updatedUser.MustChangePassword)

		updatedIdn := idns.identities[0]
		require.NotNil(t, updatedIdn.PasswordHash)
		assert.NoError(t, password.Compare(*updatedIdn.PasswordHash, "NewPass2@"))

		assert.Nil(t, sessions.sessions[curID].RevokedAt, "current session must stay active")
		require.NotNil(t, sessions.sessions[otherID].RevokedAt, "other sessions must be revoked")
		assert.Equal(t, domain.RevokeReasonPasswordChanged, *sessions.sessions[otherID].RevokedReason)

		assert.Equal(t, []string{u.ID}, inv.users)
		require.Len(t, aud.entries, 1)
		assert.Equal(t, "org.auth.password_changed", aud.entries[0].entry.Action)
	})

	t.Run("same password as current returns ErrPasswordSameAsCurrent", func(t *testing.T) {
		t.Parallel()
		uc, _, _, _, _, _, u, curID, _ := setupFixture(false)

		err := uc.ChangePassword(context.Background(), companyID, u.ID, curID, "OldPass1!", "OldPass1!")
		assert.ErrorIs(t, err, auth.ErrPasswordSameAsCurrent)
	})

	t.Run("password over 72 bytes returns ErrPasswordTooLong", func(t *testing.T) {
		t.Parallel()
		uc, _, _, _, _, _, u, curID, _ := setupFixture(false)

		tooLong := "Aa1!" + strings.Repeat("x", 69)
		err := uc.ChangePassword(context.Background(), companyID, u.ID, curID, "OldPass1!", tooLong)
		assert.ErrorIs(t, err, password.ErrPasswordTooLong)
	})

	t.Run("wrong current password locks after max attempts", func(t *testing.T) {
		t.Parallel()
		uc, _, _, _, _, _, u, curID, _ := setupFixture(false)

		for range 3 {
			err := uc.ChangePassword(context.Background(), companyID, u.ID, curID, "Wrong1!", "NewPass2@")
			assert.ErrorIs(t, err, domain.ErrCurrentPasswordWrong)
		}

		err := uc.ChangePassword(context.Background(), companyID, u.ID, curID, "OldPass1!", "NewPass2@")
		var lockedErr *auth.LockedError
		require.True(t, errors.As(err, &lockedErr))
		assert.True(t, lockedErr.LockedUntil.After(now))
	})
}

func TestLogoutAllUsecase(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	companyID := idgen.New()
	userID := idgen.New()

	sessions := &updatableSessionRepo{memSessionRepo: *newMemSessionRepo()}
	s1 := domain.NewSession(companyID, userID, "h1", nil, nil, now, now.Add(time.Hour))
	s2 := domain.NewSession(companyID, userID, "h2", nil, nil, now, now.Add(time.Hour))
	sessions.sessions[s1.ID] = s1
	sessions.sessions[s2.ID] = s2

	aud := &stubAudit{}
	inv := &spyInvalidator{}

	uc := auth.NewLogoutAllUsecase(auth.LogoutAllDeps{
		Tx:          noopTx{},
		Audit:       aud,
		Sessions:    sessions,
		Invalidator: inv,
		Now:         func() time.Time { return now },
	})

	err := uc.LogoutAll(context.Background(), companyID, userID, s1.ID)
	require.NoError(t, err)

	require.NotNil(t, sessions.sessions[s1.ID].RevokedAt)
	require.NotNil(t, sessions.sessions[s2.ID].RevokedAt)
	assert.Equal(t, domain.RevokeReasonLogoutAll, *sessions.sessions[s1.ID].RevokedReason)
	assert.Equal(t, []string{userID}, inv.users)
	require.Len(t, aud.entries, 1)
	assert.Equal(t, "org.auth.logout_all", aud.entries[0].entry.Action)
}

func TestSessionsUsecase(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	companyID := idgen.New()
	userID := idgen.New()
	otherUserID := idgen.New()

	sessions := &updatableSessionRepo{memSessionRepo: *newMemSessionRepo()}
	s1 := domain.NewSession(companyID, userID, "secret-hash-1", nil, nil, now, now.Add(time.Hour))
	s2 := domain.NewSession(companyID, userID, "secret-hash-2", nil, nil, now, now.Add(time.Hour))
	revokedAt := now.Add(-time.Minute)
	sRevoked := domain.NewSession(companyID, userID, "secret-hash-3", nil, nil, now, now.Add(time.Hour))
	sRevoked.RevokedAt = &revokedAt
	sOther := domain.NewSession(companyID, otherUserID, "secret-hash-4", nil, nil, now, now.Add(time.Hour))

	sessions.sessions[s1.ID] = s1
	sessions.sessions[s2.ID] = s2
	sessions.sessions[sRevoked.ID] = sRevoked
	sessions.sessions[sOther.ID] = sOther

	aud := &stubAudit{}
	inv := &spyInvalidator{}
	uc := auth.NewSessionsUsecase(auth.SessionsDeps{
		Tx:             noopTx{},
		Audit:          aud,
		Sessions:       sessions,
		Invalidator:    inv,
		SessionIdleTTL: 24 * time.Hour,
		Now:            func() time.Time { return now },
	})

	list, err := uc.List(context.Background(), companyID, userID, s1.ID)
	require.NoError(t, err)
	require.Len(t, list, 2)

	currentCount := 0
	for _, item := range list {
		if item.Current {
			currentCount++
			assert.Equal(t, s1.ID, item.ID)
		}
	}
	assert.Equal(t, 1, currentCount)

	// Revoking another user's session returns ErrSessionNotFound.
	err = uc.Revoke(context.Background(), companyID, userID, sOther.ID)
	assert.ErrorIs(t, err, domain.ErrSessionNotFound)

	// Revoking invalid UUID returns ErrSessionNotFound.
	err = uc.Revoke(context.Background(), companyID, userID, "not-a-uuid")
	assert.ErrorIs(t, err, domain.ErrSessionNotFound)

	// Revoking own session succeeds.
	err = uc.Revoke(context.Background(), companyID, userID, s2.ID)
	require.NoError(t, err)
	require.NotNil(t, sessions.sessions[s2.ID].RevokedAt)
	assert.Equal(t, domain.RevokeReasonRevokedByUser, *sessions.sessions[s2.ID].RevokedReason)
	assert.Equal(t, []string{userID}, inv.users)
	require.Len(t, aud.entries, 1)
	assert.Equal(t, "org.session.revoke", aud.entries[0].entry.Action)
}

func TestProfileUsecase_UpdateName(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	companyID := idgen.New()
	users := newMemUserRepo()
	u := domain.NewUser(companyID, "Budi Lama", "budi", nil, false, nil, now)
	users.users[u.ID] = u
	aud := &stubAudit{}

	uc := auth.NewProfileUsecase(auth.ProfileDeps{
		Tx:    noopTx{},
		Audit: aud,
		Users: users,
		Now:   func() time.Time { return now },
	})

	updated, err := uc.UpdateName(context.Background(), companyID, u.ID, "  Budi Baru  ")
	require.NoError(t, err)
	assert.Equal(t, "Budi Baru", updated.Name)
	assert.Equal(t, "Budi Baru", users.users[u.ID].Name)
	require.Len(t, aud.entries, 1)
	assert.Equal(t, "org.user.update_profile", aud.entries[0].entry.Action)
}
