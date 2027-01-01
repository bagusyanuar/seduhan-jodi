// Package delivery registers HTTP routes and handlers for the org module.
package delivery

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/limiter"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/outbox"
)

// Deps holds all dependencies constructed by org.Register for feature route registration.
type Deps struct {
	HTTP        fiber.Router
	Config      config.Config
	Log         *zap.Logger
	Tx          trx.Manager
	Audit       audit.Recorder
	Outbox      outbox.Publisher
	Tokens      *jwt.Manager
	Invalidator domain.AccessInvalidator
	Limiter     limiter.RateLimiter
	Guard       *middleware.Guard

	Companies     domain.CompanyRepository
	Locations     domain.LocationRepository
	Users         domain.UserRepository
	Identities    domain.UserIdentityRepository
	Sessions      domain.SessionRepository
	LoginAttempts domain.LoginAttemptRepository
	Roles         domain.RoleRepository
	UserRoles     domain.UserRoleRepository
	Permissions   domain.PermissionRepository

	CompanyReader  domain.CompanyReader
	LocationReader domain.LocationReader
	UserReader     domain.UserReader

	BuiltinRoles []string
	LocationType string
	TaxReady     func(ctx context.Context, companyID string) (bool, error)
}

// Routes mounts all org feature routes under api (/api/v1) and root HTTP routes (JWKS).
// Individual feature routes are added in tasks #69 through #75.
func Routes(api fiber.Router, deps *Deps) error {
	if err := registerAuthRoutes(api, deps); err != nil {
		return err
	}
	if err := registerCompanyRoutes(api, deps); err != nil {
		return err
	}
	if err := registerUserRoutes(api, deps); err != nil {
		return err
	}
	if err := registerRoleRoutes(api, deps); err != nil {
		return err
	}
	return registerLoginHistoryRoutes(api, deps)
}
