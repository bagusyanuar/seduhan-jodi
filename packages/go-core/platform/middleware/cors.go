package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
)

// CORS configures Cross-Origin Resource Sharing for the allowed web origins with credentials
// enabled for the HttpOnly refresh cookie.
func CORS(origins []string) fiber.Handler {
	cfg := cors.Config{
		AllowCredentials: true,
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		ExposeHeaders:    []string{"X-Request-ID"},
	}
	if len(origins) > 0 {
		cfg.AllowOrigins = origins
	} else {
		cfg.AllowOriginsFunc = func(string) bool { return false }
	}
	return cors.New(cfg)
}
