// Package setup implements initial system bootstrap and built-in role reconciliation for org.
package setup

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/password"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

var (
	// ErrAlreadySetUp is returned when RunSetup is called on a system that already has users.
	ErrAlreadySetUp = errors.New("org: system already has users")
	// ErrInvalidInput is returned when setup input or options fail validation.
	ErrInvalidInput = errors.New("org: invalid setup input")
	// ErrOwnerRoleRequired is returned when BuiltinRoles does not include the owner role.
	ErrOwnerRoleRequired = errors.New("org: owner role must be included in BuiltinRoles")
)

var (
	locationCodeRe = regexp.MustCompile(`^[A-Z0-9]{2,10}$`)
	usernameRe     = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,49}$`)
)

const (
	maxDisplayNameLength = 150
	tempPasswordLength   = 12
	pwUpper              = "ABCDEFGHJKLMNPQRSTUVWXYZ"
	pwLower              = "abcdefghijkmnopqrstuvwxyz"
	pwDigits             = "23456789"
	pwSpecial            = "!@#$%^&*-_+=?"
	pwAll                = pwUpper + pwLower + pwDigits + pwSpecial
)

// SystemStore provides setup-level locking and emptiness checks.
type SystemStore interface {
	AcquireLock(ctx context.Context) error
	HasAnyUsers(ctx context.Context) (bool, error)
}

// Options configures system-specific behavior for setup and role reconciliation.
type Options struct {
	BuiltinRoles []string
	LocationType string
}

// Input holds the initial company, location, and owner data for RunSetup.
type Input struct {
	CompanyName   string
	LocationCode  string
	LocationName  string
	LocationType  string
	OwnerName     string
	OwnerUsername string
	OwnerEmail    string
}

// Result holds the IDs and one-time temporary password created by RunSetup.
type Result struct {
	CompanyID         string
	LocationID        string
	OwnerID           string
	TemporaryPassword string
}

// Deps groups the repositories and platform services used by the setup usecase.
type Deps struct {
	Tx         trx.Manager
	Audit      audit.Recorder
	System     SystemStore
	Companies  domain.CompanyRepository
	Locations  domain.LocationRepository
	Users      domain.UserRepository
	Identities domain.UserIdentityRepository
	Roles      domain.RoleRepository
	UserRoles  domain.UserRoleRepository
	Now        func() time.Time
}

// Usecase executes initial system setup and built-in role reconciliation.
type Usecase struct {
	deps Deps
}

// NewUsecase constructs a setup Usecase.
func NewUsecase(deps Deps) *Usecase {
	if deps.Now == nil {
		deps.Now = func() time.Time { return time.Now().UTC() }
	}
	return &Usecase{deps: deps}
}

type validatedInput struct {
	companyName   string
	locationCode  string
	locationName  string
	locationType  string
	ownerName     string
	ownerUsername string
	ownerEmail    *string
	builtinRoles  []string
}

func normalizeBuiltinRoles(roles []string) ([]string, error) {
	seen := make(map[string]struct{}, len(roles))
	out := make([]string, 0, len(roles))
	hasOwner := false
	for _, r := range roles {
		code := strings.TrimSpace(r)
		if code == "" {
			return nil, fmt.Errorf("%w: builtin role code cannot be empty", ErrInvalidInput)
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		if code == domain.BuiltinRoleOwner {
			hasOwner = true
		}
		out = append(out, code)
	}
	if !hasOwner {
		return nil, ErrOwnerRoleRequired
	}
	return out, nil
}

func validateInput(opts Options, in Input) (validatedInput, error) {
	roles, err := normalizeBuiltinRoles(opts.BuiltinRoles)
	if err != nil {
		return validatedInput{}, err
	}

	companyName := strings.TrimSpace(in.CompanyName)
	if companyName == "" {
		return validatedInput{}, fmt.Errorf("%w: company name is required", ErrInvalidInput)
	}
	if utf8.RuneCountInString(companyName) > maxDisplayNameLength {
		return validatedInput{}, fmt.Errorf("%w: company name must not exceed %d characters", ErrInvalidInput, maxDisplayNameLength)
	}

	locType := strings.TrimSpace(in.LocationType)
	if locType == "" {
		locType = strings.TrimSpace(opts.LocationType)
	}
	if locType != domain.LocationTypeWarehouse && locType != domain.LocationTypeOutlet {
		return validatedInput{}, fmt.Errorf("%w: invalid location type %q", ErrInvalidInput, locType)
	}

	locCode := strings.TrimSpace(in.LocationCode)
	if !locationCodeRe.MatchString(locCode) {
		return validatedInput{}, fmt.Errorf("%w: location code must match ^[A-Z0-9]{2,10}$", ErrInvalidInput)
	}

	locName := strings.TrimSpace(in.LocationName)
	if locName == "" {
		return validatedInput{}, fmt.Errorf("%w: location name is required", ErrInvalidInput)
	}
	if utf8.RuneCountInString(locName) > maxDisplayNameLength {
		return validatedInput{}, fmt.Errorf("%w: location name must not exceed %d characters", ErrInvalidInput, maxDisplayNameLength)
	}

	ownerName := strings.TrimSpace(in.OwnerName)
	if ownerName == "" {
		return validatedInput{}, fmt.Errorf("%w: owner name is required", ErrInvalidInput)
	}
	if utf8.RuneCountInString(ownerName) > maxDisplayNameLength {
		return validatedInput{}, fmt.Errorf("%w: owner name must not exceed %d characters", ErrInvalidInput, maxDisplayNameLength)
	}

	ownerUsername := domain.NormalizeUsername(in.OwnerUsername)
	if !usernameRe.MatchString(ownerUsername) {
		return validatedInput{}, fmt.Errorf("%w: owner username must be 3-50 chars, start with [a-z0-9], and contain only [a-z0-9._-]", ErrInvalidInput)
	}

	var ownerEmail *string
	if rawEmail := domain.NormalizeEmail(in.OwnerEmail); rawEmail != "" {
		if len(rawEmail) > 254 || strings.ContainsAny(rawEmail, " \t\r\n") {
			return validatedInput{}, fmt.Errorf("%w: invalid owner email", ErrInvalidInput)
		}
		addr, err := mail.ParseAddress(rawEmail)
		if err != nil || addr.Address != rawEmail {
			return validatedInput{}, fmt.Errorf("%w: invalid owner email", ErrInvalidInput)
		}
		ownerEmail = &rawEmail
	}

	return validatedInput{
		companyName:   companyName,
		locationCode:  locCode,
		locationName:  locName,
		locationType:  locType,
		ownerName:     ownerName,
		ownerUsername: ownerUsername,
		ownerEmail:    ownerEmail,
		builtinRoles:  roles,
	}, nil
}

// RunSetup bootstraps the company, initial location, built-in roles, and first owner user.
func (u *Usecase) RunSetup(ctx context.Context, opts Options, in Input) (Result, error) {
	v, err := validateInput(opts, in)
	if err != nil {
		return Result{}, err
	}

	var res Result
	err = u.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		if err := u.deps.System.AcquireLock(txCtx); err != nil {
			return fmt.Errorf("setup: acquire lock: %w", err)
		}

		hasUsers, err := u.deps.System.HasAnyUsers(txCtx)
		if err != nil {
			return fmt.Errorf("setup: check existing users: %w", err)
		}
		if hasUsers {
			return ErrAlreadySetUp
		}

		now := u.deps.Now()

		comp := domain.NewCompany(v.companyName, now)
		if err := u.deps.Companies.Create(txCtx, comp); err != nil {
			return fmt.Errorf("setup: create company: %w", err)
		}

		loc := domain.NewLocation(comp.ID, v.locationType, v.locationCode, v.locationName, now)
		if err := u.deps.Locations.Create(txCtx, loc); err != nil {
			return fmt.Errorf("setup: create location: %w", err)
		}

		builtinMap, err := u.loadBuiltinRoleMap(txCtx)
		if err != nil {
			return err
		}

		var ownerRoleID string
		for _, code := range v.builtinRoles {
			br, ok := builtinMap[code]
			if !ok {
				return fmt.Errorf("%w: unknown builtin role %q", ErrInvalidInput, code)
			}
			role, err := u.createBuiltinRole(txCtx, comp.ID, br, now)
			if err != nil {
				return err
			}
			if code == domain.BuiltinRoleOwner {
				ownerRoleID = role.ID
			}
		}

		tempPassword, err := generateTemporaryPassword()
		if err != nil {
			return fmt.Errorf("setup: generate temporary password: %w", err)
		}
		passwordHash, err := password.Hash(tempPassword)
		if err != nil {
			return fmt.Errorf("setup: hash temporary password: %w", err)
		}

		owner := domain.NewUser(comp.ID, v.ownerName, v.ownerUsername, v.ownerEmail, true, nil, now)
		if err := u.deps.Users.Create(txCtx, owner); err != nil {
			return fmt.Errorf("setup: create owner user: %w", err)
		}

		identity := domain.NewPasswordIdentity(comp.ID, owner.ID, passwordHash, now)
		if err := u.deps.Identities.Create(txCtx, identity); err != nil {
			return fmt.Errorf("setup: create owner identity: %w", err)
		}

		if err := u.deps.UserRoles.ReplaceUserRoles(txCtx, comp.ID, owner.ID, []string{ownerRoleID}, nil, now); err != nil {
			return fmt.Errorf("setup: assign owner role: %w", err)
		}

		auditCtx := contextutil.WithScope(txCtx, contextutil.Scope{CompanyID: comp.ID})
		if err := u.deps.Audit.Record(auditCtx, audit.Entry{
			Action:     "org.system.setup",
			EntityType: "org.company",
			EntityID:   comp.ID,
			After: map[string]any{
				"company_name":   comp.Name,
				"location_id":    loc.ID,
				"location_code":  loc.Code,
				"location_type":  loc.Type,
				"owner_id":       owner.ID,
				"owner_username": owner.Username,
				"builtin_roles":  v.builtinRoles,
			},
		}); err != nil {
			return fmt.Errorf("setup: record audit: %w", err)
		}

		res = Result{
			CompanyID:         comp.ID,
			LocationID:        loc.ID,
			OwnerID:           owner.ID,
			TemporaryPassword: tempPassword,
		}
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	return res, nil
}

// ReconcileBuiltinRoles idempotently creates missing built-in roles for the existing company.
func (u *Usecase) ReconcileBuiltinRoles(ctx context.Context, opts Options) ([]string, error) {
	roles, err := normalizeBuiltinRoles(opts.BuiltinRoles)
	if err != nil {
		return nil, err
	}

	var created []string
	err = u.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		if err := u.deps.System.AcquireLock(txCtx); err != nil {
			return fmt.Errorf("reconcile: acquire lock: %w", err)
		}

		comp, err := u.deps.Companies.GetDefault(txCtx)
		if err != nil {
			return fmt.Errorf("reconcile: get company: %w", err)
		}

		builtinMap, err := u.loadBuiltinRoleMap(txCtx)
		if err != nil {
			return err
		}

		now := u.deps.Now()
		for _, code := range roles {
			_, err := u.deps.Roles.GetByCode(txCtx, comp.ID, code)
			if err == nil {
				continue
			}
			if !errors.Is(err, domain.ErrRoleNotFound) {
				return fmt.Errorf("reconcile: check role %q: %w", code, err)
			}

			br, ok := builtinMap[code]
			if !ok {
				return fmt.Errorf("%w: unknown builtin role %q", ErrInvalidInput, code)
			}
			if _, err := u.createBuiltinRole(txCtx, comp.ID, br, now); err != nil {
				return err
			}
			created = append(created, code)
		}

		if len(created) > 0 {
			auditCtx := contextutil.WithScope(txCtx, contextutil.Scope{CompanyID: comp.ID})
			if err := u.deps.Audit.Record(auditCtx, audit.Entry{
				Action:     "org.system.reconcile_roles",
				EntityType: "org.company",
				EntityID:   comp.ID,
				After: map[string]any{
					"created_roles": created,
				},
			}); err != nil {
				return fmt.Errorf("reconcile: record audit: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (u *Usecase) loadBuiltinRoleMap(ctx context.Context) (map[string]domain.BuiltinRole, error) {
	list, err := u.deps.Roles.ListBuiltinRoles(ctx)
	if err != nil {
		return nil, fmt.Errorf("setup: list builtin roles: %w", err)
	}
	out := make(map[string]domain.BuiltinRole, len(list))
	for _, r := range list {
		out[r.Code] = r
	}
	return out, nil
}

func (u *Usecase) createBuiltinRole(ctx context.Context, companyID string, br domain.BuiltinRole, now time.Time) (domain.Role, error) {
	roleCode := br.Code
	role := domain.NewRole(companyID, &roleCode, br.Name, br.Description, nil, now)
	if err := u.deps.Roles.Create(ctx, role); err != nil {
		return domain.Role{}, fmt.Errorf("setup: create role %q: %w", br.Code, err)
	}

	if br.Code == domain.BuiltinRoleOwner {
		return role, nil
	}

	perms, err := u.deps.Roles.GetBuiltinRolePermissions(ctx, br.Code)
	if err != nil {
		return domain.Role{}, fmt.Errorf("setup: load permissions for role %q: %w", br.Code, err)
	}
	if len(perms) > 0 {
		if err := u.deps.Roles.ReplacePermissions(ctx, role.ID, perms); err != nil {
			return domain.Role{}, fmt.Errorf("setup: assign permissions for role %q: %w", br.Code, err)
		}
	}
	return role, nil
}

func generateTemporaryPassword() (string, error) {
	buf := make([]byte, tempPasswordLength)

	requiredSets := []string{pwUpper, pwLower, pwDigits, pwSpecial}
	for i, set := range requiredSets {
		ch, err := randomCharFrom(set)
		if err != nil {
			return "", err
		}
		buf[i] = ch
	}

	for i := len(requiredSets); i < tempPasswordLength; i++ {
		ch, err := randomCharFrom(pwAll)
		if err != nil {
			return "", err
		}
		buf[i] = ch
	}

	// Fisher-Yates shuffle using crypto/rand so required character positions are unpredictable.
	for i := len(buf) - 1; i > 0; i-- {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return "", err
		}
		j := int(n.Int64())
		buf[i], buf[j] = buf[j], buf[i]
	}

	return string(buf), nil
}

func randomCharFrom(alphabet string) (byte, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
	if err != nil {
		return 0, err
	}
	return alphabet[n.Int64()], nil
}
