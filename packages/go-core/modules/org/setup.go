package org

import (
	"context"

	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/infrastructure"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/setup"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

// SetupInput holds the initial company, location, and owner data for RunSetup.
type SetupInput struct {
	CompanyName, LocationCode, LocationName string
	LocationType                            string // e.g. "warehouse" in the warehouse system
	OwnerName, OwnerUsername, OwnerEmail    string
}

// SetupResult holds the created IDs and one-time temporary password from RunSetup.
type SetupResult struct {
	CompanyID, LocationID, OwnerID string
	TemporaryPassword              string // printed once to stdout by cmd/setup
}

// ErrAlreadySetUp is returned when RunSetup is called on a system that already has users.
var ErrAlreadySetUp = setup.ErrAlreadySetUp

func newSetupUsecase(db *gorm.DB) *setup.Usecase {
	return setup.NewUsecase(setup.Deps{
		Tx:         trx.NewGormManager(db),
		Audit:      audit.NewRecorder(db),
		System:     infrastructure.NewSetupRepository(db),
		Companies:  infrastructure.NewCompanyRepository(db),
		Locations:  infrastructure.NewLocationRepository(db),
		Users:      infrastructure.NewUserRepository(db),
		Identities: infrastructure.NewUserIdentityRepository(db),
		Roles:      infrastructure.NewRoleRepository(db),
		UserRoles:  infrastructure.NewUserRoleRepository(db),
	})
}

// RunSetup runs in a single transaction starting with pg_advisory_xact_lock(hashtext('org.setup')):
// refuses if org.users already has rows (ErrAlreadySetUp, without changes); creates company,
// one location, built-in roles from opts.BuiltinRoles with role_permissions from builtin_role_permissions,
// and owner with a temporary password and must_change_password = true; writes audit org.system.setup.
func RunSetup(ctx context.Context, db *gorm.DB, opts Options, in SetupInput) (SetupResult, error) {
	uc := newSetupUsecase(db)
	res, err := uc.RunSetup(ctx, setup.Options{
		BuiltinRoles: opts.BuiltinRoles,
		LocationType: opts.LocationType,
	}, setup.Input{
		CompanyName:   in.CompanyName,
		LocationCode:  in.LocationCode,
		LocationName:  in.LocationName,
		LocationType:  in.LocationType,
		OwnerName:     in.OwnerName,
		OwnerUsername: in.OwnerUsername,
		OwnerEmail:    in.OwnerEmail,
	})
	if err != nil {
		return SetupResult{}, err
	}
	return SetupResult{
		CompanyID:         res.CompanyID,
		LocationID:        res.LocationID,
		OwnerID:           res.OwnerID,
		TemporaryPassword: res.TemporaryPassword,
	}, nil
}

// ReconcileBuiltinRoles creates built-in roles in opts.BuiltinRoles that do not yet exist
// for the company, along with their default grants, without modifying existing roles.
func ReconcileBuiltinRoles(ctx context.Context, db *gorm.DB, opts Options) (created []string, err error) {
	uc := newSetupUsecase(db)
	return uc.ReconcileBuiltinRoles(ctx, setup.Options{
		BuiltinRoles: opts.BuiltinRoles,
		LocationType: opts.LocationType,
	})
}
