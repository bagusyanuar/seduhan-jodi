package delivery

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/auth"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/limiter"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

const (
	refreshCookieName = "refresh_token"
	refreshCookiePath = "/api/v1/auth"
)

// AuthHandler serves authentication and JWKS HTTP endpoints.
type AuthHandler struct {
	login        auth.PasswordLogin
	refresh      *auth.RefreshUsecase
	logout       *auth.LogoutUsecase
	companies    domain.CompanyReader
	tokens       *jwt.Manager
	log          *zap.Logger
	cookieSecure bool
	now          func() time.Time
}

// NewAuthHandler constructs an AuthHandler.
func NewAuthHandler(
	login auth.PasswordLogin,
	refresh *auth.RefreshUsecase,
	logout *auth.LogoutUsecase,
	companies domain.CompanyReader,
	tokens *jwt.Manager,
	cookieSecure bool,
	log ...*zap.Logger,
) *AuthHandler {
	l := zap.NewNop()
	if len(log) > 0 && log[0] != nil {
		l = log[0]
	}
	return &AuthHandler{
		login:        login,
		refresh:      refresh,
		logout:       logout,
		companies:    companies,
		tokens:       tokens,
		log:          l,
		cookieSecure: cookieSecure,
		now:          func() time.Time { return time.Now().UTC() },
	}
}

func registerAuthRoutes(api fiber.Router, deps *Deps) error {
	lim := deps.Limiter
	if lim == nil {
		lim = limiter.NewMemoryRateLimiter(
			limiter.WithEntryTTL(deps.Config.Auth.LockoutDuration),
		)
	}

	starter := auth.NewSessionStarter(auth.SessionStarterDeps{
		Sessions:       deps.Sessions,
		Users:          deps.Users,
		Tokens:         deps.Tokens,
		AccessTokenTTL: deps.Config.Auth.AccessTokenTTL,
		SessionMaxTTL:  deps.Config.Auth.SessionMaxTTL,
	})

	loginUC, err := auth.NewPasswordLogin(auth.LoginDeps{
		Tx:                 deps.Tx,
		Audit:              deps.Audit,
		Users:              deps.Users,
		Identities:         deps.Identities,
		LoginAttempts:      deps.LoginAttempts,
		Limiter:            lim,
		Starter:            starter,
		Log:                deps.Log,
		LockoutMaxAttempts: deps.Config.Auth.LockoutMaxAttempts,
		LockoutDuration:    deps.Config.Auth.LockoutDuration,
		IPMaxFailures:      deps.Config.Auth.IPMaxFailures,
	})
	if err != nil {
		return err
	}

	refreshUC := auth.NewRefreshUsecase(auth.RefreshDeps{
		Tx:             deps.Tx,
		Audit:          deps.Audit,
		Sessions:       deps.Sessions,
		Users:          deps.Users,
		Tokens:         deps.Tokens,
		Invalidator:    deps.Invalidator,
		Log:            deps.Log,
		AccessTokenTTL: deps.Config.Auth.AccessTokenTTL,
		SessionIdleTTL: deps.Config.Auth.SessionIdleTTL,
	})

	logoutUC := auth.NewLogoutUsecase(auth.LogoutDeps{
		Tx:             deps.Tx,
		Audit:          deps.Audit,
		Sessions:       deps.Sessions,
		Invalidator:    deps.Invalidator,
		Log:            deps.Log,
		SessionIdleTTL: deps.Config.Auth.SessionIdleTTL,
	})

	h := NewAuthHandler(
		loginUC,
		refreshUC,
		logoutUC,
		deps.CompanyReader,
		deps.Tokens,
		deps.Config.Auth.CookieSecure,
		deps.Log,
	)

	requireOrigin := middleware.RequireOrigin(deps.Config.HTTP.AllowedOrigins)

	authGroup := api.Group("/auth")
	authGroup.Post("/login", h.Login)
	authGroup.Post("/refresh", requireOrigin, h.Refresh)
	authGroup.Post("/logout", requireOrigin, h.Logout)

	if deps.HTTP != nil {
		deps.HTTP.Get("/.well-known/jwks.json", h.JWKS)
	}
	return nil
}

// Login authenticates a user with identifier and password.
func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "Format permintaan tidak valid")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	company, err := h.companies.Default(c.Context())
	if err != nil {
		return err
	}

	tokens, user, err := h.login.Login(c.Context(), company.ID, req.Identifier, req.Password, auth.ClientInfo{
		IP:        c.IP(),
		UserAgent: c.Get("User-Agent"),
	})
	if err != nil {
		var lockedErr *auth.LockedError
		if errors.As(err, &lockedErr) {
			return response.FailWithDetails(
				c,
				fiber.StatusLocked,
				"ACCOUNT_LOCKED",
				"Akun terkunci sementara karena terlalu banyak percobaan login gagal",
				map[string]any{
					"locked_until": lockedErr.LockedUntil.UTC().Format(time.RFC3339),
				},
			)
		}
		if errors.Is(err, domain.ErrInvalidCredentials) {
			return response.Fail(c, fiber.StatusUnauthorized, "INVALID_CREDENTIALS", "Email/username atau password salah")
		}
		return err
	}

	h.setRefreshCookie(c, tokens.RefreshToken, tokens.RefreshExpiresAt)

	return response.Success(c, fiber.StatusOK, "", LoginResultResponse{
		AccessTokenResponse: AccessTokenResponse{
			AccessToken: tokens.AccessToken,
			TokenType:   "Bearer",
			ExpiresIn:   int64(tokens.AccessExpiresIn.Seconds()),
		},
		User: CurrentUserResponse{
			ID:                 user.ID,
			Name:               user.Name,
			Username:           user.Username,
			Email:              user.Email,
			MustChangePassword: user.MustChangePassword,
		},
	})
}

// Refresh rotates the refresh token cookie and issues a new access token.
func (h *AuthHandler) Refresh(c fiber.Ctx) error {
	cookieVal := c.Cookies(refreshCookieName)
	if cookieVal == "" {
		h.clearRefreshCookie(c)
		return response.Fail(c, fiber.StatusUnauthorized, "SESSION_INVALID", "Sesi tidak valid atau telah berakhir")
	}

	tokens, err := h.refresh.Refresh(c.Context(), cookieVal)
	if err != nil {
		if errors.Is(err, domain.ErrRefreshSuperseded) {
			return response.Fail(c, fiber.StatusConflict, "REFRESH_SUPERSEDED", "Token refresh baru saja digantikan, silakan ulangi")
		}
		if errors.Is(err, domain.ErrSessionInvalid) {
			h.clearRefreshCookie(c)
			return response.Fail(c, fiber.StatusUnauthorized, "SESSION_INVALID", "Sesi tidak valid atau telah berakhir")
		}
		return err
	}

	h.setRefreshCookie(c, tokens.RefreshToken, tokens.RefreshExpiresAt)

	return response.Success(c, fiber.StatusOK, "", AccessTokenResponse{
		AccessToken: tokens.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(tokens.AccessExpiresIn.Seconds()),
	})
}

// Logout revokes the current session and clears the refresh cookie.
func (h *AuthHandler) Logout(c fiber.Ctx) error {
	h.clearRefreshCookie(c)
	if cookieVal := c.Cookies(refreshCookieName); cookieVal != "" {
		if err := h.logout.Logout(c.Context(), cookieVal); err != nil {
			h.log.Error("failed to revoke session on logout", zap.Error(err))
		}
	}
	return response.Success(c, fiber.StatusOK, "", nil)
}

// JWKS serves the active and previous public signing keys.
func (h *AuthHandler) JWKS(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "public, max-age=300")
	return c.Status(fiber.StatusOK).JSON(h.tokens.JWKS())
}

func (h *AuthHandler) setRefreshCookie(c fiber.Ctx, token string, expiresAt time.Time) {
	maxAge := int(expiresAt.Sub(h.now()).Seconds())
	if maxAge < 0 {
		maxAge = 0
	}
	c.Cookie(&fiber.Cookie{
		Name:     refreshCookieName,
		Value:    token,
		Path:     refreshCookiePath,
		MaxAge:   maxAge,
		HTTPOnly: true,
		Secure:   h.cookieSecure,
		SameSite: fiber.CookieSameSiteStrictMode,
	})
}

func (h *AuthHandler) clearRefreshCookie(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     refreshCookiePath,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HTTPOnly: true,
		Secure:   h.cookieSecure,
		SameSite: fiber.CookieSameSiteStrictMode,
	})
}
