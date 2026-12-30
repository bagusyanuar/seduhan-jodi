package infrastructure

import (
	"context"

	"gorm.io/gorm"
)

// SetupRepository provides system-level setup primitives on the org schema.
type SetupRepository struct {
	db *gorm.DB
}

// NewSetupRepository creates a GORM-backed SetupRepository.
func NewSetupRepository(db *gorm.DB) *SetupRepository {
	return &SetupRepository{db: db}
}

// AcquireLock acquires a transaction-scoped advisory lock to serialize system setup.
func (r *SetupRepository) AcquireLock(ctx context.Context) error {
	return dbWithContext(ctx, r.db).
		Exec("SELECT pg_advisory_xact_lock(hashtext('org.setup'))").Error
}

// HasAnyUsers reports whether org.users already contains at least one row.
func (r *SetupRepository) HasAnyUsers(ctx context.Context) (bool, error) {
	var exists bool
	err := dbWithContext(ctx, r.db).
		Raw("SELECT EXISTS (SELECT 1 FROM org.users LIMIT 1)").
		Scan(&exists).Error
	if err != nil {
		return false, err
	}
	return exists, nil
}
