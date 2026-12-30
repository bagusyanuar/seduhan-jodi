package domain

import (
	"context"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
)

// Company represents the single tenant organization in a system database.
type Company struct {
	ID         string
	Name       string
	LegalName  *string
	Address    *string
	City       *string
	PostalCode *string
	Phone      *string
	Email      *string
	NPWP       *string
	IsPKP      bool
	PKPSince   *time.Time
	Version    int
	CreatedAt  time.Time
	UpdatedAt  time.Time
	UpdatedBy  *string
}

// NewCompany constructs a new Company with a generated UUID v7.
func NewCompany(name string, now time.Time) Company {
	return Company{
		ID:        idgen.New(),
		Name:      name,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// CompanyRepository manages persistence for org.companies.
type CompanyRepository interface {
	GetDefault(ctx context.Context) (Company, error)
	GetByID(ctx context.Context, id string) (Company, error)
	Create(ctx context.Context, c Company) error
	Update(ctx context.Context, c Company) error
}
