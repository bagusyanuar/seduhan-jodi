package delivery

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/loginhistory"
)

func registerLoginHistoryRoutes(api fiber.Router, deps *Deps) error {
	if deps.Guard == nil {
		return errors.New("org delivery: Guard is required")
	}

	h := NewLoginHistoryHandler(loginhistory.NewListUsecase(loginhistory.ListDeps{
		LoginAttempts: deps.LoginAttempts,
		Users:         deps.UserReader,
	}))

	api.Get("/login-attempts", deps.Guard.Auth(), deps.Guard.RequirePermission("org.login_history.view"), h.List)
	return nil
}
