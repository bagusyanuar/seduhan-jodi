package delivery

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/auth"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/limiter"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/password"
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
	me           *auth.MeUsecase
	password     *auth.ChangePasswordUsecase
	logoutAll    *auth.LogoutAllUsecase
	sessions     *auth.SessionsUsecase
	profile      *auth.ProfileUsecase
	companies    domain.CompanyReader
	tokens       *jwt.Manager
	log          *zap.Logger
	cookieSecure bool
	now          func() time.Time
}

// AuthHandlerDeps groups the dependencies for NewAuthHandler.
type AuthHandlerDeps struct {
	Login        auth.PasswordLogin
	Refresh      *auth.RefreshUsecase
	Logout       *auth.LogoutUsecase
	Me           *auth.MeUsecase
	Password     *auth.ChangePasswordUsecase
	LogoutAll    *auth.LogoutAllUsecase
	Sessions     *auth.SessionsUsecase
	Profile      *auth.ProfileUsecase
	Companies    domain.CompanyReader
	Tokens       *jwt.Manager
	CookieSecure bool
	Log          *zap.Logger
}

// NewAuthHandler constructs an AuthHandler.
func NewAuthHandler(deps AuthHandlerDeps) *AuthHandler {
	l := deps.Log
	if l == nil {
		l = zap.NewNop()
	}
	return &AuthHandler{
		login:        deps.Login,
		refresh:      deps.Refresh,
		logout:       deps.Logout,
		me:           deps.Me,
		password:     deps.Password,
		logoutAll:    deps.LogoutAll,
		sessions:     deps.Sessions,
		profile:      deps.Profile,
		companies:    deps.Companies,
		tokens:       deps.Tokens,
		log:          l,
		cookieSecure: deps.CookieSecure,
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

	meUC := auth.NewMeUsecase(auth.MeDeps{
		Users:       deps.Users,
		Companies:   deps.CompanyReader,
		Permissions: deps.Permissions,
	})

	passwordUC := auth.NewChangePasswordUsecase(auth.ChangePasswordDeps{
		Tx:                 deps.Tx,
		Audit:              deps.Audit,
		Users:              deps.Users,
		Identities:         deps.Identities,
		Sessions:           deps.Sessions,
		Limiter:            lim,
		Invalidator:        deps.Invalidator,
		Log:                deps.Log,
		LockoutMaxAttempts: deps.Config.Auth.LockoutMaxAttempts,
		LockoutDuration:    deps.Config.Auth.LockoutDuration,
	})

	logoutAllUC := auth.NewLogoutAllUsecase(auth.LogoutAllDeps{
		Tx:          deps.Tx,
		Audit:       deps.Audit,
		Sessions:    deps.Sessions,
		Invalidator: deps.Invalidator,
	})

	sessionsUC := auth.NewSessionsUsecase(auth.SessionsDeps{
		Tx:             deps.Tx,
		Audit:          deps.Audit,
		Sessions:       deps.Sessions,
		Invalidator:    deps.Invalidator,
		SessionIdleTTL: deps.Config.Auth.SessionIdleTTL,
	})

	profileUC := auth.NewProfileUsecase(auth.ProfileDeps{
		Tx:    deps.Tx,
		Audit: deps.Audit,
		Users: deps.Users,
	})

	h := NewAuthHandler(AuthHandlerDeps{
		Login:        loginUC,
		Refresh:      refreshUC,
		Logout:       logoutUC,
		Me:           meUC,
		Password:     passwordUC,
		LogoutAll:    logoutAllUC,
		Sessions:     sessionsUC,
		Profile:      profileUC,
		Companies:    deps.CompanyReader,
		Tokens:       deps.Tokens,
		CookieSecure: deps.Config.Auth.CookieSecure,
		Log:          deps.Log,
	})

	requireOrigin := middleware.RequireOrigin(deps.Config.HTTP.AllowedOrigins)

	authGroup := api.Group("/auth")
	authGroup.Post("/login", h.Login)
	authGroup.Post("/refresh", requireOrigin, h.Refresh)
	authGroup.Post("/logout", requireOrigin, h.Logout)

	if deps.Guard == nil {
		return errors.New("org delivery: Guard is required")
	}

	authPending := deps.Guard.Auth(middleware.AllowPasswordChangePending())
	authActive := deps.Guard.Auth()

	authGroup.Get("/me", authPending, h.Me)
	authGroup.Put("/password", authPending, h.ChangePassword)
	authGroup.Post("/logout-all", authPending, h.LogoutAll)
	authGroup.Patch("/profile", authActive, h.UpdateProfile)
	authGroup.Get("/sessions", authActive, h.ListSessions)
	authGroup.Delete("/sessions/:id", authActive, h.RevokeSession)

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

// Me returns the authenticated user's profile, company, and effective permissions.
func (h *AuthHandler) Me(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
	}
	access, _ := middleware.AccessFrom(c)

	res, err := h.me.Get(c.Context(), sub.CompanyID, sub.UserID, access)
	if err != nil {
		return err
	}

	return response.Success(c, fiber.StatusOK, "", MeResponse{
		User:        toCurrentUserResponse(res.User),
		Company:     MeCompanyResponse{ID: res.Company.ID, Name: res.Company.Name},
		IsOwner:     res.IsOwner,
		Permissions: res.Permissions,
	})
}

// ChangePassword updates the caller's own password and revokes all other sessions.
func (h *AuthHandler) ChangePassword(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
	}

	var req ChangePasswordRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "Format data tidak bisa dibaca")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	err := h.password.ChangePassword(c.Context(), sub.CompanyID, sub.UserID, sub.SessionID, req.CurrentPassword, req.NewPassword)
	if err != nil {
		var lockedErr *auth.LockedError
		if errors.As(err, &lockedErr) {
			return response.FailWithDetails(
				c,
				fiber.StatusLocked,
				"ACCOUNT_LOCKED",
				"Akun terkunci sementara karena terlalu banyak percobaan gagal",
				map[string]any{
					"locked_until": lockedErr.LockedUntil.UTC().Format(time.RFC3339),
				},
			)
		}
		if errors.Is(err, domain.ErrCurrentPasswordWrong) {
			return response.Fail(c, fiber.StatusUnprocessableEntity, "CURRENT_PASSWORD_WRONG", "Password saat ini salah")
		}
		if errors.Is(err, auth.ErrPasswordSameAsCurrent) {
			return response.FailWithDetails(
				c,
				fiber.StatusUnprocessableEntity,
				"VALIDATION_ERROR",
				"Data yang dikirim belum valid",
				map[string][]string{
					"new_password": {"tidak boleh sama dengan password saat ini"},
				},
			)
		}
		if errors.Is(err, password.ErrPasswordTooLong) {
			return response.FailWithDetails(
				c,
				fiber.StatusUnprocessableEntity,
				"VALIDATION_ERROR",
				"Data yang dikirim belum valid",
				map[string][]string{
					"new_password": {"maksimal 72 byte"},
				},
			)
		}
		return err
	}

	return response.Success(c, fiber.StatusOK, "", nil)
}

// LogoutAll revokes every session belonging to the caller and clears the refresh cookie.
func (h *AuthHandler) LogoutAll(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
	}

	if err := h.logoutAll.LogoutAll(c.Context(), sub.CompanyID, sub.UserID, sub.SessionID); err != nil {
		return err
	}

	h.clearRefreshCookie(c)
	return response.Success(c, fiber.StatusOK, "", nil)
}

// UpdateProfile updates the caller's own display name.
func (h *AuthHandler) UpdateProfile(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
	}

	var req UpdateProfileRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "Format data tidak bisa dibaca")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}
	if strings.TrimSpace(req.Name) == "" {
		return response.FailWithDetails(
			c,
			fiber.StatusUnprocessableEntity,
			"VALIDATION_ERROR",
			"Data yang dikirim belum valid",
			map[string][]string{
				"name": {"wajib diisi"},
			},
		)
	}

	user, err := h.profile.UpdateName(c.Context(), sub.CompanyID, sub.UserID, req.Name)
	if err != nil {
		if errors.Is(err, domain.ErrConflictStale) {
			return response.Fail(c, fiber.StatusConflict, "CONFLICT_STALE", "Data sudah diubah oleh pengguna lain")
		}
		return err
	}

	return response.Success(c, fiber.StatusOK, "", toCurrentUserResponse(user))
}

// ListSessions returns the caller's active web sessions.
func (h *AuthHandler) ListSessions(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
	}

	items, err := h.sessions.List(c.Context(), sub.CompanyID, sub.UserID, sub.SessionID)
	if err != nil {
		return err
	}

	out := make([]SessionResponse, 0, len(items))
	for _, s := range items {
		out = append(out, SessionResponse(s))
	}
	return response.Success(c, fiber.StatusOK, "", out)
}

// RevokeSession revokes one of the caller's active web sessions.
func (h *AuthHandler) RevokeSession(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
	}

	if err := h.sessions.Revoke(c.Context(), sub.CompanyID, sub.UserID, c.Params("id")); err != nil {
		if errors.Is(err, domain.ErrSessionNotFound) {
			return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", "Sesi tidak ditemukan")
		}
		return err
	}

	return response.Success(c, fiber.StatusOK, "", nil)
}

func toCurrentUserResponse(u domain.User) CurrentUserResponse {
	return CurrentUserResponse{
		ID:                 u.ID,
		Name:               u.Name,
		Username:           u.Username,
		Email:              u.Email,
		MustChangePassword: u.MustChangePassword,
	}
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
