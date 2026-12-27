package platform

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
)

const readyzPingTimeout = 2 * time.Second

func healthzHandler() fiber.Handler {
	return func(c fiber.Ctx) error {
		return response.Success(c, fiber.StatusOK, "ok", fiber.Map{"status": "alive"})
	}
}

func readyzHandler(db *gorm.DB, log *zap.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		pingCtx, cancel := context.WithTimeout(c.Context(), readyzPingTimeout)
		defer cancel()

		if err := database.Ping(pingCtx, db); err != nil {
			log.Warn("readiness check failed",
				zap.String("request_id", contextutil.RequestID(c.Context())),
				zap.Error(err),
			)
			return response.Fail(c, fiber.StatusServiceUnavailable, "NOT_READY", "database unavailable")
		}

		return response.Success(c, fiber.StatusOK, "ok", fiber.Map{"status": "ready"})
	}
}
