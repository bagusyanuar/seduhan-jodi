// Package org implements organization, identity, session, and RBAC management.
package org

import (
	"context"
	"fmt"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/delivery"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/infrastructure"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/access"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/authkeys"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

// Options configures org module behavior for a specific system app (warehouse or cafe).
type Options struct {
	BuiltinRoles []string
	LocationType string
	// TaxReady reports whether PPN tax configuration is ready for companyID.
	// nil locks the PKP switch (BR-WRH-OFC-CMP-003).
	TaxReady func(ctx context.Context, companyID string) (bool, error)
}

// Register wires repositories, readers, JWT manager, CORS, and org routes on app
// following org-contract.md section 8.5.
func Register(app *platform.App, opts Options) error {
	// Step 1: build repositories, readers, and load *jwt.Manager.
	tokens, err := authkeys.Load(app.Config.Auth, app.Config.App.Name)
	if err != nil {
		return fmt.Errorf("org: %w", err)
	}

	companyReader := infrastructure.NewCompanyReader(app.DB, app.Config.App.Timezone)
	locationReader := infrastructure.NewLocationReader(app.DB)
	userReader := infrastructure.NewUserReader(app.DB)
	usersRepo := infrastructure.NewUserRepository(app.DB)
	sessionsRepo := infrastructure.NewSessionRepository(app.DB)
	rolesRepo := infrastructure.NewRoleRepository(app.DB)
	userRolesRepo := infrastructure.NewUserRoleRepository(app.DB)

	// Step 2 & 3 (#70): build access cache & resolver, wire AccessInvalidator, build *middleware.Guard.
	accessCache := access.NewCache(app.Config.Auth.AccessCacheTTL)
	resolver := access.NewResolver(access.Deps{
		Sessions:       sessionsRepo,
		Users:          usersRepo,
		Roles:          rolesRepo,
		UserRoles:      userRolesRepo,
		Cache:          accessCache,
		SessionIdleTTL: app.Config.Auth.SessionIdleTTL,
	})
	var invalidator domain.AccessInvalidator = accessCache
	guard := middleware.NewGuard(tokens, resolver)

	// Step 4: provide shared services to downstream modules.
	if err := platform.Provide[*jwt.Manager](app.Services, tokens); err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := platform.Provide[domain.CompanyReader](app.Services, companyReader); err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := platform.Provide[domain.LocationReader](app.Services, locationReader); err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := platform.Provide[domain.UserReader](app.Services, userReader); err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := platform.Provide[*middleware.Guard](app.Services, guard); err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := platform.Provide[domain.AccessInvalidator](app.Services, invalidator); err != nil {
		return fmt.Errorf("org: %w", err)
	}

	// Step 5: mount CORS middleware once on the root HTTP app.
	app.HTTP.Use(middleware.CORS(app.Config.HTTP.AllowedOrigins))

	// Step 6: mount org routes.
	deps := &delivery.Deps{
		HTTP:           app.HTTP,
		Config:         app.Config,
		Log:            app.Log,
		Tx:             app.Tx,
		Audit:          app.Audit,
		Outbox:         app.Outbox,
		Tokens:         tokens,
		Invalidator:    invalidator,
		Guard:          guard,
		Companies:      infrastructure.NewCompanyRepository(app.DB),
		Locations:      infrastructure.NewLocationRepository(app.DB),
		Users:          usersRepo,
		Identities:     infrastructure.NewUserIdentityRepository(app.DB),
		Sessions:       sessionsRepo,
		LoginAttempts:  infrastructure.NewLoginAttemptRepository(app.DB),
		Roles:          rolesRepo,
		UserRoles:      userRolesRepo,
		Permissions:    infrastructure.NewPermissionRepository(app.DB),
		CompanyReader:  companyReader,
		LocationReader: locationReader,
		UserReader:     userReader,
		BuiltinRoles:   opts.BuiltinRoles,
		LocationType:   opts.LocationType,
		TaxReady:       opts.TaxReady,
	}
	return delivery.Routes(app.API, deps)
}

// RegisterConsumers provides org query readers to the background worker service registry.
func RegisterConsumers(w *platform.Worker) error {
	if err := platform.Provide[domain.CompanyReader](w.Services, infrastructure.NewCompanyReader(w.DB, w.Config.App.Timezone)); err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := platform.Provide[domain.LocationReader](w.Services, infrastructure.NewLocationReader(w.DB)); err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := platform.Provide[domain.UserReader](w.Services, infrastructure.NewUserReader(w.DB)); err != nil {
		return fmt.Errorf("org: %w", err)
	}
	return nil
}
