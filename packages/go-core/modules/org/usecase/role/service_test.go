package role_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/access"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/role"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/validator"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

type fakeTx struct{}

func (fakeTx) Execute(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type recordedAudit struct {
	entries []audit.Entry
}

func (a *recordedAudit) Record(_ context.Context, e audit.Entry) error {
	a.entries = append(a.entries, e)
	return nil
}

type memRoleRepo struct {
	roles     map[string]domain.Role
	rolePerms map[string][]string
}

func newMemRoleRepo() *memRoleRepo {
	return &memRoleRepo{
		roles:     make(map[string]domain.Role),
		rolePerms: make(map[string][]string),
	}
}

func (r *memRoleRepo) GetByID(_ context.Context, companyID, id string) (domain.Role, error) {
	rl, ok := r.roles[id]
	if !ok || rl.CompanyID != companyID {
		return domain.Role{}, domain.ErrRoleNotFound
	}
	return rl, nil
}

func (r *memRoleRepo) GetByIDForUpdate(ctx context.Context, companyID, id string) (domain.Role, error) {
	return r.GetByID(ctx, companyID, id)
}

func (r *memRoleRepo) GetByIDsForShare(_ context.Context, companyID string, ids []string) ([]domain.Role, error) {
	var out []domain.Role
	for _, id := range ids {
		if rl, ok := r.roles[id]; ok && rl.CompanyID == companyID {
			out = append(out, rl)
		}
	}
	return out, nil
}

func (r *memRoleRepo) GetByCode(_ context.Context, companyID, code string) (domain.Role, error) {
	for _, rl := range r.roles {
		if rl.CompanyID == companyID && rl.Code != nil && *rl.Code == code {
			return rl, nil
		}
	}
	return domain.Role{}, domain.ErrRoleNotFound
}

func (r *memRoleRepo) GetByCodeForUpdate(ctx context.Context, companyID, code string) (domain.Role, error) {
	return r.GetByCode(ctx, companyID, code)
}

func (r *memRoleRepo) List(_ context.Context, companyID string, filter domain.RoleFilter, params domain.ListParams) ([]domain.Role, int64, error) {
	var matched []domain.Role
	for _, rl := range r.roles {
		if rl.CompanyID != companyID {
			continue
		}
		if filter.Status != "" && rl.Status != filter.Status {
			continue
		}
		if filter.Search != "" && !strings.Contains(strings.ToLower(rl.Name), strings.ToLower(strings.TrimSpace(filter.Search))) {
			continue
		}
		matched = append(matched, rl)
	}
	slices.SortFunc(matched, func(a, b domain.Role) int {
		if a.IsSystem != b.IsSystem {
			if a.IsSystem {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Name, b.Name)
	})
	total := int64(len(matched))
	start := params.Offset()
	if start >= len(matched) {
		return nil, total, nil
	}
	end := start + params.PerPage
	if end > len(matched) {
		end = len(matched)
	}
	return matched[start:end], total, nil
}

func (r *memRoleRepo) Create(_ context.Context, rl domain.Role) error {
	for _, existing := range r.roles {
		if existing.CompanyID == rl.CompanyID && strings.EqualFold(existing.Name, rl.Name) {
			return domain.ErrRoleNameTaken
		}
	}
	r.roles[rl.ID] = rl
	return nil
}

func (r *memRoleRepo) Update(_ context.Context, rl domain.Role) error {
	existing, ok := r.roles[rl.ID]
	if !ok || existing.CompanyID != rl.CompanyID {
		return domain.ErrRoleNotFound
	}
	if existing.Version != rl.Version {
		return domain.ErrConflictStale
	}
	for _, other := range r.roles {
		if other.ID != rl.ID && other.CompanyID == rl.CompanyID && strings.EqualFold(other.Name, rl.Name) {
			return domain.ErrRoleNameTaken
		}
	}
	rl.Version++
	r.roles[rl.ID] = rl
	return nil
}

func (r *memRoleRepo) GetPermissions(_ context.Context, roleID string) ([]string, error) {
	return append([]string(nil), r.rolePerms[roleID]...), nil
}

func (r *memRoleRepo) GetPermissionsByRoleIDs(_ context.Context, roleIDs []string) ([]string, error) {
	seen := make(map[string]struct{})
	var out []string
	for _, id := range roleIDs {
		for _, c := range r.rolePerms[id] {
			if _, ok := seen[c]; !ok {
				seen[c] = struct{}{}
				out = append(out, c)
			}
		}
	}
	slices.Sort(out)
	return out, nil
}

func (r *memRoleRepo) CountPermissionsByRoleIDs(_ context.Context, roleIDs []string) (map[string]int, error) {
	counts := make(map[string]int, len(roleIDs))
	for _, id := range roleIDs {
		counts[id] = len(r.rolePerms[id])
	}
	return counts, nil
}

func (r *memRoleRepo) ReplacePermissions(_ context.Context, roleID string, codes []string) error {
	r.rolePerms[roleID] = append([]string(nil), codes...)
	return nil
}

func (r *memRoleRepo) ListBuiltinRoles(context.Context) ([]domain.BuiltinRole, error) {
	return nil, nil
}

func (r *memRoleRepo) GetBuiltinRolePermissions(context.Context, string) ([]string, error) {
	return nil, nil
}

type memUserRoleRepo struct {
	users      map[string]domain.User
	userRoles  map[string][]string // userID -> []roleID
	roles      *memRoleRepo
}

func newMemUserRoleRepo(roles *memRoleRepo) *memUserRoleRepo {
	return &memUserRoleRepo{
		users:     make(map[string]domain.User),
		userRoles: make(map[string][]string),
		roles:     roles,
	}
}

func (u *memUserRoleRepo) ListByUser(_ context.Context, companyID, userID string) ([]domain.Role, error) {
	var out []domain.Role
	for _, rid := range u.userRoles[userID] {
		if rl, ok := u.roles.roles[rid]; ok && rl.CompanyID == companyID {
			out = append(out, rl)
		}
	}
	return out, nil
}

func (u *memUserRoleRepo) ListActiveBySubject(_ context.Context, companyID, userID, _ string) ([]domain.Role, error) {
	var out []domain.Role
	for _, rid := range u.userRoles[userID] {
		if rl, ok := u.roles.roles[rid]; ok && rl.CompanyID == companyID && rl.Status == domain.RoleStatusActive {
			out = append(out, rl)
		}
	}
	return out, nil
}

func (u *memUserRoleRepo) ListByUsers(context.Context, string, []string) (map[string][]domain.Role, error) {
	return nil, nil
}

func (u *memUserRoleRepo) ListUsersByRole(_ context.Context, companyID, roleID string, params domain.ListParams) ([]domain.User, int64, error) {
	var out []domain.User
	for uid, rids := range u.userRoles {
		if slices.Contains(rids, roleID) {
			if usr, ok := u.users[uid]; ok && usr.CompanyID == companyID {
				out = append(out, usr)
			}
		}
	}
	return out, int64(len(out)), nil
}

func (u *memUserRoleRepo) CountUsersByRoleIDs(_ context.Context, companyID string, roleIDs []string) (map[string]int, error) {
	counts := make(map[string]int, len(roleIDs))
	for _, rid := range roleIDs {
		for uid, rids := range u.userRoles {
			if usr, ok := u.users[uid]; ok && usr.CompanyID == companyID && slices.Contains(rids, rid) {
				counts[rid]++
			}
		}
	}
	return counts, nil
}

func (u *memUserRoleRepo) CountActiveUsersByRole(_ context.Context, companyID, roleID string) (int64, error) {
	var count int64
	for uid, rids := range u.userRoles {
		if usr, ok := u.users[uid]; ok && usr.CompanyID == companyID && usr.Status == domain.UserStatusActive && slices.Contains(rids, roleID) {
			count++
		}
	}
	return count, nil
}

func (u *memUserRoleRepo) ReplaceUserRoles(_ context.Context, _, userID string, roleIDs []string, _ *string, _ time.Time) error {
	u.userRoles[userID] = append([]string(nil), roleIDs...)
	return nil
}

func (u *memUserRoleRepo) CountActiveOwners(context.Context, string) (int64, error) {
	return 1, nil
}

type memPermRepo struct {
	perms []domain.Permission
}

func (p *memPermRepo) ListAll(context.Context) ([]domain.Permission, error) {
	return append([]domain.Permission(nil), p.perms...), nil
}

func (p *memPermRepo) ListByCodes(_ context.Context, codes []string) ([]domain.Permission, error) {
	var out []domain.Permission
	for _, perm := range p.perms {
		if slices.Contains(codes, perm.Code) {
			out = append(out, perm)
		}
	}
	return out, nil
}

func (p *memPermRepo) CountAll(context.Context) (int, error) {
	return len(p.perms), nil
}

type memSessionRepo struct {
	sessions map[string]domain.Session
}

func (s *memSessionRepo) GetByID(_ context.Context, companyID, id string) (domain.Session, error) {
	sess, ok := s.sessions[id]
	if !ok || sess.CompanyID != companyID {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return sess, nil
}
func (s *memSessionRepo) GetByIDForUpdate(context.Context, string) (domain.Session, error) {
	return domain.Session{}, nil
}
func (s *memSessionRepo) ListActiveByUser(context.Context, string, string, time.Time, time.Duration) ([]domain.Session, error) {
	return nil, nil
}
func (s *memSessionRepo) Create(context.Context, domain.Session) error  { return nil }
func (s *memSessionRepo) Update(context.Context, domain.Session) error  { return nil }
func (s *memSessionRepo) RevokeByUser(context.Context, string, string, string, time.Time, string) error {
	return nil
}

type memUserRepo struct {
	users map[string]domain.User
}

func (u *memUserRepo) GetByID(_ context.Context, companyID, id string) (domain.User, error) {
	usr, ok := u.users[id]
	if !ok || usr.CompanyID != companyID {
		return domain.User{}, domain.ErrUserNotFound
	}
	return usr, nil
}
func (u *memUserRepo) GetByIDs(context.Context, string, []string) ([]domain.User, error) {
	return nil, nil
}
func (u *memUserRepo) GetByUsername(context.Context, string, string) (domain.User, error) {
	return domain.User{}, nil
}
func (u *memUserRepo) GetByEmail(context.Context, string, string) (domain.User, error) {
	return domain.User{}, nil
}
func (u *memUserRepo) List(context.Context, string, domain.UserFilter, domain.ListParams) ([]domain.User, int64, error) {
	return nil, 0, nil
}
func (u *memUserRepo) Create(context.Context, domain.User) error { return nil }
func (u *memUserRepo) Update(context.Context, domain.User) error { return nil }
func (u *memUserRepo) UpdateLastLogin(context.Context, string, string, time.Time) error {
	return nil
}

func defaultTestPerms() []domain.Permission {
	return []domain.Permission{
		{Code: "org.user.view", Module: "org", GroupLabel: "Office: User", Label: "Lihat User", SortOrder: 10},
		{Code: "org.user.manage", Module: "org", GroupLabel: "Office: User", Label: "Kelola User", SortOrder: 20, OwnerOnlyGrant: true},
		{Code: "org.role.view", Module: "org", GroupLabel: "Office: Role", Label: "Lihat Role", SortOrder: 30},
		{Code: "org.role.manage", Module: "org", GroupLabel: "Office: Role", Label: "Kelola Role", SortOrder: 40, OwnerOnlyGrant: true},
		{Code: "org.company_tax.manage", Module: "org", GroupLabel: "Office: Company", Label: "Kelola Pajak", SortOrder: 50, OwnerOnlyGrant: true},
		{Code: "inventory.item.view", Module: "inventory", GroupLabel: "Inventory: Barang", Label: "Lihat Barang", SortOrder: 60},
	}
}

func setupTestService(t *testing.T) (*role.Service, *memRoleRepo, *memUserRoleRepo, *recordedAudit, string, string) {
	t.Helper()
	now := time.Date(2026, 12, 31, 6, 0, 0, 0, time.UTC)
	companyID := idgen.New()
	actorID := idgen.New()

	rolesRepo := newMemRoleRepo()
	userRolesRepo := newMemUserRoleRepo(rolesRepo)
	permRepo := &memPermRepo{perms: defaultTestPerms()}
	aud := &recordedAudit{}

	ownerCode := domain.BuiltinRoleOwner
	adminCode := domain.BuiltinRoleAdmin
	staffCode := "warehouse_staff"

	ownerRole := domain.NewRole(companyID, &ownerCode, "Owner", nil, &actorID, now)
	adminRole := domain.NewRole(companyID, &adminCode, "Admin", nil, &actorID, now)
	staffRole := domain.NewRole(companyID, &staffCode, "Staf Gudang", nil, &actorID, now)

	rolesRepo.roles[ownerRole.ID] = ownerRole
	rolesRepo.roles[adminRole.ID] = adminRole
	rolesRepo.roles[staffRole.ID] = staffRole
	rolesRepo.rolePerms[adminRole.ID] = []string{"org.user.view", "org.role.view", "inventory.item.view"}
	rolesRepo.rolePerms[staffRole.ID] = []string{"inventory.item.view"}

	svc := role.NewService(role.Deps{
		Tx:          fakeTx{},
		Audit:       aud,
		Roles:       rolesRepo,
		UserRoles:   userRolesRepo,
		Permissions: permRepo,
		Now:         func() time.Time { return now },
	})

	return svc, rolesRepo, userRolesRepo, aud, companyID, actorID
}

func TestBR_CORE_ORG_019_020_021_ListGetCatalogLookup(t *testing.T) {
	svc, rolesRepo, _, _, companyID, _ := setupTestService(t)
	ctx := context.Background()

	// List returns owner with catalog size (6) and other roles with their permission counts.
	list, total, err := svc.List(ctx, companyID, domain.RoleFilter{}, domain.ListParams{Page: 1, PerPage: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(3), total)

	byName := make(map[string]role.Summary)
	for _, item := range list {
		byName[item.Name] = item
	}
	assert.Equal(t, 6, byName["Owner"].PermissionCount)
	assert.Equal(t, 3, byName["Admin"].PermissionCount)
	assert.Equal(t, 1, byName["Staf Gudang"].PermissionCount)

	// Get owner detail: has all catalog permissions, editable all false.
	ownerRole, err := rolesRepo.GetByCode(ctx, companyID, domain.BuiltinRoleOwner)
	require.NoError(t, err)
	ownerDetail, err := svc.Get(ctx, companyID, ownerRole.ID, true)
	require.NoError(t, err)
	assert.Len(t, ownerDetail.PermissionCodes, 6)
	assert.False(t, ownerDetail.Editable.Name)
	assert.False(t, ownerDetail.Editable.Permissions)
	assert.False(t, ownerDetail.Editable.Status)

	// Get other built-in role: editable.permissions is true for Owner, false for Admin.
	staffRole, err := rolesRepo.GetByCode(ctx, companyID, "warehouse_staff")
	require.NoError(t, err)
	staffForOwner, err := svc.Get(ctx, companyID, staffRole.ID, true)
	require.NoError(t, err)
	assert.True(t, staffForOwner.Editable.Permissions)

	staffForAdmin, err := svc.Get(ctx, companyID, staffRole.ID, false)
	require.NoError(t, err)
	assert.False(t, staffForAdmin.Editable.Permissions)

	// Permission catalog grouped by group_label in sort_order with owner_only_grant.
	groups, err := svc.ListPermissions(ctx)
	require.NoError(t, err)
	require.Len(t, groups, 4)
	assert.Equal(t, "Office: User", groups[0].Group)
	assert.True(t, groups[0].Permissions[1].OwnerOnlyGrant)

	// Lookup returns active roles.
	lookup, lTotal, err := svc.Lookup(ctx, companyID, "Gudang", domain.ListParams{Page: 1, PerPage: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(1), lTotal)
	assert.Equal(t, "Staf Gudang", lookup[0].Name)
}

func TestBR_CORE_ORG_022_BuiltinRoleProtections(t *testing.T) {
	svc, rolesRepo, _, _, companyID, actorID := setupTestService(t)
	ctx := context.Background()

	ownerRole, _ := rolesRepo.GetByCode(ctx, companyID, domain.BuiltinRoleOwner)
	adminRole, _ := rolesRepo.GetByCode(ctx, companyID, domain.BuiltinRoleAdmin)
	staffRole, _ := rolesRepo.GetByCode(ctx, companyID, "warehouse_staff")

	// Built-in role name/description cannot be changed.
	_, err := svc.Update(ctx, companyID, actorID, true, staffRole.ID, role.UpdateInput{
		Name:            "Renamed",
		PermissionCodes: []string{"inventory.item.view"},
		Version:         staffRole.Version,
	})
	assert.ErrorIs(t, err, domain.ErrBuiltinRoleProtected)

	// Owner & Admin permissions cannot be changed even by Owner.
	_, err = svc.Update(ctx, companyID, actorID, true, ownerRole.ID, role.UpdateInput{
		Name:            ownerRole.Name,
		PermissionCodes: []string{"inventory.item.view"},
		Version:         ownerRole.Version,
	})
	assert.ErrorIs(t, err, domain.ErrBuiltinRoleProtected)

	_, err = svc.Update(ctx, companyID, actorID, true, adminRole.ID, role.UpdateInput{
		Name:            adminRole.Name,
		PermissionCodes: []string{"inventory.item.view"},
		Version:         adminRole.Version,
	})
	assert.ErrorIs(t, err, domain.ErrBuiltinRoleProtected)

	// Other built-in role permissions: Admin rejected (OWNER_ONLY), Owner allowed.
	_, err = svc.Update(ctx, companyID, actorID, false, staffRole.ID, role.UpdateInput{
		Name:            staffRole.Name,
		PermissionCodes: []string{"inventory.item.view", "org.user.view"},
		Version:         staffRole.Version,
	})
	assert.ErrorIs(t, err, domain.ErrOwnerOnly)

	updated, err := svc.Update(ctx, companyID, actorID, true, staffRole.ID, role.UpdateInput{
		Name:            staffRole.Name,
		PermissionCodes: []string{"inventory.item.view", "org.user.view"},
		Version:         staffRole.Version,
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"inventory.item.view", "org.user.view"}, updated.PermissionCodes)

	// Built-in role cannot be deactivated.
	_, err = svc.Deactivate(ctx, companyID, actorID, true, staffRole.ID)
	assert.ErrorIs(t, err, domain.ErrBuiltinRoleProtected)
}

func TestBR_CORE_ORG_023_CustomRoleLifecycle(t *testing.T) {
	svc, _, userRolesRepo, aud, companyID, actorID := setupTestService(t)
	ctx := context.Background()

	// Unknown permission code -> validation error.
	_, err := svc.Create(ctx, companyID, actorID, false, role.CreateInput{
		Name:            "Kasir",
		PermissionCodes: []string{"unknown.perm.code"},
	})
	var fieldErrs validator.FieldErrors
	require.ErrorAs(t, err, &fieldErrs)
	assert.Contains(t, fieldErrs, "permission_codes")

	// Create trims name and records audit.
	created, err := svc.Create(ctx, companyID, actorID, false, role.CreateInput{
		Name:            "  Kasir  ",
		PermissionCodes: []string{"inventory.item.view"},
	})
	require.NoError(t, err)
	assert.Equal(t, "Kasir", created.Name)
	assert.Equal(t, 1, created.Version)
	require.Len(t, aud.entries, 1)
	assert.Equal(t, "org.role.create", aud.entries[0].Action)

	// Duplicate name (case-insensitive) -> ErrRoleNameTaken.
	_, err = svc.Create(ctx, companyID, actorID, false, role.CreateInput{
		Name:            "kasir",
		PermissionCodes: []string{"inventory.item.view"},
	})
	assert.ErrorIs(t, err, domain.ErrRoleNameTaken)

	// Stale version on update -> ErrConflictStale.
	_, err = svc.Update(ctx, companyID, actorID, false, created.ID, role.UpdateInput{
		Name:            "Kasir 2",
		PermissionCodes: []string{"inventory.item.view"},
		Version:         99,
	})
	assert.ErrorIs(t, err, domain.ErrConflictStale)

	// Deactivate fails when held by active user.
	activeUser := domain.NewUser(companyID, "Budi", "budi", nil, false, &actorID, time.Now().UTC())
	userRolesRepo.users[activeUser.ID] = activeUser
	userRolesRepo.userRoles[activeUser.ID] = []string{created.ID}

	_, err = svc.Deactivate(ctx, companyID, actorID, false, created.ID)
	assert.ErrorIs(t, err, domain.ErrRoleInUse)

	// Deactivate succeeds when user becomes inactive.
	activeUser.Status = domain.UserStatusInactive
	userRolesRepo.users[activeUser.ID] = activeUser

	deactivated, err := svc.Deactivate(ctx, companyID, actorID, false, created.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleStatusInactive, deactivated.Status)
	require.Len(t, aud.entries, 2)
	assert.Equal(t, "org.role.deactivate", aud.entries[1].Action)
	assertAuditSnapshot(t, aud.entries[1].Before, "Kasir", domain.RoleStatusActive, []string{"inventory.item.view"})
	assertAuditSnapshot(t, aud.entries[1].After, "Kasir", domain.RoleStatusInactive, []string{"inventory.item.view"})

	// Activate succeeds.
	activated, err := svc.Activate(ctx, companyID, actorID, false, created.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleStatusActive, activated.Status)
	require.Len(t, aud.entries, 3)
	assert.Equal(t, "org.role.activate", aud.entries[2].Action)
	assertAuditSnapshot(t, aud.entries[2].Before, "Kasir", domain.RoleStatusInactive, []string{"inventory.item.view"})
	assertAuditSnapshot(t, aud.entries[2].After, "Kasir", domain.RoleStatusActive, []string{"inventory.item.view"})

	// Update records Before/After with permission_codes.
	updated, err := svc.Update(ctx, companyID, actorID, false, created.ID, role.UpdateInput{
		Name:            "Kasir Senior",
		PermissionCodes: []string{"inventory.item.view", "org.user.view"},
		Version:         activated.Version,
	})
	require.NoError(t, err)
	assert.Equal(t, "Kasir Senior", updated.Name)
	require.Len(t, aud.entries, 4)
	assert.Equal(t, "org.role.update", aud.entries[3].Action)
	assertAuditSnapshot(t, aud.entries[3].Before, "Kasir", domain.RoleStatusActive, []string{"inventory.item.view"})
	assertAuditSnapshot(t, aud.entries[3].After, "Kasir Senior", domain.RoleStatusActive, []string{"inventory.item.view", "org.user.view"})
}

func assertAuditSnapshot(t *testing.T, v any, wantName, wantStatus string, wantPerms []string) {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	var snap struct {
		Name            string   `json:"name"`
		Status          string   `json:"status"`
		PermissionCodes []string `json:"permission_codes"`
	}
	require.NoError(t, json.Unmarshal(raw, &snap))
	assert.Equal(t, wantName, snap.Name)
	assert.Equal(t, wantStatus, snap.Status)
	assert.Equal(t, wantPerms, snap.PermissionCodes)
}

type spyInvalidator struct {
	companyCalls []string
}

func (s *spyInvalidator) InvalidateUser(string, string) {}
func (s *spyInvalidator) InvalidateCompany(companyID string) {
	s.companyCalls = append(s.companyCalls, companyID)
}

func TestDeactivateActivate_InvalidatesCompanyOnChangeOnly(t *testing.T) {
	now := time.Date(2026, 12, 31, 6, 0, 0, 0, time.UTC)
	companyID := idgen.New()
	actorID := idgen.New()
	rolesRepo := newMemRoleRepo()
	userRolesRepo := newMemUserRoleRepo(rolesRepo)
	permRepo := &memPermRepo{perms: defaultTestPerms()}
	inv := &spyInvalidator{}

	custom := domain.NewRole(companyID, nil, "Barista", nil, &actorID, now)
	rolesRepo.roles[custom.ID] = custom
	rolesRepo.rolePerms[custom.ID] = []string{"inventory.item.view"}

	svc := role.NewService(role.Deps{
		Tx:          fakeTx{},
		Audit:       &recordedAudit{},
		Roles:       rolesRepo,
		UserRoles:   userRolesRepo,
		Permissions: permRepo,
		Invalidator: inv,
		Now:         func() time.Time { return now },
	})

	ctx := context.Background()
	_, err := svc.Deactivate(ctx, companyID, actorID, false, custom.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{companyID}, inv.companyCalls)

	// Idempotent deactivate (already inactive) must not invalidate again.
	_, err = svc.Deactivate(ctx, companyID, actorID, false, custom.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{companyID}, inv.companyCalls)

	_, err = svc.Activate(ctx, companyID, actorID, false, custom.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{companyID, companyID}, inv.companyCalls)

	// Idempotent activate (already active) must not invalidate again.
	_, err = svc.Activate(ctx, companyID, actorID, false, custom.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{companyID, companyID}, inv.companyCalls)
}

func TestBR_CORE_ORG_024_OwnerOnlyGrants(t *testing.T) {
	svc, _, _, _, companyID, actorID := setupTestService(t)
	ctx := context.Background()

	ownerOnlyCodes := []string{"org.user.manage", "org.role.manage", "org.company_tax.manage"}

	// Admin cannot create a role with any owner_only_grant code.
	for _, code := range ownerOnlyCodes {
		_, err := svc.Create(ctx, companyID, actorID, false, role.CreateInput{
			Name:            "Test " + code,
			PermissionCodes: []string{code},
		})
		assert.ErrorIs(t, err, domain.ErrOwnerOnly, "admin should not create role with %s", code)
	}

	// Owner creates a custom role holding all three owner_only_grant codes + inventory.item.view.
	created, err := svc.Create(ctx, companyID, actorID, true, role.CreateInput{
		Name:            "Supervisor",
		PermissionCodes: []string{"org.user.manage", "org.role.manage", "org.company_tax.manage", "inventory.item.view"},
	})
	require.NoError(t, err)

	// Admin CANNOT remove any owner_only_grant code.
	_, err = svc.Update(ctx, companyID, actorID, false, created.ID, role.UpdateInput{
		Name:            "Supervisor",
		PermissionCodes: []string{"org.user.manage", "org.role.manage", "inventory.item.view"},
		Version:         created.Version,
	})
	assert.ErrorIs(t, err, domain.ErrOwnerOnly)

	// Admin CAN edit name and other non-owner_only_grant permissions while keeping the owner_only_grant codes unchanged.
	updated, err := svc.Update(ctx, companyID, actorID, false, created.ID, role.UpdateInput{
		Name:            "Supervisor Outlet",
		PermissionCodes: []string{"org.user.manage", "org.role.manage", "org.company_tax.manage", "org.user.view"},
		Version:         created.Version,
	})
	require.NoError(t, err)
	assert.Equal(t, "Supervisor Outlet", updated.Name)
	assert.Contains(t, updated.PermissionCodes, "org.user.view")
	assert.Contains(t, updated.PermissionCodes, "org.company_tax.manage")

	// Admin CANNOT add any owner_only_grant code to a custom role that does not have it.
	plainRole, err := svc.Create(ctx, companyID, actorID, false, role.CreateInput{
		Name:            "Kasir Biasa",
		PermissionCodes: []string{"inventory.item.view"},
	})
	require.NoError(t, err)

	for _, code := range ownerOnlyCodes {
		_, err = svc.Update(ctx, companyID, actorID, false, plainRole.ID, role.UpdateInput{
			Name:            "Kasir Biasa",
			PermissionCodes: []string{"inventory.item.view", code},
			Version:         plainRole.Version,
		})
		assert.ErrorIs(t, err, domain.ErrOwnerOnly, "admin should not add %s on update", code)
	}

	// Owner CAN add all owner_only_grant codes on update.
	elevated, err := svc.Update(ctx, companyID, actorID, true, plainRole.ID, role.UpdateInput{
		Name:            "Kasir Biasa",
		PermissionCodes: []string{"inventory.item.view", "org.user.manage", "org.role.manage", "org.company_tax.manage"},
		Version:         plainRole.Version,
	})
	require.NoError(t, err)
	for _, code := range ownerOnlyCodes {
		assert.Contains(t, elevated.PermissionCodes, code)
	}
}

func TestBR_CORE_ORG_025_PermissionChangeReachesHoldersAfterInvalidation(t *testing.T) {
	now := time.Date(2026, 12, 31, 6, 0, 0, 0, time.UTC)
	companyID := idgen.New()
	actorID := idgen.New()
	holderID := idgen.New()
	sessionID := idgen.New()

	rolesRepo := newMemRoleRepo()
	userRolesRepo := newMemUserRoleRepo(rolesRepo)
	permRepo := &memPermRepo{perms: defaultTestPerms()}
	cache := access.NewCache(5 * time.Minute)

	customRole := domain.NewRole(companyID, nil, "Gudang", nil, &actorID, now)
	rolesRepo.roles[customRole.ID] = customRole
	rolesRepo.rolePerms[customRole.ID] = []string{"inventory.item.view"}

	holder := domain.NewUser(companyID, "Andi", "andi", nil, false, &actorID, now)
	holder.ID = holderID
	userRolesRepo.users[holderID] = holder
	userRolesRepo.userRoles[holderID] = []string{customRole.ID}

	sess := domain.Session{
		ID:         sessionID,
		CompanyID:  companyID,
		UserID:     holderID,
		ExpiresAt:  now.Add(24 * time.Hour),
		LastUsedAt: now,
	}

	resolver := access.NewResolver(access.Deps{
		Sessions:       &memSessionRepo{sessions: map[string]domain.Session{sessionID: sess}},
		Users:          &memUserRepo{users: map[string]domain.User{holderID: holder}},
		Roles:          rolesRepo,
		UserRoles:      userRolesRepo,
		Cache:          cache,
		SessionIdleTTL: 24 * time.Hour,
		Now:            func() time.Time { return now },
	})

	svc := role.NewService(role.Deps{
		Tx:          fakeTx{},
		Audit:       &recordedAudit{},
		Roles:       rolesRepo,
		UserRoles:   userRolesRepo,
		Permissions: permRepo,
		Invalidator: cache,
		Now:         func() time.Time { return now },
	})

	sub := middleware.Subject{UserID: holderID, CompanyID: companyID, SessionID: sessionID}
	accBefore, err := resolver.Resolve(context.Background(), sub)
	require.NoError(t, err)
	assert.True(t, accBefore.Has("inventory.item.view"))
	assert.False(t, accBefore.Has("org.user.view"))

	// Update role permissions; holder is NOT edited directly.
	_, err = svc.Update(context.Background(), companyID, actorID, false, customRole.ID, role.UpdateInput{
		Name:            customRole.Name,
		PermissionCodes: []string{"inventory.item.view", "org.user.view"},
		Version:         customRole.Version,
	})
	require.NoError(t, err)

	accAfter, err := resolver.Resolve(context.Background(), sub)
	require.NoError(t, err)
	assert.True(t, accAfter.Has("inventory.item.view"))
	assert.True(t, accAfter.Has("org.user.view"))
}
