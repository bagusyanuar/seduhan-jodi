# Warehouse API (`apps/warehouse-api`)

Thin backend app for the Yuli warehouse system ([ADR-0010](../../docs/architecture/adr/0010-separate-systems-per-management.md), [ADR-0012](../../docs/architecture/adr/0012-backend-apps-per-system-and-go-core.md)). No business logic, repositories, or handlers live here; modules are wired in `internal/bootstrap/modules.go`.

## Running Locally

Start PostgreSQL yourself (never run Docker via an agent), then run from `apps/warehouse-api`:

```bash
# Run migrations
DATABASE_URL=postgres://postgres:postgres@localhost:5432/yuli?sslmode=disable \
  APP_NAME=warehouse-api \
  go run ./cmd/migrate up

# Check migration status
DATABASE_URL=postgres://postgres:postgres@localhost:5432/yuli?sslmode=disable \
  APP_NAME=warehouse-api \
  go run ./cmd/migrate status

# Start HTTP API server
DATABASE_URL=postgres://postgres:postgres@localhost:5432/yuli?sslmode=disable \
  APP_NAME=warehouse-api \
  go run ./cmd/api

# Start background worker (outbox relay + eventbus consumers)
DATABASE_URL=postgres://postgres:postgres@localhost:5432/yuli?sslmode=disable \
  APP_NAME=warehouse-api \
  go run ./cmd/worker
```

Other migration subcommands:
- `go run ./cmd/migrate down <module> <steps>` (refused when `APP_ENV=production` unless `--yes-production` is passed)
- `go run ./cmd/migrate force <module> <version>` (refused when `APP_ENV=production` unless `--yes-production` is passed)

## Environment Variables

Required: `APP_NAME`, `DATABASE_URL`.
See [Platform Contract Section 3](../../docs/architecture/platform.md#3-konfigurasi-platformconfig) for the full list of environment variables, defaults, and validation rules.
