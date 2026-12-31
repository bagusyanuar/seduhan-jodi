package setup

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/password"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

type spyTx struct {
	called bool
}

func (s *spyTx) Execute(ctx context.Context, fn func(txCtx context.Context) error) error {
	s.called = true
	return fn(ctx)
}

type stubSystemStore struct {
	locked   bool
	hasUsers bool
}

func (s *stubSystemStore) AcquireLock(context.Context) error {
	s.locked = true
	return nil
}

func (s *stubSystemStore) HasAnyUsers(context.Context) (bool, error) {
	return s.hasUsers, nil
}

type spyAudit struct {
	entries []audit.Entry
	scopes  []contextutil.Scope
}

func (s *spyAudit) Record(ctx context.Context, e audit.Entry) error {
	s.entries = append(s.entries, e)
	s.scopes = append(s.scopes, contextutil.ScopeFrom(ctx))
	return nil
}

type stubCompanyRepo struct {
	created *domain.Company
}

func (s *stubCompanyRepo) GetDefault(context.Context) (domain.Company, error) {
	if s.created == nil {
		return domain.Company{}, domain.ErrNotFound
	}
	return *s.created, nil
}
func (s *stubCompanyRepo) GetByID(context.Context, string) (domain.Company, error) {
	return domain.Company{}, nil
}
func (s *stubCompanyRepo) Create(_ context.Context, c domain.Company) error {
	s.created = &c
	return nil
}
func (s *stubCompanyRepo) Update(context.Context, domain.Company) error { return nil }

type stubLocationRepo struct {
	created *domain.Location
}

func (s *stubLocationRepo) GetByID(context.Context, string, string) (domain.Location, error) {
	return domain.Location{}, nil
}
func (s *stubLocationRepo) GetByIDs(context.Context, string, []string) ([]domain.Location, error) {
	return nil, nil
}
func (s *stubLocationRepo) List(context.Context, string, string, string) ([]domain.Location, error) {
	return nil, nil
}
func (s *stubLocationRepo) Create(_ context.Context, l domain.Location) error {
	s.created = &l
	return nil
}
func (s *stubLocationRepo) Update(context.Context, domain.Location) error { return nil }

type stubUserRepo struct {
	created *domain.User
}

func (s *stubUserRepo) GetByID(context.Context, string, string) (domain.User, error) {
	return domain.User{}, nil
}
func (s *stubUserRepo) GetByIDs(context.Context, string, []string) ([]domain.User, error) {
	return nil, nil
}
func (s *stubUserRepo) GetByUsername(context.Context, string, string) (domain.User, error) {
	return domain.User{}, nil
}
func (s *stubUserRepo) GetByEmail(context.Context, string, string) (domain.User, error) {
	return domain.User{}, nil
}
func (s *stubUserRepo) List(context.Context, string, domain.UserFilter, domain.ListParams) ([]domain.User, int64, error) {
	return nil, 0, nil
}
func (s *stubUserRepo) Create(_ context.Context, u domain.User) error {
	s.created = &u
	return nil
}
func (s *stubUserRepo) Update(context.Context, domain.User) error { return nil }
func (s *stubUserRepo) UpdateLastLogin(context.Context, string, string, time.Time) error {
	return nil
}

type stubIdentityRepo struct {
	created *domain.UserIdentity
}

func (s *stubIdentityRepo) GetByUserAndProvider(context.Context, string, string, string) (domain.UserIdentity, error) {
	return domain.UserIdentity{}, nil
}
func (s *stubIdentityRepo) GetByProviderSubject(context.Context, string, string) (domain.UserIdentity, error) {
	return domain.UserIdentity{}, nil
}
func (s *stubIdentityRepo) Create(_ context.Context, idn domain.UserIdentity) error {
	s.created = &idn
	return nil
}
func (s *stubIdentityRepo) Update(context.Context, domain.UserIdentity) error { return nil }

type stubRoleRepo struct {
	roles       map[string]domain.Role
	rolePerms   map[string][]string
	builtin     []domain.BuiltinRole
	builtinPerm map[string][]string
}

func (s *stubRoleRepo) GetByID(context.Context, string, string) (domain.Role, error) {
	return domain.Role{}, nil
}
func (s *stubRoleRepo) GetByIDForUpdate(context.Context, string, string) (domain.Role, error) {
	return domain.Role{}, nil
}
func (s *stubRoleRepo) GetByIDsForShare(context.Context, string, []string) ([]domain.Role, error) {
	return nil, nil
}
func (s *stubRoleRepo) GetByCode(_ context.Context, _ string, code string) (domain.Role, error) {
	r, ok := s.roles[code]
	if !ok {
		return domain.Role{}, domain.ErrRoleNotFound
	}
	return r, nil
}
func (s *stubRoleRepo) GetByCodeForUpdate(context.Context, string, string) (domain.Role, error) {
	return domain.Role{}, nil
}
func (s *stubRoleRepo) List(context.Context, string, domain.RoleFilter, domain.ListParams) ([]domain.Role, int64, error) {
	return nil, 0, nil
}
func (s *stubRoleRepo) Create(_ context.Context, r domain.Role) error {
	if s.roles == nil {
		s.roles = make(map[string]domain.Role)
	}
	if r.Code != nil {
		s.roles[*r.Code] = r
	}
	return nil
}
func (s *stubRoleRepo) Update(context.Context, domain.Role) error { return nil }
func (s *stubRoleRepo) GetPermissions(context.Context, string) ([]string, error) {
	return nil, nil
}
func (s *stubRoleRepo) GetPermissionsByRoleIDs(context.Context, []string) ([]string, error) {
	return nil, nil
}
func (s *stubRoleRepo) CountPermissionsByRoleIDs(context.Context, []string) (map[string]int, error) {
	return map[string]int{}, nil
}
func (s *stubRoleRepo) ReplacePermissions(_ context.Context, roleID string, codes []string) error {
	if s.rolePerms == nil {
		s.rolePerms = make(map[string][]string)
	}
	s.rolePerms[roleID] = codes
	return nil
}
func (s *stubRoleRepo) ListBuiltinRoles(context.Context) ([]domain.BuiltinRole, error) {
	return s.builtin, nil
}
func (s *stubRoleRepo) GetBuiltinRolePermissions(_ context.Context, roleCode string) ([]string, error) {
	return s.builtinPerm[roleCode], nil
}

type stubUserRoleRepo struct {
	assignedRoleIDs []string
}

func (s *stubUserRoleRepo) ListByUser(context.Context, string, string) ([]domain.Role, error) {
	return nil, nil
}
func (s *stubUserRoleRepo) ListActiveBySubject(context.Context, string, string, string) ([]domain.Role, error) {
	return nil, nil
}
func (s *stubUserRoleRepo) ListByUsers(context.Context, string, []string) (map[string][]domain.Role, error) {
	return nil, nil
}
func (s *stubUserRoleRepo) ListUsersByRole(context.Context, string, string, domain.ListParams) ([]domain.User, int64, error) {
	return nil, 0, nil
}
func (s *stubUserRoleRepo) CountUsersByRoleIDs(context.Context, string, []string) (map[string]int, error) {
	return map[string]int{}, nil
}
func (s *stubUserRoleRepo) CountActiveUsersByRole(context.Context, string, string) (int64, error) {
	return 0, nil
}
func (s *stubUserRoleRepo) ReplaceUserRoles(_ context.Context, _, _ string, roleIDs []string, _ *string, _ time.Time) error {
	s.assignedRoleIDs = roleIDs
	return nil
}
func (s *stubUserRoleRepo) CountActiveOwners(context.Context, string) (int64, error) {
	return 0, nil
}

func validOptions() Options {
	return Options{
		BuiltinRoles: []string{domain.BuiltinRoleOwner, domain.BuiltinRoleAdmin},
		LocationType: domain.LocationTypeWarehouse,
	}
}

func validInput() Input {
	return Input{
		CompanyName:   "Yuli",
		LocationCode:  "GDG",
		LocationName:  "Gudang Utama",
		LocationType:  domain.LocationTypeWarehouse,
		OwnerName:     "Owner",
		OwnerUsername: "owner",
		OwnerEmail:    "owner@yuli.id",
	}
}

func TestRunSetup_ValidationBeforeAnyWrite(t *testing.T) {
	tests := []struct {
		name  string
		opts  func() Options
		input func() Input
		want  error
	}{
		{
			name: "owner missing from BuiltinRoles",
			opts: func() Options {
				return Options{BuiltinRoles: []string{domain.BuiltinRoleAdmin}, LocationType: "warehouse"}
			},
			input: validInput,
			want:  ErrOwnerRoleRequired,
		},
		{
			name: "username too short",
			opts: validOptions,
			input: func() Input {
				in := validInput()
				in.OwnerUsername = "ab"
				return in
			},
			want: ErrInvalidInput,
		},
		{
			name: "username contains @",
			opts: validOptions,
			input: func() Input {
				in := validInput()
				in.OwnerUsername = "owner@yuli"
				return in
			},
			want: ErrInvalidInput,
		},
		{
			name: "username starts with punctuation",
			opts: validOptions,
			input: func() Input {
				in := validInput()
				in.OwnerUsername = ".owner"
				return in
			},
			want: ErrInvalidInput,
		},
		{
			name: "location code lowercase",
			opts: validOptions,
			input: func() Input {
				in := validInput()
				in.LocationCode = "gdg"
				return in
			},
			want: ErrInvalidInput,
		},
		{
			name: "location code with dash",
			opts: validOptions,
			input: func() Input {
				in := validInput()
				in.LocationCode = "G-1"
				return in
			},
			want: ErrInvalidInput,
		},
		{
			name: "missing company name",
			opts: validOptions,
			input: func() Input {
				in := validInput()
				in.CompanyName = "   "
				return in
			},
			want: ErrInvalidInput,
		},
		{
			name: "company name exceeds 150 chars",
			opts: validOptions,
			input: func() Input {
				in := validInput()
				in.CompanyName = strings.Repeat("a", 151)
				return in
			},
			want: ErrInvalidInput,
		},
		{
			name: "location name exceeds 150 chars",
			opts: validOptions,
			input: func() Input {
				in := validInput()
				in.LocationName = strings.Repeat("b", 151)
				return in
			},
			want: ErrInvalidInput,
		},
		{
			name: "owner name exceeds 150 chars",
			opts: validOptions,
			input: func() Input {
				in := validInput()
				in.OwnerName = strings.Repeat("c", 151)
				return in
			},
			want: ErrInvalidInput,
		},
		{
			name: "invalid email",
			opts: validOptions,
			input: func() Input {
				in := validInput()
				in.OwnerEmail = "not-an-email"
				return in
			},
			want: ErrInvalidInput,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tx := &spyTx{}
			uc := NewUsecase(Deps{Tx: tx})
			_, err := uc.RunSetup(context.Background(), tc.opts(), tc.input())
			require.Error(t, err)
			assert.ErrorIs(t, err, tc.want)
			assert.False(t, tx.called, "transaction must not be started on invalid input")
		})
	}
}

func TestGenerateTemporaryPassword(t *testing.T) {
	for i := 0; i < 100; i++ {
		pw, err := generateTemporaryPassword()
		require.NoError(t, err)
		assert.Len(t, pw, tempPasswordLength)
		assert.True(t, strings.ContainsAny(pw, pwUpper), "must contain uppercase")
		assert.True(t, strings.ContainsAny(pw, pwDigits), "must contain digit")
		assert.True(t, strings.ContainsAny(pw, pwSpecial), "must contain special char")
		assert.False(t, strings.ContainsAny(pw, "0Ol1I"), "must exclude ambiguous chars 0 O l 1 I")
	}
}

func TestRunSetup_UnitHappyPathAndAlreadySetUp(t *testing.T) {
	sys := &stubSystemStore{}
	aud := &spyAudit{}
	compRepo := &stubCompanyRepo{}
	locRepo := &stubLocationRepo{}
	userRepo := &stubUserRepo{}
	idRepo := &stubIdentityRepo{}
	roleRepo := &stubRoleRepo{
		builtin: []domain.BuiltinRole{
			{Code: domain.BuiltinRoleOwner, Name: "Owner"},
			{Code: domain.BuiltinRoleAdmin, Name: "Admin"},
		},
		builtinPerm: map[string][]string{
			domain.BuiltinRoleOwner: {"org.user.manage"}, // must NOT be copied to owner role_permissions
			domain.BuiltinRoleAdmin: {"org.user.manage"},
		},
	}
	userRoleRepo := &stubUserRoleRepo{}

	uc := NewUsecase(Deps{
		Tx:         &spyTx{},
		Audit:      aud,
		System:     sys,
		Companies:  compRepo,
		Locations:  locRepo,
		Users:      userRepo,
		Identities: idRepo,
		Roles:      roleRepo,
		UserRoles:  userRoleRepo,
	})

	res, err := uc.RunSetup(context.Background(), validOptions(), validInput())
	require.NoError(t, err)
	assert.True(t, sys.locked)
	assert.NotEmpty(t, res.CompanyID)
	assert.NotEmpty(t, res.LocationID)
	assert.NotEmpty(t, res.OwnerID)
	assert.Len(t, res.TemporaryPassword, 12)
	assert.True(t, userRepo.created.MustChangePassword)
	require.NotNil(t, idRepo.created.PasswordHash)
	require.NoError(t, password.Compare(*idRepo.created.PasswordHash, res.TemporaryPassword))

	ownerRole := roleRepo.roles[domain.BuiltinRoleOwner]
	adminRole := roleRepo.roles[domain.BuiltinRoleAdmin]
	assert.Empty(t, roleRepo.rolePerms[ownerRole.ID], "owner must not have explicit role_permissions")
	assert.Equal(t, []string{"org.user.manage"}, roleRepo.rolePerms[adminRole.ID])
	assert.Equal(t, []string{ownerRole.ID}, userRoleRepo.assignedRoleIDs)

	require.Len(t, aud.entries, 1)
	assert.Equal(t, "org.system.setup", aud.entries[0].Action)
	assert.Equal(t, res.CompanyID, aud.scopes[0].CompanyID)
	assert.Empty(t, aud.scopes[0].UserID)

	// ReconcileBuiltinRoles is a no-op when all roles exist
	created, err := uc.ReconcileBuiltinRoles(context.Background(), validOptions())
	require.NoError(t, err)
	assert.Empty(t, created)

	// Second RunSetup refused with ErrAlreadySetUp
	sys.hasUsers = true
	_, err = uc.RunSetup(context.Background(), validOptions(), validInput())
	assert.ErrorIs(t, err, ErrAlreadySetUp)
}
