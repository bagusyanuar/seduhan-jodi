// Package bootstrap wires the ordered list of modules and migrations for warehouse-api.
package bootstrap

import (
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/migrations"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

// OrgOptions returns the org module configuration for warehouse-api.
func OrgOptions() org.Options {
	return org.Options{
		BuiltinRoles: []string{
			domain.BuiltinRoleOwner,
			domain.BuiltinRoleAdmin,
			"warehouse_staff",
			"purchasing",
			"sales_admin",
			"finance",
		},
		LocationType: domain.LocationTypeWarehouse,
	}
}

// Register mounts HTTP routes and dependencies for each enabled module in order (org first).
func Register(app *platform.App) error {
	return org.Register(app, OrgOptions())
}

// RegisterConsumers subscribes background event consumers for each enabled module in order.
func RegisterConsumers(w *platform.Worker) error {
	return org.RegisterConsumers(w)
}

// Migrations returns the ordered list of migration modules, starting with platform.
func Migrations() []migrate.Module {
	return []migrate.Module{
		migrations.Module("platform"),
		migrations.Module("org"),
	}
}
