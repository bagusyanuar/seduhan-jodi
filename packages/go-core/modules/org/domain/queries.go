package domain

import (
	"context"
	"errors"
	"time"
)

// CompanyProfile is the public read-only view of a company for other modules.
type CompanyProfile struct {
	ID, Name, LegalName, Address, City, PostalCode, Phone, Email, NPWP string
}

// TaxStatus describes whether a company is PKP and from which date.
type TaxStatus struct {
	IsPKP    bool
	PKPSince *time.Time // date in APP_TIMEZONE
}

// PPNApplies reports whether PPN applies on date (PKP active and date >= PKPSince, BR-CORE-ORG-028).
func (t TaxStatus) PPNApplies(date time.Time) bool {
	if !t.IsPKP || t.PKPSince == nil {
		return false
	}
	loc := t.PKPSince.Location()
	d := date.In(loc)
	dy, dm, dd := d.Date()
	sy, sm, sd := t.PKPSince.Date()
	if dy != sy {
		return dy > sy
	}
	if dm != sm {
		return dm > sm
	}
	return dd >= sd
}

// CompanyReader provides read-only company queries to other modules.
type CompanyReader interface {
	Default(ctx context.Context) (CompanyProfile, error)
	Get(ctx context.Context, companyID string) (CompanyProfile, error)
	TaxStatus(ctx context.Context, companyID string) (TaxStatus, error)
}

// LocationSummary is the public read-only view of a warehouse or outlet location.
type LocationSummary struct {
	ID, CompanyID, Type, Code, Name, Address, City, PostalCode, Phone, Status string
}

// LocationReader provides read-only location queries to other modules.
type LocationReader interface {
	Get(ctx context.Context, companyID, locationID string) (LocationSummary, error)
	GetByIDs(ctx context.Context, companyID string, ids []string) ([]LocationSummary, error)
	ListActive(ctx context.Context, companyID string, locationType string) ([]LocationSummary, error)
}

// UserSummary is the public read-only view of a user for other modules.
type UserSummary struct {
	ID, Name, Username string
	Active             bool
}

// UserReader provides read-only user queries to other modules.
type UserReader interface {
	GetByIDs(ctx context.Context, companyID string, ids []string) ([]UserSummary, error)
}

var (
	ErrCompanyNotFound  = errors.New("org: company not found")
	ErrLocationNotFound = errors.New("org: location not found")
)
