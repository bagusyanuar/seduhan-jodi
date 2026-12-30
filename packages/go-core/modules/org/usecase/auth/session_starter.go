package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
)

// SessionStarterDeps groups the dependencies for SessionStarter.
type SessionStarterDeps struct {
	Sessions       domain.SessionRepository
	Users          domain.UserRepository
	Tokens         *jwt.Manager
	AccessTokenTTL time.Duration
	SessionMaxTTL  time.Duration
	Now            func() time.Time
}

type sessionStarter struct {
	deps SessionStarterDeps
}

// NewSessionStarter constructs a SessionStarter.
func NewSessionStarter(deps SessionStarterDeps) SessionStarter {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	return &sessionStarter{deps: deps}
}

func (s *sessionStarter) Start(ctx context.Context, companyID, userID string, client ClientInfo) (Tokens, error) {
	now := s.deps.Now()
	secret, hash, err := generateSecret()
	if err != nil {
		return Tokens{}, err
	}

	expiresAt := now.Add(s.deps.SessionMaxTTL)
	sess := domain.NewSession(
		companyID,
		userID,
		hash,
		optionalStr(client.UserAgent),
		optionalStr(client.IP),
		now,
		expiresAt,
	)

	if err := s.deps.Sessions.Create(ctx, sess); err != nil {
		return Tokens{}, fmt.Errorf("auth: create session: %w", err)
	}

	accessToken, err := s.deps.Tokens.GenerateToken(jwt.TokenPayload{
		UserID:    userID,
		CompanyID: companyID,
		SessionID: sess.ID,
		Duration:  s.deps.AccessTokenTTL,
	})
	if err != nil {
		return Tokens{}, fmt.Errorf("auth: generate access token: %w", err)
	}

	if err := s.deps.Users.UpdateLastLogin(ctx, companyID, userID, now); err != nil {
		return Tokens{}, fmt.Errorf("auth: update last login: %w", err)
	}

	return Tokens{
		AccessToken:      accessToken,
		AccessExpiresIn:  s.deps.AccessTokenTTL,
		RefreshToken:     sess.ID + "." + secret,
		RefreshExpiresAt: expiresAt,
	}, nil
}
