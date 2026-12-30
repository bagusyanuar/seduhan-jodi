package domain

import (
	"context"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
)

const (
	LocationTypeWarehouse = "warehouse"
	LocationTypeOutlet    = "outlet"

	LocationStatusActive   = "active"
	LocationStatusInactive = "inactive"
)

// Location represents a physical warehouse or outlet belonging to a Company.
type Location struct {
	ID         string
	CompanyID  string
	Type       string
	Code       string
	Name       string
	Address    *string
	City       *string
	PostalCode *string
	Phone      *string
	Status     string
	Version    int
	CreatedAt  time.Time
	UpdatedAt  time.Time
	UpdatedBy  *string
}

// NewLocation constructs an active Location with a generated UUID v7.
func NewLocation(companyID, locType, code, name string, now time.Time) Location {
	return Location{
		ID:        idgen.New(),
		CompanyID: companyID,
		Type:      locType,
		Code:      code,
		Name:      name,
		Status:    LocationStatusActive,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// LocationRepository manages company-scoped persistence for org.locations.
type LocationRepository interface {
	GetByID(ctx context.Context, companyID, id string) (Location, error)
	GetByIDs(ctx context.Context, companyID string, ids []string) ([]Location, error)
	List(ctx context.Context, companyID string, locType, status string) ([]Location, error)
	Create(ctx context.Context, l Location) error
	Update(ctx context.Context, l Location) error
}
