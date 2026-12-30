// Package auth implements authentication use cases (login, refresh, logout, session creation)
// for the org module following org-contract.md section 7.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
)

const (
	// DefaultGracePeriod is the window during which a recently rotated refresh token
	// returns REFRESH_SUPERSEDED instead of revoking the session (ORG-T-03).
	DefaultGracePeriod = 30 * time.Second

	refreshSecretBytes = 32
)

// ClientInfo is recorded on sessions and login_attempts.
type ClientInfo struct {
	IP        string
	UserAgent string
}

// Tokens is returned to the delivery layer; RefreshToken is only for the HttpOnly cookie.
type Tokens struct {
	AccessToken      string
	AccessExpiresIn  time.Duration
	RefreshToken     string
	RefreshExpiresAt time.Time
}

// SessionStarter creates a session and tokens for an already-authenticated user.
type SessionStarter interface {
	Start(ctx context.Context, companyID, userID string, client ClientInfo) (Tokens, error)
}

// PasswordLogin authenticates a user by identifier and password with lockout and attempt logging.
type PasswordLogin interface {
	Login(ctx context.Context, companyID, identifier, password string, client ClientInfo) (Tokens, *domain.User, error)
}

// LockedError wraps domain.ErrAccountLocked with the lockout expiration timestamp.
type LockedError struct {
	LockedUntil time.Time
}

func (e *LockedError) Error() string {
	return fmt.Sprintf("%s until %s", domain.ErrAccountLocked.Error(), e.LockedUntil.UTC().Format(time.RFC3339))
}

func (e *LockedError) Unwrap() error {
	return domain.ErrAccountLocked
}

func generateSecret() (raw string, hash string, err error) {
	buf := make([]byte, refreshSecretBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("auth: generate refresh secret: %w", err)
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	return raw, hashSecret(raw), nil
}

func hashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func parseRefreshToken(token string) (sessionID, secret string, ok bool) {
	sid, sec, found := strings.Cut(token, ".")
	if !found || sid == "" || sec == "" {
		return "", "", false
	}
	parsed, err := idgen.Parse(sid)
	if err != nil {
		return "", "", false
	}
	return parsed, sec, true
}

func constantTimeEqualHex(a, b string) bool {
	if len(a) == 0 || len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func optionalStr(s string) *string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
