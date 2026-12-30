// Package middleware provides shared HTTP middleware and authentication/access types.
package middleware

import (
	"context"

	"github.com/gofiber/fiber/v3"
)

type localsKey int

const (
	subjectLocalsKey localsKey = iota + 1
	accessLocalsKey
)

// Subject is the authenticated identity extracted from an access token.
type Subject struct {
	UserID    string
	CompanyID string
	SessionID string
	OutletID  string // empty in backoffice
	DeviceID  string // empty in backoffice
}

// Access is the effective authorization state for a Subject on the current request.
type Access struct {
	Active             bool
	MustChangePassword bool
	IsOwner            bool
	Permissions        map[string]struct{}
}

// Has reports whether the subject holds the given permission code (implicitly true for owners).
func (a Access) Has(code string) bool {
	if a.IsOwner {
		return true
	}
	_, ok := a.Permissions[code]
	return ok
}

// AccessResolver loads the current Access for a Subject (implemented by modules/org/usecase/access).
type AccessResolver interface {
	Resolve(ctx context.Context, s Subject) (Access, error)
}

type authOptions struct {
	allowPasswordChangePending bool
}

// AuthOption configures the Auth middleware behavior.
type AuthOption func(*authOptions)

// AllowPasswordChangePending allows routes to be accessed by users who must change their password.
func AllowPasswordChangePending() AuthOption {
	return func(o *authOptions) {
		o.allowPasswordChangePending = true
	}
}

// SubjectFrom returns the Subject stored in Fiber locals by Auth middleware.
func SubjectFrom(c fiber.Ctx) (Subject, bool) {
	s, ok := c.Locals(subjectLocalsKey).(Subject)
	return s, ok
}

// AccessFrom returns the Access stored in Fiber locals by Auth middleware.
func AccessFrom(c fiber.Ctx) (Access, bool) {
	a, ok := c.Locals(accessLocalsKey).(Access)
	return a, ok
}
