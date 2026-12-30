package middleware

import (
	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
)

// Guard binds a JWT manager and AccessResolver once so modules can protect
// routes without knowing about token verification or access resolution internals.
type Guard struct {
	tokens   *jwt.Manager
	resolver AccessResolver
}

// NewGuard constructs a Guard with the given token manager and access resolver.
func NewGuard(tokens *jwt.Manager, resolver AccessResolver) *Guard {
	return &Guard{
		tokens:   tokens,
		resolver: resolver,
	}
}

// Auth returns the authentication middleware bound to this Guard.
func (g *Guard) Auth(opts ...AuthOption) fiber.Handler {
	return Auth(g.tokens, g.resolver, opts...)
}

// RequirePermission returns the permission-checking middleware.
func (g *Guard) RequirePermission(codes ...string) fiber.Handler {
	return RequirePermission(codes...)
}
