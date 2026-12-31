package delivery

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/role"
)

func registerRoleRoutes(api fiber.Router, deps *Deps) error {
	if deps.Guard == nil {
		return errors.New("org delivery: Guard is required")
	}
	svc := role.NewService(role.Deps{
		Tx:          deps.Tx,
		Audit:       deps.Audit,
		Roles:       deps.Roles,
		UserRoles:   deps.UserRoles,
		Permissions: deps.Permissions,
		Invalidator: deps.Invalidator,
		Log:         deps.Log,
	})
	h := NewRoleHandler(svc)

	roles := api.Group("/roles", deps.Guard.Auth())
	// Static route must be registered before parameterized /:id.
	roles.Get("/lookup", h.Lookup)
	roles.Get("", deps.Guard.RequirePermission("org.role.view"), h.List)
	roles.Get("/:id", deps.Guard.RequirePermission("org.role.view"), h.Get)
	roles.Get("/:id/users", deps.Guard.RequirePermission("org.role.view"), h.ListUsers)
	roles.Post("", deps.Guard.RequirePermission("org.role.manage"), h.Create)
	roles.Put("/:id", deps.Guard.RequirePermission("org.role.manage"), h.Update)
	roles.Post("/:id/deactivate", deps.Guard.RequirePermission("org.role.manage"), h.Deactivate)
	roles.Post("/:id/activate", deps.Guard.RequirePermission("org.role.manage"), h.Activate)

	api.Get("/permissions", deps.Guard.Auth(), deps.Guard.RequirePermission("org.role.view"), h.ListPermissions)
	return nil
}
