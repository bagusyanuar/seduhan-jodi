package auth_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/auth"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/limiter"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/password"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

// --- in-memory test doubles ---

type noopTx struct{}

func (noopTx) Execute(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type recordedAudit struct {
	scope contextutil.Scope
	entry audit.Entry
}

type stubAudit struct {
	mu      sync.Mutex
	entries []recordedAudit
}

func (a *stubAudit) Record(ctx context.Context, e audit.Entry) error {
	scope := contextutil.ScopeFrom(ctx)
	if scope.CompanyID == "" {
		return audit.ErrNoCompany
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.entries = append(a.entries, recordedAudit{scope: scope, entry: e})
	return nil
}

type stubInvalidator struct {
	mu    sync.Mutex
	users []string
}

func (i *stubInvalidator) InvalidateUser(companyID, userID string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.users = append(i.users, companyID+":"+userID)
}

func (i *stubInvalidator) InvalidateCompany(string) {}

type memUserRepo struct {
	mu    sync.Mutex
	users map[string]domain.User
}

func newMemUserRepo() *memUserRepo {
	return &memUserRepo{users: make(map[string]domain.User)}
}

func (r *memUserRepo) add(u domain.User) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[u.ID] = u
}

func (r *memUserRepo) GetByID(_ context.Context, companyID, id string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[id]
	if !ok || u.CompanyID != companyID {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (r *memUserRepo) GetByIDs(_ context.Context, _ string, _ []string) ([]domain.User, error) {
	return nil, nil
}

func (r *memUserRepo) GetByUsername(_ context.Context, companyID, username string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	norm := domain.NormalizeUsername(username)
	for _, u := range r.users {
		if u.CompanyID == companyID && u.Username == norm {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (r *memUserRepo) GetByEmail(_ context.Context, companyID, email string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	norm := domain.NormalizeEmail(email)
	for _, u := range r.users {
		if u.CompanyID == companyID && u.Email != nil && *u.Email == norm {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (r *memUserRepo) List(_ context.Context, _ string, _ domain.UserFilter, _ domain.ListParams) ([]domain.User, int64, error) {
	return nil, 0, nil
}

func (r *memUserRepo) Create(_ context.Context, u domain.User) error {
	r.add(u)
	return nil
}

func (r *memUserRepo) Update(_ context.Context, u domain.User) error {
	r.add(u)
	return nil
}

func (r *memUserRepo) UpdateLastLogin(_ context.Context, companyID, userID string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[userID]
	if !ok || u.CompanyID != companyID {
		return domain.ErrUserNotFound
	}
	u.LastLoginAt = &at
	r.users[userID] = u
	return nil
}

type memIdentityRepo struct {
	mu         sync.Mutex
	identities []domain.UserIdentity
	getCalls   int
}

func (r *memIdentityRepo) GetByUserAndProvider(_ context.Context, companyID, userID, provider string) (domain.UserIdentity, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.getCalls++
	for _, idn := range r.identities {
		if idn.CompanyID == companyID && idn.UserID == userID && idn.Provider == provider {
			return idn, nil
		}
	}
	return domain.UserIdentity{}, domain.ErrIdentityNotFound
}

func (r *memIdentityRepo) GetByProviderSubject(_ context.Context, _, _ string) (domain.UserIdentity, error) {
	return domain.UserIdentity{}, domain.ErrIdentityNotFound
}

func (r *memIdentityRepo) Create(_ context.Context, idn domain.UserIdentity) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.identities = append(r.identities, idn)
	return nil
}

func (r *memIdentityRepo) Update(_ context.Context, _ domain.UserIdentity) error { return nil }

type memSessionRepo struct {
	mu       sync.Mutex
	sessions map[string]domain.Session
}

func newMemSessionRepo() *memSessionRepo {
	return &memSessionRepo{sessions: make(map[string]domain.Session)}
}

func (r *memSessionRepo) GetByID(_ context.Context, companyID, id string) (domain.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.sessions[id]
	if !ok || s.CompanyID != companyID {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return s, nil
}

func (r *memSessionRepo) GetByIDForUpdate(_ context.Context, id string) (domain.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.sessions[id]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return s, nil
}

func (r *memSessionRepo) ListActiveByUser(_ context.Context, _, _ string, _ time.Time, _ time.Duration) ([]domain.Session, error) {
	return nil, nil
}

func (r *memSessionRepo) Create(_ context.Context, s domain.Session) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sessions[s.ID] = s
	return nil
}

func (r *memSessionRepo) Update(_ context.Context, s domain.Session) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.sessions[s.ID]; !ok {
		return domain.ErrSessionNotFound
	}
	r.sessions[s.ID] = s
	return nil
}

func (r *memSessionRepo) RevokeByUser(_ context.Context, _, _, _ string, _ time.Time, _ string) error {
	return nil
}

// serializingTx simulates row-level locking during parallel refresh tests.
type serializingTx struct {
	mu sync.Mutex
}

func (t *serializingTx) Execute(ctx context.Context, fn func(context.Context) error) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return fn(ctx)
}

type memLoginAttemptRepo struct {
	mu       sync.Mutex
	attempts []domain.LoginAttempt
}

func (r *memLoginAttemptRepo) Create(_ context.Context, a domain.LoginAttempt) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.attempts = append(r.attempts, a)
	return nil
}

func (r *memLoginAttemptRepo) List(_ context.Context, _ string, _ domain.LoginAttemptFilter, _ domain.ListParams) ([]domain.LoginAttempt, int64, error) {
	return nil, 0, nil
}

// --- test fixture ---

type authFixture struct {
	companyID   string
	user        domain.User
	inactive    domain.User
	password    string
	now         time.Time
	users       *memUserRepo
	identities  *memIdentityRepo
	sessions    *memSessionRepo
	attempts    *memLoginAttemptRepo
	audit       *stubAudit
	invalidator *stubInvalidator
	limiter     *limiter.MemoryRateLimiter
	tokens      *jwt.Manager
	logCore     *observer.ObservedLogs
	loginUC     auth.PasswordLogin
	refreshUC   *auth.RefreshUsecase
	logoutUC    *auth.LogoutUsecase
}

// fixtureHashCost is the bcrypt cost of the fixture's password hashes and of the login
// dummy hash. Cost 4 keeps tests that send many failed logins fast under -race.
const fixtureHashCost = 4

func newAuthFixture(t *testing.T, tx auth.RefreshDeps) *authFixture {
	t.Helper()
	return newAuthFixtureWithDummyCost(t, tx, fixtureHashCost)
}

// newAuthFixtureWithDummyCost builds the fixture with the given login dummy hash cost
// (0 = production default, password.DefaultCost).
func newAuthFixtureWithDummyCost(t *testing.T, tx auth.RefreshDeps, dummyCost int) *authFixture {
	t.Helper()
	_ = tx

	priv, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	jwtMgr, err := jwt.NewManager(jwt.Config{
		Issuer:     "warehouse-api",
		Audience:   "warehouse-api",
		SigningKey: priv,
	})
	require.NoError(t, err)

	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	companyID := idgen.New()
	email := "owner@yuli.id"
	user := domain.NewUser(companyID, "Owner Yuli", "owner", &email, false, nil, now)
	inactiveEmail := "inactive@yuli.id"
	inactive := domain.NewUser(companyID, "Inactive", "inactive", &inactiveEmail, false, nil, now)
	inactive.Status = domain.UserStatusInactive

	pw := "Secret#123"
	hash, err := password.HashWithCost(pw, fixtureHashCost)
	require.NoError(t, err)

	users := newMemUserRepo()
	users.add(user)
	users.add(inactive)

	identities := &memIdentityRepo{
		identities: []domain.UserIdentity{
			domain.NewPasswordIdentity(companyID, user.ID, hash, now),
			domain.NewPasswordIdentity(companyID, inactive.ID, hash, now),
		},
	}

	sessions := newMemSessionRepo()
	attempts := &memLoginAttemptRepo{}
	auditStub := &stubAudit{}
	inv := &stubInvalidator{}

	core, observed := observer.New(zap.DebugLevel)
	log := zap.New(core)

	f := &authFixture{
		companyID:   companyID,
		user:        user,
		inactive:    inactive,
		password:    pw,
		now:         now,
		users:       users,
		identities:  identities,
		sessions:    sessions,
		attempts:    attempts,
		audit:       auditStub,
		invalidator: inv,
		tokens:      jwtMgr,
		logCore:     observed,
	}
	f.limiter = limiter.NewMemoryRateLimiter(limiter.WithNow(func() time.Time { return f.now }))

	starter := auth.NewSessionStarter(auth.SessionStarterDeps{
		Sessions:       sessions,
		Users:          users,
		Tokens:         jwtMgr,
		AccessTokenTTL: 15 * time.Minute,
		SessionMaxTTL:  30 * 24 * time.Hour,
		Now:            func() time.Time { return f.now },
	})

	f.loginUC, err = auth.NewPasswordLogin(auth.LoginDeps{
		Tx:                 noopTx{},
		Audit:              auditStub,
		Users:              users,
		Identities:         identities,
		LoginAttempts:      attempts,
		Limiter:            f.limiter,
		Starter:            starter,
		Log:                log,
		LockoutMaxAttempts: 5,
		LockoutDuration:    15 * time.Minute,
		IPMaxFailures:      50,
		Now:                func() time.Time { return f.now },
		DummyHashCost:      dummyCost,
	})
	require.NoError(t, err)

	f.refreshUC = auth.NewRefreshUsecase(auth.RefreshDeps{
		Tx:             &serializingTx{},
		Audit:          auditStub,
		Sessions:       sessions,
		Users:          users,
		Tokens:         jwtMgr,
		Invalidator:    inv,
		Log:            log,
		AccessTokenTTL: 15 * time.Minute,
		SessionIdleTTL: 7 * 24 * time.Hour,
		GracePeriod:    30 * time.Second,
		Now:            func() time.Time { return f.now },
	})

	f.logoutUC = auth.NewLogoutUsecase(auth.LogoutDeps{
		Tx:             noopTx{},
		Audit:          auditStub,
		Sessions:       sessions,
		Invalidator:    inv,
		Log:            log,
		SessionIdleTTL: 7 * 24 * time.Hour,
		GracePeriod:    30 * time.Second,
		Now:            func() time.Time { return f.now },
	})

	return f
}

func TestPasswordLogin_SuccessAndIdenticalFailures(t *testing.T) {
	f := newAuthFixture(t, auth.RefreshDeps{})
	ctx := context.Background()
	client := auth.ClientInfo{IP: "10.0.0.1", UserAgent: "test-agent"}

	// Success via username (mixed case & whitespace normalized)
	tokens, loggedIn, err := f.loginUC.Login(ctx, f.companyID, "  Owner ", f.password, client)
	require.NoError(t, err)
	assert.NotEmpty(t, tokens.AccessToken)
	assert.NotEmpty(t, tokens.RefreshToken)
	assert.Equal(t, f.user.ID, loggedIn.ID)
	require.NotNil(t, loggedIn.LastLoginAt)

	// Audit written with scope even without Auth middleware
	require.Len(t, f.audit.entries, 1)
	assert.Equal(t, "org.auth.login", f.audit.entries[0].entry.Action)
	assert.Equal(t, f.companyID, f.audit.entries[0].scope.CompanyID)
	assert.Equal(t, f.user.ID, f.audit.entries[0].scope.UserID)

	// Three identical failure errors
	_, _, errUnknown := f.loginUC.Login(ctx, f.companyID, "nobody", f.password, client)
	_, _, errWrongPw := f.loginUC.Login(ctx, f.companyID, "owner", "Wrong#123", client)
	_, _, errInactive := f.loginUC.Login(ctx, f.companyID, "inactive", f.password, client)

	assert.ErrorIs(t, errUnknown, domain.ErrInvalidCredentials)
	assert.ErrorIs(t, errWrongPw, domain.ErrInvalidCredentials)
	assert.ErrorIs(t, errInactive, domain.ErrInvalidCredentials)
	assert.Equal(t, errUnknown.Error(), errWrongPw.Error())
	assert.Equal(t, errWrongPw.Error(), errInactive.Error())

	// No tokens or passwords appear in logs
	for _, entry := range f.logCore.All() {
		assert.NotContains(t, entry.Message, f.password)
		assert.NotContains(t, entry.Message, tokens.RefreshToken)
		assert.NotContains(t, entry.Message, tokens.AccessToken)
	}
}

func TestPasswordLogin_LockoutCombinedUsernameAndEmail_SkipsPasswordCheck(t *testing.T) {
	f := newAuthFixture(t, auth.RefreshDeps{})
	ctx := context.Background()
	client := auth.ClientInfo{IP: "10.0.0.2"}

	// 3 failures via username, 2 failures via email -> 5 total locks the user.
	for range 3 {
		_, _, err := f.loginUC.Login(ctx, f.companyID, "owner", "Wrong#1", client)
		require.ErrorIs(t, err, domain.ErrInvalidCredentials)
	}
	for range 2 {
		_, _, err := f.loginUC.Login(ctx, f.companyID, "owner@yuli.id", "Wrong#1", client)
		require.ErrorIs(t, err, domain.ErrInvalidCredentials)
	}

	callsBeforeLock := f.identities.getCalls

	// Even with the right password, locked user gets ErrAccountLocked without checking password.
	_, _, err := f.loginUC.Login(ctx, f.companyID, "owner", f.password, client)
	require.ErrorIs(t, err, domain.ErrAccountLocked)
	var lockedErr *auth.LockedError
	require.ErrorAs(t, err, &lockedErr)
	assert.True(t, lockedErr.LockedUntil.After(f.now))
	assert.Equal(t, callsBeforeLock, f.identities.getCalls, "password must not be checked while locked")

	// Last login_attempt recorded reason=locked
	lastAttempt := f.attempts.attempts[len(f.attempts.attempts)-1]
	require.NotNil(t, lastAttempt.FailureReason)
	assert.Equal(t, domain.FailureReasonLocked, *lastAttempt.FailureReason)
}

func TestPasswordLogin_IPLimit(t *testing.T) {
	f := newAuthFixture(t, auth.RefreshDeps{})
	ctx := context.Background()
	client := auth.ClientInfo{IP: "10.0.0.99"}

	for i := range 50 {
		_, _, err := f.loginUC.Login(ctx, f.companyID, "unknown-"+string(rune('a'+i%26)), "bad", client)
		require.ErrorIs(t, err, domain.ErrInvalidCredentials)
	}

	// 51st attempt from same IP with a valid user is locked by IP limit.
	_, _, err := f.loginUC.Login(ctx, f.companyID, "owner", f.password, client)
	require.ErrorIs(t, err, domain.ErrAccountLocked)
}

func TestPasswordLogin_TimingParityLooseBound(t *testing.T) {
	// Production dummy cost: this test checks that the dummy hash costs as much as a real one.
	f := newAuthFixtureWithDummyCost(t, auth.RefreshDeps{}, 0)
	ctx := context.Background()
	client := auth.ClientInfo{IP: "10.0.0.3"}

	// Use default bcrypt cost (10) so known user matches the dummy hash cost.
	cost10User := domain.NewUser(f.companyID, "Cost10", "cost10", nil, false, nil, f.now)
	cost10Hash, err := password.Hash(f.password)
	require.NoError(t, err)
	f.users.add(cost10User)
	require.NoError(t, f.identities.Create(ctx, domain.NewPasswordIdentity(f.companyID, cost10User.ID, cost10Hash, f.now)))

	// A user without a password identity takes the second dummy-compare path in verifyPassword.
	noIdentityUser := domain.NewUser(f.companyID, "NoIdentity", "noidentity", nil, false, nil, f.now)
	f.users.add(noIdentityUser)

	paths := []struct {
		name       string
		identifier string
		limiterKey string
	}{
		{"known", "cost10", "user:" + cost10User.ID},
		{"unknown identifier", "nonexistent_user", "identifier:nonexistent_user"},
		{"user without password identity", "noidentity", "user:" + noIdentityUser.ID},
	}
	login := func(identifier, limiterKey string) time.Duration {
		t0 := time.Now()
		_, _, _ = f.loginUC.Login(ctx, f.companyID, identifier, "Wrong#123", client)
		d := time.Since(t0)
		// Reset so lockout is not triggered by repeated failures.
		require.NoError(t, f.limiter.Reset(ctx, limiterKey))
		return d
	}

	// Warm up every path once.
	for _, p := range paths {
		login(p.identifier, p.limiterKey)
	}

	const samples = 5
	durs := make([][]time.Duration, len(paths))
	for i := range paths {
		durs[i] = make([]time.Duration, samples)
	}
	for s := range samples {
		// Interleave the paths so runner noise affects all of them alike.
		for i, p := range paths {
			durs[i][s] = login(p.identifier, p.limiterKey)
		}
	}

	// Compare medians as a ratio, not an absolute difference: bcrypt cost 10 under -race on a
	// shared CI runner takes hundreds of milliseconds, so scheduler noise alone can exceed any
	// fixed bound. Baseline ratios are about 1.0 and the CI flake that prompted the ratio was
	// about 0.87; a dummy hash one cost step cheaper (cost 9) gives about 0.5, so 0.25 keeps
	// that regression caught while tolerating noise.
	median := func(d []time.Duration) time.Duration {
		sorted := slices.Clone(d)
		slices.Sort(sorted)
		return sorted[len(sorted)/2]
	}
	known := median(durs[0])
	require.Positive(t, known)
	for i := 1; i < len(paths); i++ {
		other := median(durs[i])
		ratio := float64(other) / float64(known)
		assert.InDelta(t, 1.0, ratio, 0.25, "%s/known login duration ratio %.2f (known %v, %s %v)", paths[i].name, ratio, known, paths[i].name, other)
	}
}

func TestRefresh_RotationGraceReuseAndParallelRace(t *testing.T) {
	f := newAuthFixture(t, auth.RefreshDeps{})
	ctx := context.Background()

	tokens, _, err := f.loginUC.Login(ctx, f.companyID, "owner", f.password, auth.ClientInfo{IP: "10.0.0.4"})
	require.NoError(t, err)
	initialRefresh := tokens.RefreshToken

	// Two parallel refreshes with the same token: one succeeds, one gets ErrRefreshSuperseded, session stays active.
	var (
		wg          sync.WaitGroup
		results     = make([]auth.Tokens, 2)
		errs        = make([]error, 2)
	)
	for i := range 2 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx], errs[idx] = f.refreshUC.Refresh(ctx, initialRefresh)
		}(i)
	}
	wg.Wait()

	var okCount, supersededCount int
	var rotatedRefresh string
	for i := range 2 {
		if errs[i] == nil {
			okCount++
			rotatedRefresh = results[i].RefreshToken
		} else if errors.Is(errs[i], domain.ErrRefreshSuperseded) {
			supersededCount++
		} else {
			t.Fatalf("unexpected error: %v", errs[i])
		}
	}
	assert.Equal(t, 1, okCount)
	assert.Equal(t, 1, supersededCount)
	assert.NotEqual(t, initialRefresh, rotatedRefresh)

	// Session is still active; using rotatedRefresh works.
	f.now = f.now.Add(5 * time.Second)
	tokens2, err := f.refreshUC.Refresh(ctx, rotatedRefresh)
	require.NoError(t, err)

	// Advance past 30s grace; reusing rotatedRefresh (now old) revokes session and invalidates user.
	f.now = f.now.Add(31 * time.Second)
	_, err = f.refreshUC.Refresh(ctx, rotatedRefresh)
	require.ErrorIs(t, err, domain.ErrSessionInvalid)
	assert.Contains(t, f.invalidator.users, f.companyID+":"+f.user.ID)

	// Latest token is also rejected because session is revoked.
	_, err = f.refreshUC.Refresh(ctx, tokens2.RefreshToken)
	require.ErrorIs(t, err, domain.ErrSessionInvalid)

	// Audit recorded org.auth.token_reuse.
	lastAudit := f.audit.entries[len(f.audit.entries)-1]
	assert.Equal(t, "org.auth.token_reuse", lastAudit.entry.Action)
	assert.Equal(t, f.companyID, lastAudit.scope.CompanyID)
	assert.Equal(t, f.user.ID, lastAudit.scope.UserID)
}

func TestLogout_CurrentStaleAndMissing(t *testing.T) {
	f := newAuthFixture(t, auth.RefreshDeps{})
	ctx := context.Background()

	// Missing / malformed token is a no-op returning nil.
	require.NoError(t, f.logoutUC.Logout(ctx, ""))
	require.NoError(t, f.logoutUC.Logout(ctx, "not-a-valid-token"))

	// Login + logout with current token -> revoked as logout.
	tokens, _, err := f.loginUC.Login(ctx, f.companyID, "owner", f.password, auth.ClientInfo{IP: "10.0.0.5"})
	require.NoError(t, err)
	require.NoError(t, f.logoutUC.Logout(ctx, tokens.RefreshToken))

	sid, _, _ := strings.Cut(tokens.RefreshToken, ".")
	sess, err := f.sessions.GetByID(ctx, f.companyID, sid)
	require.NoError(t, err)
	require.NotNil(t, sess.RevokedReason)
	assert.Equal(t, domain.RevokeReasonLogout, *sess.RevokedReason)
	assert.Contains(t, f.invalidator.users, f.companyID+":"+f.user.ID)

	// Login, rotate, advance past grace, logout with stale token -> revoked as token_reuse.
	tokens2, _, err := f.loginUC.Login(ctx, f.companyID, "owner", f.password, auth.ClientInfo{IP: "10.0.0.5"})
	require.NoError(t, err)
	_, err = f.refreshUC.Refresh(ctx, tokens2.RefreshToken)
	require.NoError(t, err)
	f.now = f.now.Add(31 * time.Second)
	require.NoError(t, f.logoutUC.Logout(ctx, tokens2.RefreshToken))

	sid2, _, _ := strings.Cut(tokens2.RefreshToken, ".")
	sess2, err := f.sessions.GetByID(ctx, f.companyID, sid2)
	require.NoError(t, err)
	require.NotNil(t, sess2.RevokedReason)
	assert.Equal(t, domain.RevokeReasonTokenReuse, *sess2.RevokedReason)

	// Login, rotate, logout with previous token WITHIN 30s grace -> revoked as logout (not token_reuse).
	tokens3, _, err := f.loginUC.Login(ctx, f.companyID, "owner", f.password, auth.ClientInfo{IP: "10.0.0.5"})
	require.NoError(t, err)
	_, err = f.refreshUC.Refresh(ctx, tokens3.RefreshToken)
	require.NoError(t, err)
	f.now = f.now.Add(10 * time.Second)
	require.NoError(t, f.logoutUC.Logout(ctx, tokens3.RefreshToken))

	sid3, _, _ := strings.Cut(tokens3.RefreshToken, ".")
	sess3, err := f.sessions.GetByID(ctx, f.companyID, sid3)
	require.NoError(t, err)
	require.NotNil(t, sess3.RevokedReason)
	assert.Equal(t, domain.RevokeReasonLogout, *sess3.RevokedReason)
	_ = sha256.Sum256
	_ = hex.EncodeToString
}

func TestPasswordLogin_ConcurrentAttemptsRespectLockout(t *testing.T) {
	f := newAuthFixture(t, auth.RefreshDeps{})
	ctx := context.Background()

	const workers = 20
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range workers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			_, _, _ = f.loginUC.Login(ctx, f.companyID, "owner", "Wrong#123", auth.ClientInfo{
				IP: "10.0.1." + string(rune('1'+idx)),
			})
		}(i)
	}
	close(start)
	wg.Wait()

	assert.LessOrEqual(t, f.identities.getCalls, 5, "password must not be checked more than LockoutMaxAttempts times")
}

func TestPasswordLogin_ConcurrentIPAttemptsRespectIPLimit(t *testing.T) {
	f := newAuthFixture(t, auth.RefreshDeps{})
	ctx := context.Background()

	const workers = 65
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range workers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			_, _, _ = f.loginUC.Login(ctx, f.companyID, fmt.Sprintf("burst-user-%d", idx), "Wrong#123", auth.ClientInfo{
				IP: "10.0.2.1",
			})
		}(i)
	}
	close(start)
	wg.Wait()

	var nonLocked int
	for _, a := range f.attempts.attempts {
		if a.FailureReason != nil && *a.FailureReason != domain.FailureReasonLocked {
			nonLocked++
		}
	}
	assert.LessOrEqual(t, nonLocked, 50, "concurrent attempts from one IP must not exceed IPMaxFailures")
}
