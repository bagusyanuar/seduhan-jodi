---
description: Go modular monolith architecture. Clean Architecture + DDD layers per module, strict module boundaries, schema per module.
trigger: glob
globs: "**/*.go"
paths:
  - "**/*.go"
---

# Go Architecture: Modular Monolith + Clean Architecture

Decision and rationale: [ADR-0002](../../docs/architecture/adr/0002-go-modular-monolith.md).

## 1. Layout (ADR-0012)

Three Go modules joined by `go.work` at the repo root: one thin app per system and one shared module.

```text
go.work                          # use ./apps/warehouse-api, ./apps/cafe-api, ./packages/go-core
apps/
├── warehouse-api/               # Yuli system backend (thin)
│   ├── go.mod                   # require go-core v0.0.0 + replace => ../../packages/go-core
│   ├── cmd/
│   │   ├── api/main.go          # HTTP API process: lifecycle only (signals, graceful shutdown)
│   │   ├── worker/main.go       # outbox relay + event consumers
│   │   └── migrate/main.go      # migration runner for this system's modules
│   └── internal/
│       ├── config/              # system-specific configuration
│       └── bootstrap/
│           └── modules.go       # ordered list of the modules this system uses
└── cafe-api/                    # Seduhan Jodi system backend (thin), same shape
packages/
└── go-core/                     # shared Go module
    ├── go.mod
    ├── pkg/                     # technical utilities, no business logic (section 4)
    ├── platform/                # database, outbox, eventbus, audit, docnumber, middleware,
    │                            # config loader, server and worker helpers (section 4)
    ├── modules/
    │   └── <module>/            # org, catalog, sales, inventory, procurement, distribution, finance, hr
    │       ├── domain/          # Layer 1: entities, repository interfaces, sentinel errors, events
    │       ├── usecase/         # Layer 2: application rules, DTOs
    │       ├── infrastructure/  # Layer 3: GORM models and repositories, external APIs
    │       ├── delivery/        # Layer 4: Fiber handlers, routes; event consumers
    │       └── module.go        # Register (repositories, use cases, handlers) and RegisterConsumers
    └── migrations/
        └── <module>/            # SQL up/down migrations per module, own version table (ADR-0008)
```

Paths in rules and skills such as `modules/<module>/...`, `pkg/...`, `platform/...`, and `migrations/<module>/` are relative to `packages/go-core/`. `cmd/...` and `internal/bootstrap/...` are relative to a system app (`apps/warehouse-api/` or `apps/cafe-api/`).

Skip a layer that has nothing to do rather than scaffolding it empty.

**System apps are thin.** They contain only processes (`cmd/`), system configuration, and the module list. No business logic, repositories, or handlers in a system app. A system that does not use a module does not import it, so it is not compiled in.

**Each module registers itself** in `modules/<module>/module.go` (`func Register(app *platform.App) error`, `func RegisterConsumers(w *platform.Worker) error`; `org` alone takes per-system options, `org.Register(app, opts org.Options)`, see `docs/architecture/modules/org-contract.md` section 10). A system app's `internal/bootstrap/modules.go` only calls the register functions of its modules, in order (`org` first). Adding a module to one system never edits another module's wiring, which keeps parallel work conflict-free.

**Boundaries inside `go-core`:** `pkg/` imports neither `platform/` nor `modules/`, and `platform/` does not import `modules/` (both enforced by `depguard` in CI). Modules import each other only through `domain` packages (section 3), which CI does not check.

**System app `go.mod`** requires `github.com/bagusyanuar/seduhan-jodi/packages/go-core v0.0.0` and replaces it with `../../packages/go-core`, so `go build` and `go mod tidy` in the app folder never fetch go-core from the network and also work without `go.work` (for example in a Docker build). `go.work` stays committed (ADR-0012). `packages/go-core` itself has no `replace`.

**One version per dependency** across the three modules; run `go work sync` after adding a dependency.

## 2. Layer Rules
- **Dependency rule:** dependencies point inward. `domain` knows nothing about outer layers.
- **domain/**: pure Go only. **FORBIDDEN** to import `github.com/gofiber/fiber/v3` or `gorm.io/gorm`. Declares entities, repository interfaces, sentinel errors, and the module's published event types.
- **usecase/**: **FORBIDDEN** to import Fiber. Depends on interfaces, not implementations. `context.Context` is the first argument of every method.
- **infrastructure/**: the only place for GORM. Implements domain interfaces. Always `trx.GetDB(ctx, r.db).WithContext(ctx)`, never `r.db` directly.
- **delivery/**: the only place for `fiber.Ctx`. Parse, validate, call usecase, map errors, respond. **No business logic or queries.**

## 3. Module Boundaries
- A module **never** reads or writes another module's tables, and **never** uses GORM `Preload()`/associations across modules.
- Each module owns a PostgreSQL schema: `sales.*`, `catalog.*`, `inventory.*`, `procurement.*`, `distribution.*`, `finance.*`, `hr.*`, `org.*`. Cross-schema foreign keys are not used, except references to `org` (company, outlet, user).
- **Reading another module's data:** inject that module's read-only query interface (declared in its `domain` package) into the usecase. The providing module registers the implementation in the typed service registry (`platform.Provide` on `app.Services` / `w.Services`), and the consumer gets it with `platform.Resolve[otherdomain.Reader](app.Services)` in its `Register`; modules registered earlier (`org` first) provide for later ones. Define a minimal summary type in the consuming module (`OrderWithCashier{*Order, Cashier *UserSummary}`) and batch-fetch with `GetByIDs` for lists.
- **Changing another module's data:** never synchronously. Publish an event through the outbox; the owning module reacts. See `go-events-outbox.md`.
- Imports between modules go through `domain` packages only, never `infrastructure` or `delivery`. CI does not check this yet, so verify it in review.

## 4. Shared Foundation (`packages/go-core/pkg`, `packages/go-core/platform`)
Both systems (Yuli and Seduhan Jodi, ADR-0010) and every developer use one shared foundation in `packages/go-core`, built first (ADR-0011, ADR-0012). Never create a second version of something that exists here; extend it through a PR reviewed by the other team.

**`pkg/`: technical utilities only.** No business terms (no PO, order, stock), and no imports from `platform/` or `modules/`, so it can become its own Go module if ever needed.

| Package | Purpose |
|---|---|
| `pkg/response` | Envelope, pagination params and meta, `ValidateOrFail` (`go-response.md`) |
| `pkg/validator` | go-playground validator with Indonesian messages and JSON field names (`go-validation.md`) |
| `pkg/money` | Integer rupiah value object (`money-precision.md`) |
| `pkg/quantity` | Decimal quantities, 4 decimal places (`shopspring/decimal`) |
| `pkg/idgen` | UUID v7 |
| `pkg/jwt` | RS256 issue and verify, `kid`, JWKS (`go-authentication.md`) |
| `pkg/password` | bcrypt |
| `pkg/trx` | Transaction manager carried in `context.Context`; repositories use `trx.GetDB` |
| `pkg/contextutil` | Identity and scope (user, company, outlet, location, device, supervisor) in Fiber locals **and** `context.Context` |
| `pkg/gormscope` | Reusable GORM filter scopes |
| `pkg/logger` | Zap (`go-logging.md`) |
| `pkg/limiter` | Login attempt limiter behind an interface |
| `pkg/ptr`, `pkg/strutil` | Small generic helpers |

**`platform/`: shared infrastructure** that may depend on config and the database: `database`, `outbox`, `eventbus` (consumers, retries, `processed_events`), `audit`, `docnumber` (automatic document numbers), `middleware` (Auth, RBAC, scope, Logger, CORS, Recovery), config loading, and the server and worker helpers the system apps start.

**Constraints on this foundation** (mandatory for any change to `pkg/` or `platform/`):
- **Sorting is whitelisted.** `sort_by` from the query string is mapped through a per-endpoint allowlist of columns; it is never interpolated into `ORDER BY`. Column names passed to `gormscope` are constants from code, never user input.
- **Money never uses floats** (no `float64` multiply or percentage). Rates use `decimal` with an explicit rounding rule from the PRD. Money **may be negative** (refunds, adjustments, variances, journal lines).
- **JWT verification checks `iss` and `aud`** in addition to the algorithm and expiry. Claims are this project's (`sub`, `company_id`, `outlet_id`, `device_id`), not a single role name. JWKS can hold more than one key for rotation.
- **No hard-coded role bypasses** (such as a `DEVELOPER` or `ADMINISTRATOR` role skipping checks) in middleware. Access is permission-based (`rbac-lookup.md`).
- **Production logs are JSON to stdout**; human-readable console output only in development.
- The in-memory limiter is acceptable for a single API instance only; switch the implementation (for example to PostgreSQL) before running several instances.
