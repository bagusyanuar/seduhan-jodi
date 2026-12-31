// Package user implements user management use cases (list, get, create, update,
// deactivate, activate, reset password, lookup) for the org module.
package user

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
)

var (
	// ErrInvalidRoles is returned when one or more requested role_ids do not exist or are inactive.
	ErrInvalidRoles = errors.New("user: one or more roles are unknown or inactive")
	// ErrInvalidUsername is returned when a normalized username does not match the contract pattern.
	ErrInvalidUsername = errors.New("user: invalid username format")
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,49}$`)

// Ambiguous characters (0, O, l, 1, I) are excluded per org-contract.md section 6.
const (
	tempPassUpper   = "ABCDEFGHJKLMNPQRSTUVWXYZ"
	tempPassLower   = "abcdefghijkmnopqrstuvwxyz"
	tempPassDigits  = "23456789"
	tempPassSpecial = "!@#$%&*?"
	tempPassAll     = tempPassUpper + tempPassLower + tempPassDigits + tempPassSpecial
	tempPassLength  = 12
)

// UserListItem pairs a domain.User with its assigned roles for list responses.
type UserListItem struct {
	User  domain.User
	Roles []domain.Role
}

// UserDetail pairs a domain.User with its assigned roles and active session count.
type UserDetail struct {
	User               domain.User
	Roles              []domain.Role
	ActiveSessionCount int
}

// LookupItem represents a minimal active user entry (ID and Name only, NFR-CORE-ORG-006).
type LookupItem struct {
	ID   string
	Name string
}

func normalizeAndValidateUsername(raw string) (string, error) {
	norm := domain.NormalizeUsername(raw)
	if !usernamePattern.MatchString(norm) {
		return "", ErrInvalidUsername
	}
	return norm, nil
}

func normalizeOptionalEmail(raw *string) *string {
	if raw == nil {
		return nil
	}
	norm := domain.NormalizeEmail(*raw)
	if norm == "" {
		return nil
	}
	return &norm
}

func equalOptionalStr(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func dedupeRoleIDs(ids []string) ([]string, error) {
	seen := make(map[string]struct{}, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		parsed, err := idgen.Parse(id)
		if err != nil {
			return nil, ErrInvalidRoles
		}
		if _, ok := seen[parsed]; ok {
			continue
		}
		seen[parsed] = struct{}{}
		out = append(out, parsed)
	}
	if len(out) == 0 {
		return nil, ErrInvalidRoles
	}
	return out, nil
}

func validateAndLockRoles(ctx context.Context, rolesRepo domain.RoleRepository, companyID string, roleIDs []string) ([]domain.Role, error) {
	found, err := rolesRepo.GetByIDsForShare(ctx, companyID, roleIDs)
	if err != nil {
		return nil, fmt.Errorf("user: lock roles for share: %w", err)
	}
	if len(found) != len(roleIDs) {
		return nil, ErrInvalidRoles
	}
	for _, r := range found {
		if r.Status != domain.RoleStatusActive {
			return nil, ErrInvalidRoles
		}
	}
	slices.SortFunc(found, func(a, b domain.Role) int {
		return strings.Compare(a.Name, b.Name)
	})
	return found, nil
}

func hasOwnerRole(roles []domain.Role) bool {
	for _, r := range roles {
		if r.Code != nil && *r.Code == domain.BuiltinRoleOwner {
			return true
		}
	}
	return false
}

func lockOwnerRole(ctx context.Context, rolesRepo domain.RoleRepository, companyID string) error {
	_, err := rolesRepo.GetByCodeForUpdate(ctx, companyID, domain.BuiltinRoleOwner)
	if errors.Is(err, domain.ErrRoleNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("user: lock owner role: %w", err)
	}
	return nil
}

func generateTemporaryPassword() (string, error) {
	buf := make([]byte, tempPassLength)
	requiredSets := []string{tempPassUpper, tempPassLower, tempPassDigits, tempPassSpecial}
	for i, set := range requiredSets {
		ch, err := randomChar(set)
		if err != nil {
			return "", err
		}
		buf[i] = ch
	}
	for i := len(requiredSets); i < tempPassLength; i++ {
		ch, err := randomChar(tempPassAll)
		if err != nil {
			return "", err
		}
		buf[i] = ch
	}
	for i := len(buf) - 1; i > 0; i-- {
		jBig, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return "", fmt.Errorf("user: shuffle temporary password: %w", err)
		}
		j := int(jBig.Int64())
		buf[i], buf[j] = buf[j], buf[i]
	}
	return string(buf), nil
}

func randomChar(charset string) (byte, error) {
	idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
	if err != nil {
		return 0, fmt.Errorf("user: random char: %w", err)
	}
	return charset[idx.Int64()], nil
}

func roleIDsFromRoles(roles []domain.Role) []string {
	out := make([]string, 0, len(roles))
	for _, r := range roles {
		out = append(out, r.ID)
	}
	return out
}
