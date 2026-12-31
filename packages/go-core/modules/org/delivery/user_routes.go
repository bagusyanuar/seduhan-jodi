package delivery

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/user"
)

func registerUserRoutes(api fiber.Router, deps *Deps) error {
	if deps.Guard == nil {
		return errors.New("org delivery: Guard is required")
	}

	h := NewUserHandler(UserHandlerDeps{
		List: user.NewListUsecase(user.ListDeps{
			Users:     deps.Users,
			UserRoles: deps.UserRoles,
		}),
		Get: user.NewGetUsecase(user.GetDeps{
			Users:          deps.Users,
			UserRoles:      deps.UserRoles,
			Sessions:       deps.Sessions,
			SessionIdleTTL: deps.Config.Auth.SessionIdleTTL,
		}),
		Create: user.NewCreateUsecase(user.CreateDeps{
			Tx:         deps.Tx,
			Audit:      deps.Audit,
			Users:      deps.Users,
			Identities: deps.Identities,
			Roles:      deps.Roles,
			UserRoles:  deps.UserRoles,
		}),
		Update: user.NewUpdateUsecase(user.UpdateDeps{
			Tx:             deps.Tx,
			Audit:          deps.Audit,
			Users:          deps.Users,
			Roles:          deps.Roles,
			UserRoles:      deps.UserRoles,
			Sessions:       deps.Sessions,
			Invalidator:    deps.Invalidator,
			SessionIdleTTL: deps.Config.Auth.SessionIdleTTL,
		}),
		Deactivate: user.NewDeactivateUsecase(user.DeactivateDeps{
			Tx:          deps.Tx,
			Audit:       deps.Audit,
			Outbox:      deps.Outbox,
			Users:       deps.Users,
			Roles:       deps.Roles,
			UserRoles:   deps.UserRoles,
			Sessions:    deps.Sessions,
			Invalidator: deps.Invalidator,
		}),
		Activate: user.NewActivateUsecase(user.ActivateDeps{
			Tx:             deps.Tx,
			Audit:          deps.Audit,
			Users:          deps.Users,
			Roles:          deps.Roles,
			UserRoles:      deps.UserRoles,
			Sessions:       deps.Sessions,
			Invalidator:    deps.Invalidator,
			SessionIdleTTL: deps.Config.Auth.SessionIdleTTL,
		}),
		ResetPassword: user.NewResetPasswordUsecase(user.ResetPasswordDeps{
			Tx:          deps.Tx,
			Audit:       deps.Audit,
			Users:       deps.Users,
			Identities:  deps.Identities,
			Roles:       deps.Roles,
			UserRoles:   deps.UserRoles,
			Sessions:    deps.Sessions,
			Invalidator: deps.Invalidator,
		}),
	})

	usersGroup := api.Group("/users", deps.Guard.Auth())
	// Static route must be registered before parameterized /:id.
	usersGroup.Get("/lookup", h.Lookup)
	usersGroup.Get("", deps.Guard.RequirePermission("org.user.view"), h.List)
	usersGroup.Get("/:id", deps.Guard.RequirePermission("org.user.view"), h.Get)
	usersGroup.Post("", deps.Guard.RequirePermission("org.user.manage"), h.Create)
	usersGroup.Put("/:id", deps.Guard.RequirePermission("org.user.manage"), h.Update)
	usersGroup.Post("/:id/deactivate", deps.Guard.RequirePermission("org.user.manage"), h.Deactivate)
	usersGroup.Post("/:id/activate", deps.Guard.RequirePermission("org.user.manage"), h.Activate)
	usersGroup.Post("/:id/reset-password", deps.Guard.RequirePermission("org.user.reset_password"), h.ResetPassword)
	return nil
}
