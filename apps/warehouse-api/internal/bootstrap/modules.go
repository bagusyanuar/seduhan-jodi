// Package bootstrap wires the ordered list of modules and migrations for warehouse-api.
package bootstrap

import (
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/migrations"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

// Register mounts HTTP routes and dependencies for each enabled module in order (org first).
func Register(_ *platform.App) error {
	// Modules are added in order, org first.
	return nil
}

// RegisterConsumers subscribes background event consumers for each enabled module in order.
func RegisterConsumers(_ *platform.Worker) error {
	// Modules are added in order, org first.
	return nil
}

// Migrations returns the ordered list of migration modules, starting with platform.
func Migrations() []migrate.Module {
	return []migrate.Module{
		migrations.Module("platform"),
	}
}
