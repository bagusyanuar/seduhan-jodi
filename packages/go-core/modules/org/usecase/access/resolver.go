package access

import (
	"context"
	"errors"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

var _ middleware.AccessResolver = (*Resolver)(nil)

// Deps holds dependencies required by Resolver.
type Deps struct {
	Sessions       domain.SessionRepository
	Users          domain.UserRepository
	Roles          domain.RoleRepository
	UserRoles      domain.UserRoleRepository
	Cache          *Cache
	SessionIdleTTL time.Duration
	Now            func() time.Time
}

// Resolver implements middleware.AccessResolver backed by org repositories and an optional Cache.
type Resolver struct {
	sessions       domain.SessionRepository
	users          domain.UserRepository
	roles          domain.RoleRepository
	userRoles      domain.UserRoleRepository
	cache          *Cache
	sessionIdleTTL time.Duration
	now            func() time.Time
}

// NewResolver constructs a Resolver.
func NewResolver(deps Deps) *Resolver {
	now := deps.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &Resolver{
		sessions:       deps.Sessions,
		users:          deps.Users,
		roles:          deps.Roles,
		userRoles:      deps.UserRoles,
		cache:          deps.Cache,
		sessionIdleTTL: deps.SessionIdleTTL,
		now:            now,
	}
}

// Resolve returns the effective Access for s, checking session activity, user status,
// and active roles scoped to s.OutletID (or company-wide roles when OutletID is empty).
func (r *Resolver) Resolve(ctx context.Context, s middleware.Subject) (middleware.Access, error) {
	if s.CompanyID == "" || s.UserID == "" || s.SessionID == "" {
		return middleware.Access{Active: false}, nil
	}

	var uGen, cGen uint64
	if r.cache != nil {
		if cached, hit, ug, cg := r.cache.getWithGenerations(s); hit {
			return cached, nil
		} else {
			uGen, cGen = ug, cg
		}
	}

	sess, err := r.sessions.GetByID(ctx, s.CompanyID, s.SessionID)
	if errors.Is(err, domain.ErrSessionNotFound) {
		return middleware.Access{Active: false}, nil
	}
	if err != nil {
		return middleware.Access{}, err
	}
	if sess.UserID != s.UserID || !sess.IsActive(r.now(), r.sessionIdleTTL) {
		return middleware.Access{Active: false}, nil
	}

	user, err := r.users.GetByID(ctx, s.CompanyID, s.UserID)
	if errors.Is(err, domain.ErrUserNotFound) {
		return middleware.Access{Active: false}, nil
	}
	if err != nil {
		return middleware.Access{}, err
	}
	if user.Status != domain.UserStatusActive {
		return middleware.Access{Active: false}, nil
	}

	roles, err := r.userRoles.ListActiveBySubject(ctx, s.CompanyID, s.UserID, s.OutletID)
	if err != nil {
		return middleware.Access{}, err
	}

	var isOwner bool
	roleIDs := make([]string, 0, len(roles))
	for _, role := range roles {
		if role.Code != nil && *role.Code == domain.BuiltinRoleOwner {
			isOwner = true
			break
		}
		roleIDs = append(roleIDs, role.ID)
	}

	resolved := middleware.Access{
		Active:             true,
		MustChangePassword: user.MustChangePassword,
		IsOwner:            isOwner,
	}

	if !isOwner && len(roleIDs) > 0 {
		codes, err := r.roles.GetPermissionsByRoleIDs(ctx, roleIDs)
		if err != nil {
			return middleware.Access{}, err
		}
		perms := make(map[string]struct{}, len(codes))
		for _, code := range codes {
			perms[code] = struct{}{}
		}
		resolved.Permissions = perms
	}

	if r.cache != nil {
		r.cache.storeIfCurrent(s, resolved, uGen, cGen)
	}

	return resolved, nil
}
