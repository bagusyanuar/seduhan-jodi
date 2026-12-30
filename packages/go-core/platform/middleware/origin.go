package middleware

import (
	"slices"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
)

// RequireOrigin rejects requests whose Origin header is missing or not in origins with
// 403 ORIGIN_NOT_ALLOWED (used on cookie-authenticated refresh and logout routes).
func RequireOrigin(origins []string) fiber.Handler {
	return func(c fiber.Ctx) error {
		origin := c.Get("Origin")
		if origin == "" || !slices.Contains(origins, origin) {
			return response.Fail(c, fiber.StatusForbidden, "ORIGIN_NOT_ALLOWED", "Origin tidak diizinkan")
		}
		return c.Next()
	}
}
