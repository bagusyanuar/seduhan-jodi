// Package contextutil carries the authenticated identity and data scope of a
// request (go-authentication.md, multi-outlet.md).
//
// The scope lives in context.Context so usecases and repositories, which must
// not import Fiber, can read it. The Fiber helpers store it on the request's
// context (fiber.Ctx.SetContext) so c.Context() passed to a usecase carries it.
package contextutil

import (
	"context"
	"errors"

	"github.com/gofiber/fiber/v3"
)

// ErrUnauthenticated is returned when no authenticated user is present.
var ErrUnauthenticated = errors.New("contextutil: unauthenticated")

// Scope is who is calling and which data they act on.
type Scope struct {
	UserID     string
	CompanyID  string
	OutletID   string // Seduhan Jodi outlet-level requests
	LocationID string // stock location (outlet or warehouse)
	DeviceID   string // POS and KDS devices
}

// IsAuthenticated reports whether the scope has a user.
func (s Scope) IsAuthenticated() bool { return s.UserID != "" }

type scopeKey struct{}
type supervisorKey struct{}
type requestIDKey struct{}

// WithScope returns a copy of ctx carrying s.
func WithScope(ctx context.Context, s Scope) context.Context {
	return context.WithValue(ctx, scopeKey{}, s)
}

// ScopeFrom returns the scope in ctx, or an empty Scope.
func ScopeFrom(ctx context.Context) Scope {
	s, _ := ctx.Value(scopeKey{}).(Scope)
	return s
}

// RequireScope returns the scope in ctx, or ErrUnauthenticated when there is no user.
func RequireScope(ctx context.Context) (Scope, error) {
	s := ScopeFrom(ctx)
	if !s.IsAuthenticated() {
		return Scope{}, ErrUnauthenticated
	}
	return s, nil
}

// UserID returns the authenticated user ID in ctx, or "".
func UserID(ctx context.Context) string { return ScopeFrom(ctx).UserID }

// CompanyID returns the company scope in ctx, or "".
func CompanyID(ctx context.Context) string { return ScopeFrom(ctx).CompanyID }

// OutletID returns the outlet scope in ctx, or "".
func OutletID(ctx context.Context) string { return ScopeFrom(ctx).OutletID }

// LocationID returns the stock location scope in ctx, or "".
func LocationID(ctx context.Context) string { return ScopeFrom(ctx).LocationID }

// DeviceID returns the device in ctx, or "".
func DeviceID(ctx context.Context) string { return ScopeFrom(ctx).DeviceID }

// WithSupervisorID returns a copy of ctx carrying the user ID of a supervisor
// who approved the current action (PIN approval).
func WithSupervisorID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, supervisorKey{}, id)
}

// SupervisorID returns the approving supervisor in ctx, or "".
func SupervisorID(ctx context.Context) string {
	id, _ := ctx.Value(supervisorKey{}).(string)
	return id
}

// WithRequestID returns a copy of ctx carrying the request ID for log correlation.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestID returns the request ID in ctx, or "".
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// SetScope stores s on the request context of c. Auth middleware calls it after verifying the token.
func SetScope(c fiber.Ctx, s Scope) {
	c.SetContext(WithScope(c.Context(), s))
}

// GetScope returns the scope stored on c, or an empty Scope.
func GetScope(c fiber.Ctx) Scope {
	return ScopeFrom(c.Context())
}

// SetSupervisorID stores the approving supervisor on the request context of c.
func SetSupervisorID(c fiber.Ctx, id string) {
	c.SetContext(WithSupervisorID(c.Context(), id))
}

// SetRequestID stores the request ID on the request context of c.
func SetRequestID(c fiber.Ctx, id string) {
	c.SetContext(WithRequestID(c.Context(), id))
}
