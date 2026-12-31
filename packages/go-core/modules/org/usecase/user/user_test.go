package user_test

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/user"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/password"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/outbox"
)

type memTx struct{ mu sync.Mutex }

func (t *memTx) Execute(ctx context.Context, fn func(context.Context) error) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return fn(ctx)
}

type memAudit struct {
	entries []audit.Entry
}

func (a *memAudit) Record(ctx context.Context, e audit.Entry) error {
	if contextutil.CompanyID(ctx) == "" {
		return audit.ErrNoCompany
	}
	a.entries = append(a.entries, e)
	return nil
}

type memOutbox struct {
	events []outbox.Event
}

func (o *memOutbox) Publish(_ context.Context, e ...outbox.Event) error {
	o.events = append(o.events, e...)
	return nil
}

type spyInvalidator struct {
	users []string
}

func (s *spyInvalidator) InvalidateUser(_, userID string) {
	s.users = append(s.users, userID)
}

func (s *spyInvalidator) InvalidateCompany(string) {}

type memUserRepo struct {
	users map[string]domain.User
}

func (r *memUserRepo) GetByID(_ context.Context, companyID, id string) (domain.User, error) {
	u, ok := r.users[id]
	if !ok || u.CompanyID != companyID {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (r *memUserRepo) GetByIDs(context.Context, string, []string) ([]domain.User, error) {
	return nil, nil
}

func (r *memUserRepo) GetByUsername(_ context.Context, companyID, username string) (domain.User, error) {
	for _, u := range r.users {
		if u.CompanyID == companyID && u.Username == domain.NormalizeUsername(username) {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (r *memUserRepo) GetByEmail(_ context.Context, companyID, email string) (domain.User, error) {
	for _, u := range r.users {
		if u.CompanyID == companyID && u.Email != nil && *u.Email == domain.NormalizeEmail(email) {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (r *memUserRepo) List(_ context.Context, companyID string, filter domain.UserFilter, params domain.ListParams) ([]domain.User, int64, error) {
	var all []domain.User
	for _, u := range r.users {
		if u.CompanyID != companyID {
			continue
		}
		if filter.Status != "" && u.Status != filter.Status {
			continue
		}
		if filter.Search != "" {
			q := domain.NormalizeIdentifier(filter.Search)
			nameMatch := strings.Contains(strings.ToLower(u.Name), q)
			if filter.NameOnly {
				if !nameMatch {
					continue
				}
			} else {
				emailMatch := u.Email != nil && strings.Contains(*u.Email, q)
				if !nameMatch && !strings.Contains(u.Username, q) && !emailMatch {
					continue
				}
			}
		}
		all = append(all, u)
	}
	total := int64(len(all))
	start := params.Offset()
	if start >= len(all) {
		return []domain.User{}, total, nil
	}
	end := start + params.PerPage
	if params.PerPage <= 0 || end > len(all) {
		end = len(all)
	}
	return all[start:end], total, nil
}

func (r *memUserRepo) Create(_ context.Context, u domain.User) error {
	for _, existing := range r.users {
		if existing.CompanyID != u.CompanyID {
			continue
		}
		if existing.Username == u.Username {
			return domain.ErrUsernameTaken
		}
		if u.Email != nil && existing.Email != nil && *existing.Email == *u.Email {
			return domain.ErrEmailTaken
		}
	}
	r.users[u.ID] = u
	return nil
}

func (r *memUserRepo) Update(_ context.Context, u domain.User) error {
	cur, ok := r.users[u.ID]
	if !ok || cur.CompanyID != u.CompanyID {
		return domain.ErrUserNotFound
	}
	if cur.Version != u.Version {
		return domain.ErrConflictStale
	}
	for _, existing := range r.users {
		if existing.CompanyID != u.CompanyID || existing.ID == u.ID {
			continue
		}
		if existing.Username == u.Username {
			return domain.ErrUsernameTaken
		}
		if u.Email != nil && existing.Email != nil && *existing.Email == *u.Email {
			return domain.ErrEmailTaken
		}
	}
	u.Version++
	r.users[u.ID] = u
	return nil
}

func (r *memUserRepo) UpdateLastLogin(context.Context, string, string, time.Time) error {
	return nil
}

type memIdentityRepo struct {
	byUser map[string]domain.UserIdentity
}

func (r *memIdentityRepo) GetByUserAndProvider(_ context.Context, companyID, userID, provider string) (domain.UserIdentity, error) {
	idn, ok := r.byUser[userID]
	if !ok || idn.CompanyID != companyID || idn.Provider != provider {
		return domain.UserIdentity{}, domain.ErrIdentityNotFound
	}
	return idn, nil
}

func (r *memIdentityRepo) GetByProviderSubject(context.Context, string, string) (domain.UserIdentity, error) {
	return domain.UserIdentity{}, domain.ErrIdentityNotFound
}

func (r *memIdentityRepo) Create(_ context.Context, idn domain.UserIdentity) error {
	r.byUser[idn.UserID] = idn
	return nil
}

func (r *memIdentityRepo) Update(_ context.Context, idn domain.UserIdentity) error {
	r.byUser[idn.UserID] = idn
	return nil
}

type memRoleRepo struct {
	roles map[string]domain.Role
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
func (r *memRoleRepo) List(context.Context, string, domain.RoleFilter, domain.ListParams) ([]domain.Role, int64, error) {
	return nil, 0, nil
}
func (r *memRoleRepo) Create(context.Context, domain.Role) error                { return nil }
func (r *memRoleRepo) Update(context.Context, domain.Role) error                { return nil }
func (r *memRoleRepo) GetPermissions(context.Context, string) ([]string, error) { return nil, nil }
func (r *memRoleRepo) GetPermissionsByRoleIDs(context.Context, []string) ([]string, error) {
	return nil, nil
}
func (r *memRoleRepo) ReplacePermissions(context.Context, string, []string) error { return nil }
func (r *memRoleRepo) CountPermissionsByRoleIDs(context.Context, []string) (map[string]int, error) {
	return map[string]int{}, nil
}
func (r *memRoleRepo) ListBuiltinRoles(context.Context) ([]domain.BuiltinRole, error) {
	return nil, nil
}
func (r *memRoleRepo) GetBuiltinRolePermissions(context.Context, string) ([]string, error) {
	return nil, nil
}

type memUserRoleRepo struct {
	roles        *memRoleRepo
	users        *memUserRepo
	byUser       map[string][]string
	listByUsersN int
}

func (r *memUserRoleRepo) ListByUser(_ context.Context, _ string, userID string) ([]domain.Role, error) {
	var out []domain.Role
	for _, rid := range r.byUser[userID] {
		if rl, ok := r.roles.roles[rid]; ok {
			out = append(out, rl)
		}
	}
	return out, nil
}

func (r *memUserRoleRepo) ListActiveBySubject(ctx context.Context, companyID, userID, _ string) ([]domain.Role, error) {
	return r.ListByUser(ctx, companyID, userID)
}

func (r *memUserRoleRepo) ListByUsers(_ context.Context, _ string, userIDs []string) (map[string][]domain.Role, error) {
	r.listByUsersN++
	out := make(map[string][]domain.Role, len(userIDs))
	for _, uid := range userIDs {
		for _, rid := range r.byUser[uid] {
			if rl, ok := r.roles.roles[rid]; ok {
				out[uid] = append(out[uid], rl)
			}
		}
	}
	return out, nil
}

func (r *memUserRoleRepo) ListUsersByRole(context.Context, string, string, domain.ListParams) ([]domain.User, int64, error) {
	return nil, 0, nil
}

func (r *memUserRoleRepo) ReplaceUserRoles(_ context.Context, _, userID string, roleIDs []string, _ *string, _ time.Time) error {
	r.byUser[userID] = append([]string(nil), roleIDs...)
	return nil
}

func (r *memUserRoleRepo) CountUsersByRoleIDs(context.Context, string, []string) (map[string]int, error) {
	return map[string]int{}, nil
}

func (r *memUserRoleRepo) CountActiveUsersByRole(context.Context, string, string) (int64, error) {
	return 0, nil
}

func (r *memUserRoleRepo) CountActiveOwners(_ context.Context, companyID string) (int64, error) {
	var count int64
	for uid, roleIDs := range r.byUser {
		u, ok := r.users.users[uid]
		if !ok || u.CompanyID != companyID || u.Status != domain.UserStatusActive {
			continue
		}
		for _, rid := range roleIDs {
			if rl, ok := r.roles.roles[rid]; ok && rl.Code != nil && *rl.Code == domain.BuiltinRoleOwner {
				count++
				break
			}
		}
	}
	return count, nil
}

type memSessionRepo struct {
	sessions map[string]domain.Session
}

func (r *memSessionRepo) GetByID(_ context.Context, companyID, id string) (domain.Session, error) {
	s, ok := r.sessions[id]
	if !ok || s.CompanyID != companyID {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return s, nil
}
func (r *memSessionRepo) GetByIDForUpdate(_ context.Context, id string) (domain.Session, error) {
	s, ok := r.sessions[id]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return s, nil
}
func (r *memSessionRepo) ListActiveByUser(_ context.Context, companyID, userID string, now time.Time, idleTTL time.Duration) ([]domain.Session, error) {
	var out []domain.Session
	for _, s := range r.sessions {
		if s.CompanyID == companyID && s.UserID == userID && s.IsActive(now, idleTTL) {
			out = append(out, s)
		}
	}
	return out, nil
}
func (r *memSessionRepo) Create(_ context.Context, s domain.Session) error {
	r.sessions[s.ID] = s
	return nil
}
func (r *memSessionRepo) Update(_ context.Context, s domain.Session) error {
	r.sessions[s.ID] = s
	return nil
}
func (r *memSessionRepo) RevokeByUser(_ context.Context, companyID, userID, reason string, at time.Time, exceptSessionID string) error {
	for id, s := range r.sessions {
		if s.CompanyID == companyID && s.UserID == userID && s.RevokedAt == nil && id != exceptSessionID {
			s.RevokedAt = &at
			s.RevokedReason = &reason
			r.sessions[id] = s
		}
	}
	return nil
}

type userTestEnv struct {
	companyID  string
	now        time.Time
	ownerRole  domain.Role
	adminRole  domain.Role
	staffRole  domain.Role
	inactRole  domain.Role
	ownerUser  domain.User
	adminUser  domain.User
	users      *memUserRepo
	idns       *memIdentityRepo
	roles      *memRoleRepo
	userRoles  *memUserRoleRepo
	sessions   *memSessionRepo
	audit      *memAudit
	outbox     *memOutbox
	inv        *spyInvalidator
	tx         *memTx
	listUC     *user.ListUsecase
	getUC      *user.GetUsecase
	createUC   *user.CreateUsecase
	updateUC   *user.UpdateUsecase
	deactUC    *user.DeactivateUsecase
	actUC      *user.ActivateUsecase
	resetUC    *user.ResetPasswordUsecase
}

func newUserTestEnv() *userTestEnv {
	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	companyID := idgen.New()
	ownerCode := domain.BuiltinRoleOwner
	adminCode := domain.BuiltinRoleAdmin
	staffCode := "warehouse_staff"

	ownerRole := domain.NewRole(companyID, &ownerCode, "Owner", nil, nil, now)
	adminRole := domain.NewRole(companyID, &adminCode, "Admin", nil, nil, now)
	staffRole := domain.NewRole(companyID, &staffCode, "Staf Gudang", nil, nil, now)
	inactRole := domain.NewRole(companyID, nil, "Nonaktif", nil, nil, now)
	inactRole.Status = domain.RoleStatusInactive

	roles := &memRoleRepo{roles: map[string]domain.Role{
		ownerRole.ID: ownerRole,
		adminRole.ID: adminRole,
		staffRole.ID: staffRole,
		inactRole.ID: inactRole,
	}}
	users := &memUserRepo{users: map[string]domain.User{}}
	idns := &memIdentityRepo{byUser: map[string]domain.UserIdentity{}}
	userRoles := &memUserRoleRepo{roles: roles, users: users, byUser: map[string][]string{}}
	sessions := &memSessionRepo{sessions: map[string]domain.Session{}}
	aud := &memAudit{}
	obx := &memOutbox{}
	inv := &spyInvalidator{}
	tx := &memTx{}

	ownerUser := domain.NewUser(companyID, "Owner Satu", "owner1", nil, false, nil, now)
	adminUser := domain.NewUser(companyID, "Admin Satu", "admin1", nil, false, nil, now)
	users.users[ownerUser.ID] = ownerUser
	users.users[adminUser.ID] = adminUser
	userRoles.byUser[ownerUser.ID] = []string{ownerRole.ID}
	userRoles.byUser[adminUser.ID] = []string{adminRole.ID}

	return &userTestEnv{
		companyID: companyID,
		now:       now,
		ownerRole: ownerRole,
		adminRole: adminRole,
		staffRole: staffRole,
		inactRole: inactRole,
		ownerUser: ownerUser,
		adminUser: adminUser,
		users:     users,
		idns:      idns,
		roles:     roles,
		userRoles: userRoles,
		sessions:  sessions,
		audit:     aud,
		outbox:    obx,
		inv:       inv,
		tx:        tx,
		listUC:    user.NewListUsecase(user.ListDeps{Users: users, UserRoles: userRoles}),
		getUC:     user.NewGetUsecase(user.GetDeps{Users: users, UserRoles: userRoles, Sessions: sessions, SessionIdleTTL: 24 * time.Hour, Now: func() time.Time { return now }}),
		createUC:  user.NewCreateUsecase(user.CreateDeps{Tx: tx, Audit: aud, Users: users, Identities: idns, Roles: roles, UserRoles: userRoles, Now: func() time.Time { return now }}),
		updateUC:  user.NewUpdateUsecase(user.UpdateDeps{Tx: tx, Audit: aud, Users: users, Roles: roles, UserRoles: userRoles, Sessions: sessions, Invalidator: inv, SessionIdleTTL: 24 * time.Hour, Now: func() time.Time { return now }}),
		deactUC:   user.NewDeactivateUsecase(user.DeactivateDeps{Tx: tx, Audit: aud, Outbox: obx, Users: users, Roles: roles, UserRoles: userRoles, Sessions: sessions, Invalidator: inv, Now: func() time.Time { return now }}),
		actUC:     user.NewActivateUsecase(user.ActivateDeps{Tx: tx, Audit: aud, Users: users, Roles: roles, UserRoles: userRoles, Sessions: sessions, Invalidator: inv, SessionIdleTTL: 24 * time.Hour, Now: func() time.Time { return now }}),
		resetUC:   user.NewResetPasswordUsecase(user.ResetPasswordDeps{Tx: tx, Audit: aud, Users: users, Identities: idns, Roles: roles, UserRoles: userRoles, Sessions: sessions, Invalidator: inv, Now: func() time.Time { return now }}),
	}
}

func TestBR_CORE_ORG_010_CompanyScopedQueries(t *testing.T) {
	t.Parallel()
	env := newUserTestEnv()
	otherCompanyID := idgen.New()

	items, total, err := env.listUC.List(context.Background(), otherCompanyID, domain.UserFilter{}, domain.ListParams{Page: 1, PerPage: 10})
	require.NoError(t, err)
	assert.Zero(t, total)
	assert.Empty(t, items)

	lookup, lTotal, err := env.listUC.Lookup(context.Background(), otherCompanyID, "", domain.ListParams{Page: 1, PerPage: 10})
	require.NoError(t, err)
	assert.Zero(t, lTotal)
	assert.Empty(t, lookup)

	_, err = env.getUC.Get(context.Background(), otherCompanyID, env.ownerUser.ID)
	assert.ErrorIs(t, err, domain.ErrUserNotFound)

	_, err = env.updateUC.Update(context.Background(), otherCompanyID, env.adminUser.ID, true, env.ownerUser.ID, user.UpdateInput{
		Name:     "Cross Company",
		Username: "owner1",
		RoleIDs:  []string{env.ownerRole.ID},
		Version:  1,
	})
	assert.ErrorIs(t, err, domain.ErrUserNotFound)

	_, err = env.deactUC.Deactivate(context.Background(), otherCompanyID, env.adminUser.ID, true, env.ownerUser.ID)
	assert.ErrorIs(t, err, domain.ErrUserNotFound)

	_, err = env.actUC.Activate(context.Background(), otherCompanyID, env.adminUser.ID, true, env.ownerUser.ID)
	assert.ErrorIs(t, err, domain.ErrUserNotFound)

	_, err = env.resetUC.ResetPassword(context.Background(), otherCompanyID, env.adminUser.ID, true, env.ownerUser.ID)
	assert.ErrorIs(t, err, domain.ErrUserNotFound)
}

func TestBR_CORE_ORG_011_013_CreateAndResetPassword(t *testing.T) {
	t.Parallel()
	env := newUserTestEnv()
	email := "  Budi@Example.ID "

	res, err := env.createUC.Create(context.Background(), env.companyID, env.adminUser.ID, false, user.CreateInput{
		Name:     "Budi Staff",
		Username: " Budi.Staff ",
		Email:    &email,
		RoleIDs:  []string{env.staffRole.ID},
	})
	require.NoError(t, err)
	assert.Equal(t, "budi.staff", res.Detail.User.Username)
	require.NotNil(t, res.Detail.User.Email)
	assert.Equal(t, "budi@example.id", *res.Detail.User.Email)
	assert.True(t, res.Detail.User.MustChangePassword)
	assert.Equal(t, domain.UserStatusActive, res.Detail.User.Status)

	// BR-CORE-ORG-013: 12 chars, no ambiguous 0 O l 1 I, valid bcrypt hash
	assert.Len(t, res.TemporaryPassword, 12)
	assert.False(t, strings.ContainsAny(res.TemporaryPassword, "0Ol1I"))
	idn := env.idns.byUser[res.Detail.User.ID]
	require.NotNil(t, idn.PasswordHash)
	assert.NoError(t, password.Compare(*idn.PasswordHash, res.TemporaryPassword))

	// BR-CORE-ORG-011: duplicate username or email
	_, err = env.createUC.Create(context.Background(), env.companyID, env.adminUser.ID, false, user.CreateInput{
		Name:     "Dup",
		Username: "budi.staff",
		RoleIDs:  []string{env.staffRole.ID},
	})
	assert.ErrorIs(t, err, domain.ErrUsernameTaken)

	dupEmail := "budi@example.id"
	_, err = env.createUC.Create(context.Background(), env.companyID, env.adminUser.ID, false, user.CreateInput{
		Name:     "Dup Email",
		Username: "budi.staff2",
		Email:    &dupEmail,
		RoleIDs:  []string{env.staffRole.ID},
	})
	assert.ErrorIs(t, err, domain.ErrEmailTaken)

	// Inactive or unknown role is rejected
	_, err = env.createUC.Create(context.Background(), env.companyID, env.adminUser.ID, false, user.CreateInput{
		Name:     "Bad Role",
		Username: "bad.role",
		RoleIDs:  []string{env.inactRole.ID},
	})
	assert.ErrorIs(t, err, user.ErrInvalidRoles)

	// Reset password sets must_change_password and revokes sessions
	s := domain.NewSession(env.companyID, res.Detail.User.ID, "h", nil, nil, env.now, env.now.Add(time.Hour))
	env.sessions.sessions[s.ID] = s
	newTemp, err := env.resetUC.ResetPassword(context.Background(), env.companyID, env.adminUser.ID, false, res.Detail.User.ID)
	require.NoError(t, err)
	assert.Len(t, newTemp, 12)
	assert.NotNil(t, env.sessions.sessions[s.ID].RevokedAt)
	assert.Equal(t, domain.RevokeReasonPasswordReset, *env.sessions.sessions[s.ID].RevokedReason)
}

func TestBR_CORE_ORG_006_UpdateRevokesSessionsOnIdentifierChange(t *testing.T) {
	t.Parallel()
	env := newUserTestEnv()

	res, err := env.createUC.Create(context.Background(), env.companyID, env.adminUser.ID, false, user.CreateInput{
		Name:     "Staff A",
		Username: "staffa",
		RoleIDs:  []string{env.staffRole.ID},
	})
	require.NoError(t, err)

	s := domain.NewSession(env.companyID, res.Detail.User.ID, "h", nil, nil, env.now, env.now.Add(time.Hour))
	env.sessions.sessions[s.ID] = s

	updated, err := env.updateUC.Update(context.Background(), env.companyID, env.adminUser.ID, false, res.Detail.User.ID, user.UpdateInput{
		Name:     "Staff A Updated",
		Username: "staffa.new",
		RoleIDs:  []string{env.staffRole.ID},
		Version:  1,
	})
	require.NoError(t, err)
	assert.Equal(t, 2, updated.User.Version)
	assert.NotNil(t, env.sessions.sessions[s.ID].RevokedAt)
	assert.Equal(t, domain.RevokeReasonIdentifierChanged, *env.sessions.sessions[s.ID].RevokedReason)

	// Stale version conflict
	_, err = env.updateUC.Update(context.Background(), env.companyID, env.adminUser.ID, false, res.Detail.User.ID, user.UpdateInput{
		Name:     "Stale",
		Username: "staffa.new",
		RoleIDs:  []string{env.staffRole.ID},
		Version:  1,
	})
	assert.ErrorIs(t, err, domain.ErrConflictStale)
}

func TestBR_CORE_ORG_015_016_DeactivateSelfLastOwnerAndOutboxEvent(t *testing.T) {
	t.Parallel()
	env := newUserTestEnv()

	// BR-CORE-ORG-015: cannot deactivate self
	_, err := env.deactUC.Deactivate(context.Background(), env.companyID, env.ownerUser.ID, true, env.ownerUser.ID)
	assert.ErrorIs(t, err, domain.ErrCannotDeactivateSelf)

	// BR-CORE-ORG-016: cannot deactivate or strip role from last active owner
	owner2 := domain.NewUser(env.companyID, "Owner Dua", "owner2", nil, false, nil, env.now)
	env.users.users[owner2.ID] = owner2
	env.userRoles.byUser[owner2.ID] = []string{env.ownerRole.ID}

	// With 2 owners, owner1 can deactivate owner2 -> publishes org.user_deactivated
	s := domain.NewSession(env.companyID, owner2.ID, "h", nil, nil, env.now, env.now.Add(time.Hour))
	env.sessions.sessions[s.ID] = s
	deactRes, err := env.deactUC.Deactivate(context.Background(), env.companyID, env.ownerUser.ID, true, owner2.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.UserStatusInactive, deactRes.User.Status)
	assert.NotNil(t, env.sessions.sessions[s.ID].RevokedAt)
	require.Len(t, env.outbox.events, 1)
	assert.Equal(t, domain.EventUserDeactivated, env.outbox.events[0].Type)

	var payload domain.UserDeactivatedPayload
	require.NoError(t, json.Unmarshal(env.outbox.events[0].Payload, &payload))
	assert.Equal(t, owner2.ID, payload.UserID)
	assert.Equal(t, env.ownerUser.ID, payload.DeactivatedBy)

	// Now owner1 is the last active owner -> removing owner role returns ErrLastOwner
	_, err = env.updateUC.Update(context.Background(), env.companyID, env.ownerUser.ID, true, env.ownerUser.ID, user.UpdateInput{
		Name:     "Owner Satu",
		Username: "owner1",
		RoleIDs:  []string{env.adminRole.ID},
		Version:  1,
	})
	assert.ErrorIs(t, err, domain.ErrLastOwner)

	// Deactivating last active owner by another caller returns ErrLastOwner
	_, err = env.deactUC.Deactivate(context.Background(), env.companyID, env.adminUser.ID, true, env.ownerUser.ID)
	assert.ErrorIs(t, err, domain.ErrLastOwner)
}

func TestBR_CORE_ORG_017_AdminCannotManageOwner(t *testing.T) {
	t.Parallel()
	env := newUserTestEnv()

	// Admin cannot create a user with Owner role
	_, err := env.createUC.Create(context.Background(), env.companyID, env.adminUser.ID, false, user.CreateInput{
		Name:     "New Owner",
		Username: "newowner",
		RoleIDs:  []string{env.ownerRole.ID},
	})
	assert.ErrorIs(t, err, domain.ErrOwnerOnly)

	// Admin cannot update, deactivate, activate, or reset password of an Owner
	_, err = env.updateUC.Update(context.Background(), env.companyID, env.adminUser.ID, false, env.ownerUser.ID, user.UpdateInput{
		Name:     "Hacked",
		Username: "owner1",
		RoleIDs:  []string{env.ownerRole.ID},
		Version:  1,
	})
	assert.ErrorIs(t, err, domain.ErrOwnerOnly)

	_, err = env.deactUC.Deactivate(context.Background(), env.companyID, env.adminUser.ID, false, env.ownerUser.ID)
	assert.ErrorIs(t, err, domain.ErrOwnerOnly)

	_, err = env.actUC.Activate(context.Background(), env.companyID, env.adminUser.ID, false, env.ownerUser.ID)
	assert.ErrorIs(t, err, domain.ErrOwnerOnly)

	_, err = env.resetUC.ResetPassword(context.Background(), env.companyID, env.adminUser.ID, false, env.ownerUser.ID)
	assert.ErrorIs(t, err, domain.ErrOwnerOnly)
}

func TestListAndLookup_BatchRolesAndMinimalFields(t *testing.T) {
	t.Parallel()
	env := newUserTestEnv()

	for i := range 5 {
		u := domain.NewUser(env.companyID, "Staff "+string(rune('A'+i)), "staff"+string(rune('a'+i)), nil, false, nil, env.now)
		env.users.users[u.ID] = u
		env.userRoles.byUser[u.ID] = []string{env.staffRole.ID}
	}

	items, total, err := env.listUC.List(context.Background(), env.companyID, domain.UserFilter{}, domain.ListParams{Page: 1, PerPage: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(7), total)
	assert.Len(t, items, 7)
	assert.Equal(t, 1, env.userRoles.listByUsersN, "roles must be batch-fetched in a single query")

	inactive := domain.NewUser(env.companyID, "Inactive User", "inact", nil, false, nil, env.now)
	inactive.Status = domain.UserStatusInactive
	env.users.users[inactive.ID] = inactive

	lookup, lTotal, err := env.listUC.Lookup(context.Background(), env.companyID, "Inactive", domain.ListParams{Page: 1, PerPage: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(0), lTotal)
	assert.Empty(t, lookup)

	// Lookup searches name only, never username
	lookupByUser, uTotal, err := env.listUC.Lookup(context.Background(), env.companyID, "staffa", domain.ListParams{Page: 1, PerPage: 10})
	require.NoError(t, err)
	assert.Zero(t, uTotal)
	assert.Empty(t, lookupByUser)
}
