# Warehouse API (`apps/warehouse-api`)

Thin backend app for the Yuli warehouse system ([ADR-0010](../../docs/architecture/adr/0010-separate-systems-per-management.md), [ADR-0012](../../docs/architecture/adr/0012-backend-apps-per-system-and-go-core.md)). No business logic, repositories, or handlers live here; modules are wired in `internal/bootstrap/modules.go`.

## Running Locally

Start PostgreSQL yourself (never run Docker via an agent). Configuration comes only from environment variables; `.env.example` lists all of them with their defaults.

The root `Makefile` is the short way, run from the repo root (`APP` defaults to `warehouse`):

```bash
make tools     # once, installs air (needs $(go env GOPATH)/bin on PATH)
make init      # once, creates .env and the JWT key if missing; then edit DATABASE_URL
make migrate
make setup     # initial company, location, and owner
make dev       # API with hot reload (.air.toml); also rebuilds on go-core edits
```

`make` alone lists the other targets. The targets that run the app load `.env`, which overrides variables exported in your shell; restart `make dev` after editing it. `make test` does not load `.env`: export `TEST_DATABASE_URL` to run the Postgres tests.

Without `make`, from `apps/warehouse-api`:

```bash
cp .env.example .env          # once; .env is gitignored, edit DATABASE_URL if needed
set -a; source .env; set +a   # load into the current shell (repeat in each new shell)

go run ./cmd/migrate up       # run migrations
go run ./cmd/migrate status   # check migration status
go run ./cmd/setup --company-name Yuli --location-code GDG --location-name "Gudang Utama" --owner-name Owner --owner-username owner  # initial system setup (or --reconcile)
go run ./cmd/api              # HTTP API on HTTP_ADDR (default :8080)
go run ./cmd/worker           # outbox relay + eventbus consumers
```

From the repo root, `pnpm dev:warehouse-api` loads `apps/warehouse-api/.env` and runs `go run ./cmd/api` (needs `.env` and a running PostgreSQL; migrations stay a separate step).

`scripts/worktree.sh add` copies `.env` into new worktrees. Quote values that contain `&`, `;`, `#`, or spaces, or `source` misreads them.

Other migration subcommands:
- `go run ./cmd/migrate down <module> <steps>` (refused when `APP_ENV=production` unless `--yes-production` is passed)
- `go run ./cmd/migrate force <module> <version>` (refused when `APP_ENV=production` unless `--yes-production` is passed)

## Phase 0 Smoke Test

Runs the end-to-end phase 0 flow against an isolated temporary PostgreSQL database (migrations, `org.RunSetup`, login, password change, `/auth/me`, paginated `/users`, and unauthenticated error shape). Skips automatically when `TEST_DATABASE_URL` is unset:

```bash
TEST_DATABASE_URL="postgres://user:pass@localhost:5432/postgres?sslmode=disable" go test -v ./internal/smoke/...
```

The role in `TEST_DATABASE_URL` must have `CREATEDB` privilege.

## Environment Variables

Required: `APP_NAME`, `DATABASE_URL`.
See [Platform Contract Section 3](../../docs/architecture/platform.md#3-konfigurasi-platformconfig) for the full list of environment variables, defaults, and validation rules.
