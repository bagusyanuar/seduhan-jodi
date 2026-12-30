package middleware

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
)

// Auth verifies the Bearer RS256 access token, resolves current access rights,
// rejects inactive users/sessions and pending password changes (unless allowed),
// and populates contextutil.Scope and Fiber locals.
func Auth(tokens *jwt.Manager, resolver AccessResolver, opts ...AuthOption) fiber.Handler {
	var cfg authOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	return func(c fiber.Ctx) error {
		if tokens == nil || resolver == nil {
			return errors.New("middleware: auth requires non-nil token manager and access resolver")
		}

		token, ok := extractBearerToken(c.Get("Authorization"))
		if !ok {
			return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Token tidak valid atau kedaluwarsa")
		}

		claims, err := tokens.ParseToken(token)
		if err != nil {
			return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Token tidak valid atau kedaluwarsa")
		}

		subject := Subject{
			UserID:    claims.UserID(),
			CompanyID: claims.CompanyID,
			SessionID: claims.SessionID,
			OutletID:  claims.OutletID,
			DeviceID:  claims.DeviceID,
		}

		access, err := resolver.Resolve(c.Context(), subject)
		if err != nil {
			return err
		}
		if !access.Active {
			return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi tidak aktif atau pengguna tidak ditemukan")
		}
		if access.MustChangePassword && !cfg.allowPasswordChangePending {
			return response.Fail(c, fiber.StatusForbidden, "PASSWORD_CHANGE_REQUIRED", "Anda harus mengganti password terlebih dahulu")
		}

		contextutil.SetScope(c, contextutil.Scope{
			UserID:    subject.UserID,
			CompanyID: subject.CompanyID,
			OutletID:  subject.OutletID,
			DeviceID:  subject.DeviceID,
		})
		c.Locals(subjectLocalsKey, subject)
		c.Locals(accessLocalsKey, access)

		return c.Next()
	}
}

func extractBearerToken(header string) (string, bool) {
	parts := strings.SplitN(strings.TrimSpace(header), " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}
	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", false
	}
	return token, true
}
