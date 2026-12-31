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
			code := fmt.Sprintf("HTTP_%d", fe.Code)
			if fe.Code >= fiber.StatusInternalServerError {
				log.Error("unhandled fiber error",
					zap.String("request_id", contextutil.RequestID(c.Context())),
					zap.Int("status", fe.Code),
					zap.Error(err),
				)
				return response.Fail(c, fe.Code, code, "Terjadi kesalahan di server")
			}
			return response.Fail(c, fe.Code, code, fiberErrorMessage(fe.Code))
		}

		log.Error("unhandled request error",
			zap.String("request_id", contextutil.RequestID(c.Context())),
			zap.Error(err),
		)
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Terjadi kesalahan di server")
	}
}

func fiberErrorMessage(status int) string {
	switch status {
	case fiber.StatusNotFound, fiber.StatusMethodNotAllowed:
		return "Alamat tidak ditemukan"
	case fiber.StatusRequestTimeout:
		return "Waktu permintaan habis"
	case fiber.StatusRequestEntityTooLarge:
		return "Ukuran data terlalu besar"
	default:
		return "Permintaan tidak bisa diproses"
	}
}
