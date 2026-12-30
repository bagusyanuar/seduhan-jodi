package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

// RefreshDeps groups the dependencies for RefreshUsecase.
type RefreshDeps struct {
	Tx             trx.Manager
	Audit          audit.Recorder
	Sessions       domain.SessionRepository
	Users          domain.UserRepository
	Tokens         *jwt.Manager
	Invalidator    domain.AccessInvalidator
	Log            *zap.Logger
	AccessTokenTTL time.Duration
	SessionIdleTTL time.Duration
	GracePeriod    time.Duration
	Now            func() time.Time
}

// RefreshUsecase rotates refresh tokens and detects token reuse (ORG-T-02 to ORG-T-04).
type RefreshUsecase struct {
	deps RefreshDeps
}

// NewRefreshUsecase constructs a RefreshUsecase.
func NewRefreshUsecase(deps RefreshDeps) *RefreshUsecase {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	if deps.GracePeriod <= 0 {
		deps.GracePeriod = DefaultGracePeriod
	}
	if deps.Invalidator == nil {
		deps.Invalidator = domain.NoopAccessInvalidator{}
	}
	if deps.Log == nil {
		deps.Log = zap.NewNop()
	}
	return &RefreshUsecase{deps: deps}
}

// Refresh validates refreshToken, rotates it, and returns a fresh access token and refresh cookie value.
func (u *RefreshUsecase) Refresh(ctx context.Context, refreshToken string) (Tokens, error) {
	sessionID, secret, ok := parseRefreshToken(refreshToken)
	if !ok {
		return Tokens{}, domain.ErrSessionInvalid
	}

	now := u.deps.Now()
	secretHash := hashSecret(secret)

	var (
		tokens        Tokens
		reuseDetected bool
		companyID     string
		userID        string
	)

	err := u.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		sess, err := u.deps.Sessions.GetByIDForUpdate(txCtx, sessionID)
		if errors.Is(err, domain.ErrSessionNotFound) {
			return domain.ErrSessionInvalid
		}
		if err != nil {
			return fmt.Errorf("auth: lock session: %w", err)
		}

		if !sess.IsActive(now, u.deps.SessionIdleTTL) {
			return domain.ErrSessionInvalid
		}

		if !constantTimeEqualHex(secretHash, sess.RefreshTokenHash) {
			if isWithinGrace(sess, secretHash, now, u.deps.GracePeriod) {
				return domain.ErrRefreshSuperseded
			}

			reason := domain.RevokeReasonTokenReuse
			sess.RevokedAt = &now
			sess.RevokedReason = &reason
			if err := u.deps.Sessions.Update(txCtx, sess); err != nil {
				return fmt.Errorf("auth: revoke reused session: %w", err)
			}

			scopedCtx := contextutil.WithScope(txCtx, contextutil.Scope{
				CompanyID: sess.CompanyID,
				UserID:    sess.UserID,
			})
			if err := u.deps.Audit.Record(scopedCtx, audit.Entry{
				Action:     "org.auth.token_reuse",
				EntityType: "org.session",
				EntityID:   sess.ID,
				Reason:     reason,
			}); err != nil {
				return fmt.Errorf("auth: record token reuse audit: %w", err)
			}

			reuseDetected = true
			companyID = sess.CompanyID
			userID = sess.UserID
			return nil
		}

		user, err := u.deps.Users.GetByID(txCtx, sess.CompanyID, sess.UserID)
		if errors.Is(err, domain.ErrUserNotFound) || (err == nil && user.Status != domain.UserStatusActive) {
			return domain.ErrSessionInvalid
		}
		if err != nil {
			return fmt.Errorf("auth: load session user: %w", err)
		}

		newSecret, newHash, err := generateSecret()
		if err != nil {
			return err
		}

		prevHash := sess.RefreshTokenHash
		sess.PreviousTokenHash = &prevHash
		sess.RefreshTokenHash = newHash
		sess.RotatedAt = &now
		sess.LastUsedAt = now
		if err := u.deps.Sessions.Update(txCtx, sess); err != nil {
			return fmt.Errorf("auth: update rotated session: %w", err)
		}

		accessToken, err := u.deps.Tokens.GenerateToken(jwt.TokenPayload{
			UserID:    sess.UserID,
			CompanyID: sess.CompanyID,
			SessionID: sess.ID,
			Duration:  u.deps.AccessTokenTTL,
		})
		if err != nil {
			return fmt.Errorf("auth: generate refreshed access token: %w", err)
		}

		tokens = Tokens{
			AccessToken:      accessToken,
			AccessExpiresIn:  u.deps.AccessTokenTTL,
			RefreshToken:     sess.ID + "." + newSecret,
			RefreshExpiresAt: sess.ExpiresAt,
		}
		return nil
	})
	if err != nil {
		return Tokens{}, err
	}

	if reuseDetected {
		u.deps.Invalidator.InvalidateUser(companyID, userID)
		return Tokens{}, domain.ErrSessionInvalid
	}

	return tokens, nil
}

func isWithinGrace(sess domain.Session, secretHash string, now time.Time, grace time.Duration) bool {
	if sess.PreviousTokenHash == nil || sess.RotatedAt == nil {
		return false
	}
	if !constantTimeEqualHex(secretHash, *sess.PreviousTokenHash) {
		return false
	}
	return now.Sub(*sess.RotatedAt) < grace
}
