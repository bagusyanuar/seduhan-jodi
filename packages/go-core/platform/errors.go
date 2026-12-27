package platform

import (
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
)

func errorHandler(log *zap.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		var fe *fiber.Error
		if errors.As(err, &fe) {
			return response.Fail(c, fe.Code, fmt.Sprintf("HTTP_%d", fe.Code), fe.Message)
		}

		log.Error("unhandled request error",
			zap.String("request_id", contextutil.RequestID(c.Context())),
			zap.Error(err),
		)
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
	}
}
