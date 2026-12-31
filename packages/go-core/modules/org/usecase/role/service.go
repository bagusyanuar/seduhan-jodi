package role

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/validator"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

// Service implements role and permission management use cases.
type Service struct {
	deps Deps
}

// NewService constructs a role Service.
func NewService(deps Deps) *Service {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	if deps.Invalidator == nil {
		deps.Invalidator = domain.NoopAccessInvalidator{}
	}
	if deps.Log == nil {
		deps.Log = zap.NewNop()
	}
	return &Service{deps: deps}
}

// List returns paginated roles with user and permission counts in a fixed number of queries.
func (s *Service) List(ctx context.Context, companyID string, filter domain.RoleFilter, params domain.ListParams) ([]Summary, int64, error) {
	roles, total, err := s.deps.Roles.List(ctx, companyID, filter, params)
	if err != nil {
		return nil, 0, fmt.Errorf("role: list: %w", err)
	}
	if len(roles) == 0 {
		return []Summary{}, total, nil
	}

	roleIDs := make([]string, 0, len(roles))
	hasOwner := false
	for _, r := range roles {
		roleIDs = append(roleIDs, r.ID)
		if isOwnerRole(r) {
			hasOwner = true
		}
	}

	userCounts, err := s.deps.UserRoles.CountUsersByRoleIDs(ctx, companyID, roleIDs)
	if err != nil {
		return nil, 0, fmt.Errorf("role: count users: %w", err)
	}

	permCounts, err := s.deps.Roles.CountPermissionsByRoleIDs(ctx, roleIDs)
	if err != nil {
		return nil, 0, fmt.Errorf("role: count permissions: %w", err)
	}

	var catalogCount int
	if hasOwner {
		catalogCount, err = s.deps.Permissions.CountAll(ctx)
		if err != nil {
			return nil, 0, fmt.Errorf("role: count catalog permissions: %w", err)
		}
	}

	out := make([]Summary, 0, len(roles))
	for _, r := range roles {
		pCount := permCounts[r.ID]
		if isOwnerRole(r) {
			pCount = catalogCount
		}
		out = append(out, Summary{
			ID:              r.ID,
			Code:            r.Code,
			Name:            r.Name,
			Description:     r.Description,
			IsSystem:        r.IsSystem,
			Status:          r.Status,
			UserCount:       userCounts[r.ID],
			PermissionCount: pCount,
		})
	}
	return out, total, nil
}

// Get returns role detail with permission codes and caller-computed editable flags.
func (s *Service) Get(ctx context.Context, companyID, roleID string, callerIsOwner bool) (Detail, error) {
	r, err := s.deps.Roles.GetByID(ctx, companyID, roleID)
	if err != nil {
		return Detail{}, err
	}
	return s.buildDetail(ctx, companyID, r, callerIsOwner, nil)
}

// ListUsers returns paginated users holding the given role.
func (s *Service) ListUsers(ctx context.Context, companyID, roleID string, params domain.ListParams) ([]domain.User, int64, error) {
	if _, err := s.deps.Roles.GetByID(ctx, companyID, roleID); err != nil {
		return nil, 0, err
	}
	users, total, err := s.deps.UserRoles.ListUsersByRole(ctx, companyID, roleID, params)
	if err != nil {
		return nil, 0, fmt.Errorf("role: list users: %w", err)
	}
	return users, total, nil
}

// Create creates a new custom role with validated permissions and records an audit entry.
func (s *Service) Create(ctx context.Context, companyID, actorID string, callerIsOwner bool, input CreateInput) (Detail, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Detail{}, validator.FieldErrors{"name": {"name wajib diisi"}}
	}
	desc := normalizeDescription(input.Description)
	codes := uniqueSortedCodes(input.PermissionCodes)

	perms, err := s.validatePermissionCodes(ctx, codes)
	if err != nil {
		return Detail{}, err
	}
	if !callerIsOwner {
		for _, p := range perms {
			if p.OwnerOnlyGrant {
				return Detail{}, domain.ErrOwnerOnly
			}
		}
	}

	now := s.deps.Now()
	role := domain.NewRole(companyID, nil, name, desc, &actorID, now)

	if err := s.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		if err := s.deps.Roles.Create(txCtx, role); err != nil {
			return err
		}
		if err := s.deps.Roles.ReplacePermissions(txCtx, role.ID, codes); err != nil {
			return fmt.Errorf("role: replace permissions on create: %w", err)
		}
		if err := s.deps.Audit.Record(txCtx, audit.Entry{
			Action:     "org.role.create",
			EntityType: "org.role",
			EntityID:   role.ID,
			After: roleAuditSnapshot{
				Name:            role.Name,
				Description:     role.Description,
				Status:          role.Status,
				Version:         role.Version,
				PermissionCodes: codes,
			},
		}); err != nil {
			return fmt.Errorf("role: record create audit: %w", err)
		}
		return nil
	}); err != nil {
		return Detail{}, err
	}

	return Detail{
		Summary: Summary{
			ID:              role.ID,
			Code:            role.Code,
			Name:            role.Name,
			Description:     role.Description,
			IsSystem:        role.IsSystem,
			Status:          role.Status,
			UserCount:       0,
			PermissionCount: len(codes),
		},
		PermissionCodes: codes,
		Version:         role.Version,
		Editable:        computeEditable(role, callerIsOwner),
	}, nil
}

// Update updates a role's metadata and/or permissions, enforcing built-in and Owner-only rules.
func (s *Service) Update(ctx context.Context, companyID, actorID string, callerIsOwner bool, roleID string, input UpdateInput) (Detail, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Detail{}, validator.FieldErrors{"name": {"name wajib diisi"}}
	}
	desc := normalizeDescription(input.Description)
	newCodes := uniqueSortedCodes(input.PermissionCodes)

	permMap, err := s.validatePermissionCodes(ctx, newCodes)
	if err != nil {
		return Detail{}, err
	}

	var updated domain.Role
	var permChanged bool

	if err := s.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		role, err := s.deps.Roles.GetByIDForUpdate(txCtx, companyID, roleID)
		if err != nil {
			return err
		}
		if role.Version != input.Version {
			return domain.ErrConflictStale
		}

		oldCodes, err := s.loadRolePermissions(txCtx, role)
		if err != nil {
			return err
		}

		permsEqual := slices.Equal(oldCodes, newCodes)

		if role.IsSystem {
			if name != role.Name || !equalStringPtr(desc, role.Description) {
				return domain.ErrBuiltinRoleProtected
			}
			if isOwnerRole(role) || isAdminRole(role) {
				if !permsEqual {
					return domain.ErrBuiltinRoleProtected
				}
			} else if !permsEqual && !callerIsOwner {
				return domain.ErrOwnerOnly
			}
		}

		if !permsEqual && !callerIsOwner {
			if err := s.checkOwnerOnlyDiff(txCtx, oldCodes, newCodes, permMap); err != nil {
				return err
			}
		}

		before := roleAuditSnapshot{
			Name:            role.Name,
			Description:     role.Description,
			Status:          role.Status,
			Version:         role.Version,
			PermissionCodes: oldCodes,
		}

		role.Name = name
		role.Description = desc
		role.UpdatedAt = s.deps.Now()
		role.UpdatedBy = &actorID

		if err := s.deps.Roles.Update(txCtx, role); err != nil {
			return err
		}
		role.Version++

		if !permsEqual && !isOwnerRole(role) {
			if err := s.deps.Roles.ReplacePermissions(txCtx, role.ID, newCodes); err != nil {
				return fmt.Errorf("role: replace permissions on update: %w", err)
			}
			permChanged = true
		}

		if err := s.deps.Audit.Record(txCtx, audit.Entry{
			Action:     "org.role.update",
			EntityType: "org.role",
			EntityID:   role.ID,
			Before:     before,
			After: roleAuditSnapshot{
				Name:            role.Name,
				Description:     role.Description,
				Status:          role.Status,
				Version:         role.Version,
				PermissionCodes: newCodes,
			},
		}); err != nil {
			return fmt.Errorf("role: record update audit: %w", err)
		}

		updated = role
		return nil
	}); err != nil {
		return Detail{}, err
	}

	if permChanged {
		s.deps.Invalidator.InvalidateCompany(companyID)
	}

	return s.buildDetail(ctx, companyID, updated, callerIsOwner, newCodes)
}

// Deactivate deactivates a custom role if no active user holds it (ORG-C-02).
func (s *Service) Deactivate(ctx context.Context, companyID, actorID string, callerIsOwner bool, roleID string) (Detail, error) {
	return s.setStatus(ctx, companyID, actorID, callerIsOwner, roleID, domain.RoleStatusInactive, "org.role.deactivate")
}

// Activate reactivates an inactive custom role.
func (s *Service) Activate(ctx context.Context, companyID, actorID string, callerIsOwner bool, roleID string) (Detail, error) {
	return s.setStatus(ctx, companyID, actorID, callerIsOwner, roleID, domain.RoleStatusActive, "org.role.activate")
}

func (s *Service) setStatus(ctx context.Context, companyID, actorID string, callerIsOwner bool, roleID, targetStatus, auditAction string) (Detail, error) {
	var updated domain.Role
	var perms []string
	var changed bool

	if err := s.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		role, err := s.deps.Roles.GetByIDForUpdate(txCtx, companyID, roleID)
		if err != nil {
			return err
		}
		if role.IsSystem {
			return domain.ErrBuiltinRoleProtected
		}

		if targetStatus == domain.RoleStatusInactive {
			activeUsers, err := s.deps.UserRoles.CountActiveUsersByRole(txCtx, companyID, role.ID)
			if err != nil {
				return fmt.Errorf("role: count active users: %w", err)
			}
			if activeUsers > 0 {
				return domain.ErrRoleInUse
			}
		}

		perms, err = s.loadRolePermissions(txCtx, role)
		if err != nil {
			return err
		}

		if role.Status == targetStatus {
			updated = role
			return nil
		}

		before := roleAuditSnapshot{
			Name:            role.Name,
			Description:     role.Description,
			Status:          role.Status,
			Version:         role.Version,
			PermissionCodes: perms,
		}

		role.Status = targetStatus
		role.UpdatedAt = s.deps.Now()
		role.UpdatedBy = &actorID

		if err := s.deps.Roles.Update(txCtx, role); err != nil {
			return err
		}
		role.Version++

		if err := s.deps.Audit.Record(txCtx, audit.Entry{
			Action:     auditAction,
			EntityType: "org.role",
			EntityID:   role.ID,
			Before:     before,
			After: roleAuditSnapshot{
				Name:            role.Name,
				Description:     role.Description,
				Status:          role.Status,
				Version:         role.Version,
				PermissionCodes: perms,
			},
		}); err != nil {
			return fmt.Errorf("role: record status audit: %w", err)
		}

		updated = role
		changed = true
		return nil
	}); err != nil {
		return Detail{}, err
	}

	if changed {
		s.deps.Invalidator.InvalidateCompany(companyID)
	}

	return s.buildDetail(ctx, companyID, updated, callerIsOwner, perms)
}

// ListPermissions returns the permission catalog grouped by group_label in sort_order.
func (s *Service) ListPermissions(ctx context.Context) ([]PermissionGroup, error) {
	all, err := s.deps.Permissions.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("role: list permissions: %w", err)
	}

	groups := make([]PermissionGroup, 0)
	indexByGroup := make(map[string]int)
	for _, p := range all {
		idx, ok := indexByGroup[p.GroupLabel]
		if !ok {
			idx = len(groups)
			indexByGroup[p.GroupLabel] = idx
			groups = append(groups, PermissionGroup{Group: p.GroupLabel})
		}
		groups[idx].Permissions = append(groups[idx].Permissions, p)
	}
	return groups, nil
}

// Lookup returns active roles for dropdowns.
func (s *Service) Lookup(ctx context.Context, companyID, search string, params domain.ListParams) ([]LookupItem, int64, error) {
	roles, total, err := s.deps.Roles.List(ctx, companyID, domain.RoleFilter{
		Status: domain.RoleStatusActive,
		Search: search,
	}, params)
	if err != nil {
		return nil, 0, fmt.Errorf("role: lookup: %w", err)
	}

	out := make([]LookupItem, 0, len(roles))
	for _, r := range roles {
		out = append(out, LookupItem{
			ID:   r.ID,
			Name: r.Name,
			Code: r.Code,
		})
	}
	return out, total, nil
}

func (s *Service) buildDetail(ctx context.Context, companyID string, r domain.Role, callerIsOwner bool, preloadedPerms []string) (Detail, error) {
	userCounts, err := s.deps.UserRoles.CountUsersByRoleIDs(ctx, companyID, []string{r.ID})
	if err != nil {
		return Detail{}, fmt.Errorf("role: count users for detail: %w", err)
	}

	perms := preloadedPerms
	if perms == nil {
		perms, err = s.loadRolePermissions(ctx, r)
		if err != nil {
			return Detail{}, err
		}
	}

	return Detail{
		Summary: Summary{
			ID:              r.ID,
			Code:            r.Code,
			Name:            r.Name,
			Description:     r.Description,
			IsSystem:        r.IsSystem,
			Status:          r.Status,
			UserCount:       userCounts[r.ID],
			PermissionCount: len(perms),
		},
		PermissionCodes: perms,
		Version:         r.Version,
		Editable:        computeEditable(r, callerIsOwner),
	}, nil
}

func (s *Service) loadRolePermissions(ctx context.Context, r domain.Role) ([]string, error) {
	if isOwnerRole(r) {
		all, err := s.deps.Permissions.ListAll(ctx)
		if err != nil {
			return nil, fmt.Errorf("role: list catalog permissions: %w", err)
		}
		codes := make([]string, 0, len(all))
		for _, p := range all {
			codes = append(codes, p.Code)
		}
		slices.Sort(codes)
		return codes, nil
	}
	codes, err := s.deps.Roles.GetPermissions(ctx, r.ID)
	if err != nil {
		return nil, fmt.Errorf("role: get permissions: %w", err)
	}
	if codes == nil {
		codes = []string{}
	}
	slices.Sort(codes)
	return codes, nil
}

func (s *Service) validatePermissionCodes(ctx context.Context, codes []string) (map[string]domain.Permission, error) {
	if len(codes) == 0 {
		return map[string]domain.Permission{}, nil
	}
	perms, err := s.deps.Permissions.ListByCodes(ctx, codes)
	if err != nil {
		return nil, fmt.Errorf("role: validate permission codes: %w", err)
	}
	found := make(map[string]domain.Permission, len(perms))
	for _, p := range perms {
		found[p.Code] = p
	}
	var unknown []string
	for _, c := range codes {
		if _, ok := found[c]; !ok {
			unknown = append(unknown, c)
		}
	}
	if len(unknown) > 0 {
		return nil, validator.FieldErrors{
			"permission_codes": {fmt.Sprintf("kode permission tidak ditemukan: %s", strings.Join(unknown, ", "))},
		}
	}
	return found, nil
}

// checkOwnerOnlyDiff rejects added or removed codes that have owner_only_grant (BR-CORE-ORG-024).
// Unchanged codes are not checked so an Admin can edit other parts of a role holding them.
func (s *Service) checkOwnerOnlyDiff(ctx context.Context, oldCodes, newCodes []string, newPermMap map[string]domain.Permission) error {
	oldSet := make(map[string]struct{}, len(oldCodes))
	for _, c := range oldCodes {
		oldSet[c] = struct{}{}
	}
	newSet := make(map[string]struct{}, len(newCodes))
	for _, c := range newCodes {
		newSet[c] = struct{}{}
	}

	for _, c := range newCodes {
		if _, existed := oldSet[c]; !existed {
			if newPermMap[c].OwnerOnlyGrant {
				return domain.ErrOwnerOnly
			}
		}
	}

	var removed []string
	for _, c := range oldCodes {
		if _, kept := newSet[c]; !kept {
			removed = append(removed, c)
		}
	}
	if len(removed) > 0 {
		removedPerms, err := s.deps.Permissions.ListByCodes(ctx, removed)
		if err != nil {
			return fmt.Errorf("role: check removed permissions: %w", err)
		}
		for _, p := range removedPerms {
			if p.OwnerOnlyGrant {
				return domain.ErrOwnerOnly
			}
		}
	}
	return nil
}

func computeEditable(r domain.Role, callerIsOwner bool) EditableFlags {
	if !r.IsSystem {
		return EditableFlags{Name: true, Permissions: true, Status: true}
	}
	if isOwnerRole(r) || isAdminRole(r) {
		return EditableFlags{Name: false, Permissions: false, Status: false}
	}
	return EditableFlags{Name: false, Permissions: callerIsOwner, Status: false}
}

func isOwnerRole(r domain.Role) bool {
	return r.Code != nil && *r.Code == domain.BuiltinRoleOwner
}

func isAdminRole(r domain.Role) bool {
	return r.Code != nil && *r.Code == domain.BuiltinRoleAdmin
}

func uniqueSortedCodes(codes []string) []string {
	if len(codes) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(codes))
	out := make([]string, 0, len(codes))
	for _, c := range codes {
		if _, ok := seen[c]; ok {
			continue
		}
		seen[c] = struct{}{}
		out = append(out, c)
	}
	slices.Sort(out)
	return out
}

func normalizeDescription(desc *string) *string {
	if desc == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*desc)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func equalStringPtr(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}
