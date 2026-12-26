// Package migrate runs per-module PostgreSQL migrations using golang-migrate (docs/architecture/platform.md section 4.2).
package migrate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"regexp"

	"github.com/golang-migrate/migrate/v4"
	pgx5 "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"go.uber.org/zap"
)

var validModuleName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Module describes a single module's embedded SQL migrations.
type Module struct {
	Name string // "platform", "org", "inventory", ...; used for schema_migrations_<name>
	FS   fs.FS  // migration folder containing <timestamp>_<name>.up.sql and .down.sql
}

// Status reports the current migration version and dirty flag for a module.
type Status struct {
	Module  string
	Version uint // 0 if no migration has been applied
	Dirty   bool
}

// Runner executes ordered per-module database migrations against a shared *sql.DB.
type Runner struct {
	db      *sql.DB
	modules []Module
	index   map[string]Module
	log     *zap.Logger
}

// New validates modules and constructs a Runner over db.
func New(db *sql.DB, modules []Module, log *zap.Logger) (*Runner, error) {
	if db == nil {
		return nil, errors.New("migrate: db is nil")
	}
	if log == nil {
		log = zap.NewNop()
	}

	seen := make(map[string]Module, len(modules))
	copied := make([]Module, 0, len(modules))
	for _, m := range modules {
		if !validModuleName.MatchString(m.Name) {
			return nil, fmt.Errorf("migrate: invalid module name %q", m.Name)
		}
		if m.FS == nil {
			return nil, fmt.Errorf("migrate: module %q has nil FS", m.Name)
		}
		if _, exists := seen[m.Name]; exists {
			return nil, fmt.Errorf("migrate: duplicate module %q", m.Name)
		}
		seen[m.Name] = m
		copied = append(copied, m)
	}

	return &Runner{
		db:      db,
		modules: copied,
		index:   seen,
		log:     log,
	}, nil
}

// Up applies pending migrations for every module in order, stopping at the first error.
func (r *Runner) Up(ctx context.Context) error {
	for _, mod := range r.modules {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("migrate: module %s: %w", mod.Name, err)
		}

		m, closeSrc, err := r.newMigrate(mod)
		if err != nil {
			return fmt.Errorf("migrate: module %s: %w", mod.Name, err)
		}

		before, _, err := versionOf(m)
		if err != nil {
			closeSrc()
			return fmt.Errorf("migrate: module %s: %w", mod.Name, err)
		}

		if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			closeSrc()
			return fmt.Errorf("migrate: module %s: %w", mod.Name, err)
		}

		after, _, err := versionOf(m)
		closeSrc()
		if err != nil {
			return fmt.Errorf("migrate: module %s: %w", mod.Name, err)
		}

		r.log.Info("migration up completed",
			zap.String("module", mod.Name),
			zap.Uint("version_before", before),
			zap.Uint("version_after", after),
		)
	}
	return nil
}

// Down rolls back steps migrations for a single module.
func (r *Runner) Down(ctx context.Context, module string, steps int) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("migrate: module %s: %w", module, err)
	}
	if steps <= 0 {
		return fmt.Errorf("migrate: steps must be greater than 0, got %d", steps)
	}

	mod, ok := r.index[module]
	if !ok {
		return fmt.Errorf("migrate: unknown module %q", module)
	}

	m, closeSrc, err := r.newMigrate(mod)
	if err != nil {
		return fmt.Errorf("migrate: module %s: %w", module, err)
	}
	defer closeSrc()

	if err := m.Steps(-steps); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate: module %s: %w", module, err)
	}

	r.log.Info("migration down completed",
		zap.String("module", module),
		zap.Int("steps", steps),
	)
	return nil
}

// Force sets the migration version for a module and clears its dirty flag.
func (r *Runner) Force(ctx context.Context, module string, version int) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("migrate: module %s: %w", module, err)
	}

	mod, ok := r.index[module]
	if !ok {
		return fmt.Errorf("migrate: unknown module %q", module)
	}

	m, closeSrc, err := r.newMigrate(mod)
	if err != nil {
		return fmt.Errorf("migrate: module %s: %w", module, err)
	}
	defer closeSrc()

	if err := m.Force(version); err != nil {
		return fmt.Errorf("migrate: module %s: %w", module, err)
	}

	r.log.Info("migration force completed",
		zap.String("module", module),
		zap.Int("version", version),
	)
	return nil
}

// Status returns the current version and dirty state for each registered module in order.
func (r *Runner) Status(ctx context.Context) ([]Status, error) {
	statuses := make([]Status, 0, len(r.modules))
	for _, mod := range r.modules {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("migrate: module %s: %w", mod.Name, err)
		}

		m, closeSrc, err := r.newMigrate(mod)
		if err != nil {
			return nil, fmt.Errorf("migrate: module %s: %w", mod.Name, err)
		}

		v, dirty, err := versionOf(m)
		closeSrc()
		if err != nil {
			return nil, fmt.Errorf("migrate: module %s: %w", mod.Name, err)
		}

		statuses = append(statuses, Status{
			Module:  mod.Name,
			Version: v,
			Dirty:   dirty,
		})
	}
	return statuses, nil
}

func (r *Runner) newMigrate(mod Module) (*migrate.Migrate, func(), error) {
	src, err := iofs.New(mod.FS, ".")
	if err != nil {
		return nil, nil, err
	}

	drv, err := pgx5.WithInstance(r.db, &pgx5.Config{
		MigrationsTable: "schema_migrations_" + mod.Name,
	})
	if err != nil {
		_ = src.Close()
		return nil, nil, err
	}

	m, err := migrate.NewWithInstance("iofs", src, "pgx5", drv)
	if err != nil {
		_ = src.Close()
		return nil, nil, err
	}

	// Do not call m.Close(): pgx5's Close() closes the shared *sql.DB passed to WithInstance.
	// Only close the iofs source driver when finished.
	closeSrc := func() {
		_ = src.Close()
	}
	return m, closeSrc, nil
}

func versionOf(m *migrate.Migrate) (uint, bool, error) {
	v, dirty, err := m.Version()
	if errors.Is(err, migrate.ErrNilVersion) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return v, dirty, nil
}
