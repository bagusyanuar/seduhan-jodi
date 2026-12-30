package middleware

import (
	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
)

// RequirePermission rejects requests with 403 FORBIDDEN unless the authenticated
// Access holds every permission code in codes (or is an owner).
// Must be mounted after Auth.
func RequirePermission(codes ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		access, ok := AccessFrom(c)
		if !ok || !access.Active {
			return response.Fail(c, fiber.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk mengakses sumber daya ini")
		}

		for _, code := range codes {
			if !access.Has(code) {
				return response.Fail(c, fiber.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk mengakses sumber daya ini")
			}
		}

		return c.Next()
	}
}
