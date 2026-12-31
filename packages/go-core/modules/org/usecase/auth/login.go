package auth

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/limiter"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/password"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

// LoginDeps groups the dependencies for PasswordLogin.
type LoginDeps struct {
	Tx                 trx.Manager
	Audit              audit.Recorder
	Users              domain.UserRepository
	Identities         domain.UserIdentityRepository
	LoginAttempts      domain.LoginAttemptRepository
	Limiter            limiter.RateLimiter
	Starter            SessionStarter
	Log                *zap.Logger
	LockoutMaxAttempts int
	LockoutDuration    time.Duration
	IPMaxFailures      int
	Now                func() time.Time
	// DummyHashCost is the bcrypt cost of the dummy hash used for unknown identifiers.
	// Zero means password.DefaultCost, the cost real hashes use; set it only in tests,
	// where it must match the cost of the fixture's password hashes.
	DummyHashCost int
}

const lockStripes = 256

type passwordLogin struct {
	deps      LoginDeps
	dummyHash string
	stripes   [lockStripes]sync.Mutex
}

func (u *passwordLogin) stripeIndex(key string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return int(h.Sum32() % lockStripes)
}

func (u *passwordLogin) lockKeys(idKey, ipKey string) func() {
	i1 := u.stripeIndex(idKey)
	if ipKey == "" {
		u.stripes[i1].Lock()
		return func() { u.stripes[i1].Unlock() }
	}
	i2 := u.stripeIndex(ipKey)
	if i1 == i2 {
		u.stripes[i1].Lock()
		return func() { u.stripes[i1].Unlock() }
	}
	if i1 > i2 {
		i1, i2 = i2, i1
	}
	u.stripes[i1].Lock()
	u.stripes[i2].Lock()
	return func() {
		u.stripes[i2].Unlock()
		u.stripes[i1].Unlock()
	}
}

// NewPasswordLogin constructs a PasswordLogin use case with a precomputed dummy bcrypt hash
// to equalize timing when the identifier does not match any user (NFR-CORE-ORG-003).
func NewPasswordLogin(deps LoginDeps) (PasswordLogin, error) {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	if deps.Log == nil {
		deps.Log = zap.NewNop()
	}
	if deps.DummyHashCost == 0 {
		deps.DummyHashCost = password.DefaultCost
	}
	dummy, err := password.HashWithCost("dummy-password-timing-parity", deps.DummyHashCost)
	if err != nil {
		return nil, fmt.Errorf("auth: build dummy hash: %w", err)
	}
	return &passwordLogin{
		deps:      deps,
		dummyHash: dummy,
	}, nil
}

func (u *passwordLogin) Login(ctx context.Context, companyID, identifier, plainPassword string, client ClientInfo) (Tokens, *domain.User, error) {
	now := u.deps.Now()
	normID := domain.NormalizeIdentifier(identifier)

	// Step 1: look up user by email or username.
	user, userFound, err := u.findUser(ctx, companyID, normID)
	if err != nil {
		return Tokens{}, nil, err
	}

	// Step 2: derive limiter keys.
	var idKey string
	var userIDPtr *string
	if userFound {
		idKey = "user:" + user.ID
		uid := user.ID
		userIDPtr = &uid
	} else {
		idKey = "identifier:" + normID
	}

	ip := strings.TrimSpace(client.IP)
	ipKey := ""
	if ip != "" {
		ipKey = "ip:" + ip
	}

	// Steps 3-5 are serialized per identity key so concurrent attempts cannot bypass LockoutMaxAttempts.
	if err := u.authenticateAttempt(ctx, companyID, normID, idKey, ipKey, userIDPtr, user, userFound, plainPassword, client, now); err != nil {
		return Tokens{}, nil, err
	}

	// Step 6: execute ORG-T-01 in one transaction, then reset identity limiter (IP limiter is not reset).
	var tokens Tokens
	err = u.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		var txErr error
		tokens, txErr = u.deps.Starter.Start(txCtx, companyID, user.ID, client)
		if txErr != nil {
			return txErr
		}

		if txErr = u.deps.LoginAttempts.Create(txCtx, domain.NewLoginAttempt(
			companyID, normID, &user.ID, true, nil,
			optionalStr(client.IP), optionalStr(client.UserAgent), now,
		)); txErr != nil {
			return fmt.Errorf("auth: record login attempt: %w", txErr)
		}

		sessionID, _, _ := parseRefreshToken(tokens.RefreshToken)
		scopedCtx := contextutil.WithScope(txCtx, contextutil.Scope{
			CompanyID: companyID,
			UserID:    user.ID,
		})
		if txErr = u.deps.Audit.Record(scopedCtx, audit.Entry{
			Action:     "org.auth.login",
			EntityType: "org.session",
			EntityID:   sessionID,
			After: map[string]any{
				"user_id": user.ID,
				"ip":      optionalStr(client.IP),
			},
		}); txErr != nil {
			return fmt.Errorf("auth: record login audit: %w", txErr)
		}

		return nil
	})
	if err != nil {
		return Tokens{}, nil, err
	}

	if err := u.deps.Limiter.Reset(ctx, idKey); err != nil {
		u.deps.Log.Error("failed to reset identity limiter", zap.Error(err))
	}

	user.LastLoginAt = &now
	return tokens, &user, nil
}

func (u *passwordLogin) authenticateAttempt(
	ctx context.Context,
	companyID, normID, idKey, ipKey string,
	userIDPtr *string,
	user domain.User,
	userFound bool,
	plainPassword string,
	client ClientInfo,
	now time.Time,
) error {
	unlock := u.lockKeys(idKey, ipKey)
	defer unlock()

	// Step 3: check IP and identity lockouts before checking password (BR-CORE-ORG-004).
	lockedUntil, err := u.checkLockouts(ctx, ipKey, idKey)
	if err != nil {
		return err
	}
	if lockedUntil != nil {
		reason := domain.FailureReasonLocked
		if err := u.deps.LoginAttempts.Create(ctx, domain.NewLoginAttempt(
			companyID, normID, userIDPtr, false, &reason,
			optionalStr(client.IP), optionalStr(client.UserAgent), now,
		)); err != nil {
			u.deps.Log.Error("failed to record locked login attempt", zap.Error(err))
		}
		return &LockedError{LockedUntil: *lockedUntil}
	}

	// Step 4: verify password (run dummy bcrypt compare if user or identity is missing).
	passwordOK, err := u.verifyPassword(ctx, companyID, user.ID, userFound, plainPassword)
	if err != nil {
		return err
	}

	// Step 5: handle failure (unknown user, wrong password, or inactive user).
	if failureReason := classifyFailure(userFound, passwordOK, user.Status); failureReason != "" {
		if _, _, _, limErr := u.deps.Limiter.RecordFailedAttempt(ctx, idKey, u.deps.LockoutMaxAttempts, u.deps.LockoutDuration); limErr != nil {
			u.deps.Log.Error("failed to record identity failed attempt", zap.Error(limErr))
		}
		if ipKey != "" {
			if _, _, _, limErr := u.deps.Limiter.RecordFailedAttempt(ctx, ipKey, u.deps.IPMaxFailures, u.deps.LockoutDuration); limErr != nil {
				u.deps.Log.Error("failed to record ip failed attempt", zap.Error(limErr))
			}
		}
		if err := u.deps.LoginAttempts.Create(ctx, domain.NewLoginAttempt(
			companyID, normID, userIDPtr, false, &failureReason,
			optionalStr(client.IP), optionalStr(client.UserAgent), now,
		)); err != nil {
			u.deps.Log.Error("failed to record failed login attempt", zap.Error(err))
		}
		return domain.ErrInvalidCredentials
	}
	return nil
}

func (u *passwordLogin) findUser(ctx context.Context, companyID, normID string) (domain.User, bool, error) {
	var (
		user domain.User
		err  error
	)
	if strings.Contains(normID, "@") {
		user, err = u.deps.Users.GetByEmail(ctx, companyID, normID)
	} else {
		user, err = u.deps.Users.GetByUsername(ctx, companyID, normID)
	}
	if errors.Is(err, domain.ErrUserNotFound) {
		return domain.User{}, false, nil
	}
	if err != nil {
		return domain.User{}, false, fmt.Errorf("auth: find user: %w", err)
	}
	return user, true, nil
}

func (u *passwordLogin) checkLockouts(ctx context.Context, ipKey, idKey string) (*time.Time, error) {
	var lockedUntil *time.Time
	if ipKey != "" {
		locked, until, err := u.deps.Limiter.CheckLockout(ctx, ipKey)
		if err != nil {
			return nil, fmt.Errorf("auth: check ip lockout: %w", err)
		}
		if locked && until != nil {
			lockedUntil = until
		}
	}

	locked, until, err := u.deps.Limiter.CheckLockout(ctx, idKey)
	if err != nil {
		return nil, fmt.Errorf("auth: check identity lockout: %w", err)
	}
	if locked && until != nil {
		if lockedUntil == nil || until.After(*lockedUntil) {
			lockedUntil = until
		}
	}
	return lockedUntil, nil
}

func (u *passwordLogin) verifyPassword(ctx context.Context, companyID, userID string, userFound bool, plainPassword string) (bool, error) {
	if !userFound {
		_ = password.Compare(u.dummyHash, plainPassword)
		return false, nil
	}

	identity, err := u.deps.Identities.GetByUserAndProvider(ctx, companyID, userID, domain.IdentityProviderPassword)
	if errors.Is(err, domain.ErrIdentityNotFound) || (err == nil && identity.PasswordHash == nil) {
		_ = password.Compare(u.dummyHash, plainPassword)
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("auth: get password identity: %w", err)
	}

	return password.Compare(*identity.PasswordHash, plainPassword) == nil, nil
}

func classifyFailure(userFound, passwordOK bool, status string) string {
	if !userFound {
		return domain.FailureReasonUnknownIdentifier
	}
	if !passwordOK {
		return domain.FailureReasonWrongPassword
	}
	if status != domain.UserStatusActive {
		return domain.FailureReasonInactive
	}
	return ""
}
