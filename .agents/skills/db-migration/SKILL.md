---
name: db-migration
description: >-
  Write PostgreSQL migrations with golang-migrate, one folder and one version table per module
  (schema): timestamped up/down files, schema creation, outlet-scoped indexes, permission seeds,
  zero-downtime changes, and the per-module runner. Use when adding, altering, or dropping tables,
  columns, indexes, or seed data.
---

# Database Migration Playbook

Strategy: [ADR-0008](../../../docs/architecture/adr/0008-database-and-migration-strategy.md). Data conventions: `go-data-modeling.md`. Scope: `multi-outlet.md`. Never use GORM AutoMigrate.

## 1. Layout: One Folder per Module
One PostgreSQL database, one schema per backend module, one migration folder per schema (Go module root):

```text
migrations/
├── platform/      # always first: outbox, processed events, audit, document numbers
├── org/           # before any business module: company, location, user, role, permission
├── catalog/
├── sales/
├── inventory/
├── procurement/
├── finance/
└── hr/
```

- Each folder has its **own version table** in `public`: `public.schema_migrations_<module>` (golang-migrate `x-migrations-table`). Modules never share a version sequence, so two people working on different modules never conflict.
- Version tables live in `public` (not in the module schema) because golang-migrate creates the version table before the first migration runs, i.e. before the module schema exists.
- Only the module owner adds migrations to that module's folder (CODEOWNERS).

## 2. File Naming: Timestamps
```bash
# from packages/go-core; create the two files by hand if the migrate CLI is not installed
migrate create -ext sql -dir migrations/<module> -format 20060102150405 <verb>_<object>
# → migrations/sales/20261224103000_create_orders.up.sql / .down.sql
```
- Timestamp prefix (UTC), never sequential `000014_`. Two people in the same module on parallel branches do not collide.
- Every `.up.sql` has a `.down.sql` that fully reverts it and is idempotent (`IF EXISTS`).
- One logical change per migration.

## 3. First Migration of a Module
```sql
-- migrations/sales/20261224100000_create_schema.up.sql
CREATE SCHEMA IF NOT EXISTS sales;

-- migrations/sales/20261224100000_create_schema.down.sql
DROP SCHEMA IF EXISTS sales CASCADE;
```

## 4. Creating a Table
```sql
-- migrations/sales/20261224103000_create_orders.up.sql
CREATE TABLE IF NOT EXISTS sales.orders (
    id          UUID PRIMARY KEY,              -- UUID v7 from the app or the device
    outlet_id   UUID NOT NULL REFERENCES org.outlets(id),
    device_id   UUID NOT NULL,
    order_type  VARCHAR(50) NOT NULL CHECK (order_type IN ('DINE_IN', 'TAKEAWAY', 'DELIVERY')),
    status      VARCHAR(50) NOT NULL DEFAULT 'OPEN',
    total       BIGINT NOT NULL DEFAULT 0,      -- money, minor units
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_orders_outlet_created ON sales.orders (outlet_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_outlet_status  ON sales.orders (outlet_id, status) WHERE deleted_at IS NULL;

INSERT INTO org.permissions (code, module, group_label, label, description, sort_order, owner_only_grant) VALUES
    ('sales.order.view', 'sales', 'Penjualan', 'Lihat pesanan', 'Lihat pesanan dan bill', 10, false),
    ('sales.order.void', 'sales', 'Penjualan', 'Void item', 'Void item pesanan dengan persetujuan', 20, false)
ON CONFLICT (code) DO NOTHING;
```

```sql
-- migrations/sales/20261224103000_create_orders.down.sql
DELETE FROM org.permissions WHERE code IN ('sales.order.view', 'sales.order.void');
DROP TABLE IF EXISTS sales.orders;
```

Rules:
- Schema-qualified names always (`sales.orders`).
- IDs have **no DB default**: the app or the tablet generates UUID v7.
- Foreign keys only within the same schema or to `org`. **Never** to another module's schema. This is what keeps per-module migration order independent (only `org` must run first).
- Money `BIGINT`, quantities `NUMERIC(14,4)`, timestamps `TIMESTAMPTZ`, enums `VARCHAR` + `CHECK`.
- Indexes lead with `outlet_id` (or `company_id`). Soft-delete uniqueness via partial unique indexes.
- Permission seeds go in the owning module's migration and target `org.permissions`.
- Tables replicated to PowerSync are added to the replication publication in the same migration.
- Sensitive schemas (`hr` payroll, `finance`) get grants per database role as defined in ADR-0008.

## 5. Large Tables
High-volume tables (`sales.orders`, order operations, payments, `inventory.stock_movements`, journal lines, attendance) are designed to allow **monthly range partitioning** on their time column. Decide at creation time; converting later is costly. Partitioned tables need the partition key in the primary key and in unique constraints.

## 6. Zero-Downtime Changes
Old API versions and **old POS app versions** keep running during a rollout.
- **Add NOT NULL column:** add with a default (or nullable), backfill, then `SET NOT NULL` in a later migration.
- **Rename column:** expand-and-contract; never `RENAME COLUMN` on a live table.
- **Indexes on large tables:** `CREATE INDEX CONCURRENTLY` in its own migration (cannot run inside a transaction).
- **PowerSync-replicated tables:** check sync rules and the currently released POS version (`offline-sync.md`).

## 7. Running Migrations
Migrations live in `packages/go-core/migrations/<module>/` and are embedded into the binaries (`migrations/embed.go`). Each system app's `cmd/migrate` runs the modules returned by `Migrations()` in its `internal/bootstrap/modules.go` (ADR-0012), in that order: `platform`, then `org`, then business modules. Each system migrates its own database.

```bash
# from the system app folder, e.g. apps/warehouse-api, with .env loaded (see its AGENTS.md)
go run ./cmd/migrate up
go run ./cmd/migrate status
go run ./cmd/migrate down <module> <steps>
go run ./cmd/migrate force <module> <version>
```

`down` and `force` are refused when `APP_ENV=production` without `--yes-production`.

- A failed migration marks **only that module** dirty. Fix the SQL, then `force <version>` for that module.
- Applying migrations to a shared or remote database requires the user's go-ahead (`tooling.md`). Never start Docker to get a database.
- A new module must be added to `Migrations()`.
- Migration tests pin counts (`migrations/org_migration_test.go` counts permissions and built-in grants): update them when seeds change.

## 8. Checklist
- [ ] File in the owning module's folder with a timestamp prefix; `.up`/`.down` pair, down idempotent
- [ ] First migration of a new module creates its schema; module added to the runner list
- [ ] Schema-qualified names; FKs only within the schema or to `org`
- [ ] Scope column present and leading indexes; correct money/quantity/time types
- [ ] Partitioning considered for high-volume tables
- [ ] Permission seeds added and reverted; publication updated for synced tables
- [ ] Safe for the currently deployed API and POS versions
- [ ] Data model doc in `docs/architecture/data-model/` updated
