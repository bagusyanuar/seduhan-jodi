package domain

// AccessInvalidator clears cached access rights after changes are committed.
// Implementations must never fail and must be safe to call repeatedly.
type AccessInvalidator interface {
	InvalidateUser(companyID, userID string)
	InvalidateCompany(companyID string)
}

// NoopAccessInvalidator is a no-op AccessInvalidator used before the access cache is wired (#70).
type NoopAccessInvalidator struct{}

// InvalidateUser implements AccessInvalidator as a no-op.
func (NoopAccessInvalidator) InvalidateUser(string, string) {}

// InvalidateCompany implements AccessInvalidator as a no-op.
func (NoopAccessInvalidator) InvalidateCompany(string) {}
