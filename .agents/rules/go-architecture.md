---
description: Go modular monolith architecture. Clean Architecture + DDD layers per module, strict module boundaries, schema per module.
trigger: glob
globs: "**/*.go"
paths:
  - "**/*.go"
---

# Go Architecture: Modular Monolith + Clean Architecture

Decision and rationale: [ADR-0002](../../docs/architecture/adr/0002-go-modular-monolith.md).

## 1. Layout (relative to the Go module root)

```text
cmd/
├── api/main.go          # HTTP API process: lifecycle only (signals, graceful shutdown)
└── worker/main.go       # outbox relay + event consumers
internal/
├── bootstrap/           # DI wiring: one file per module (sales.go, finance.go, ...)
├── config/              # configuration (Viper), database setup
├── middleware/          # Fiber middlewares (Auth, RBAC, outlet scope, Logger, CORS, Recovery)
├── platform/            # cross-cutting infrastructure: outbox, event bus, transactions
└── modules/
    └── <module>/        # sales, catalog, inventory, procurement, finance, hr, org
        ├── domain/          # Layer 1: entities, repository interfaces, sentinel errors, events
        ├── usecase/         # Layer 2: application rules, DTOs
        ├── infrastructure/  # Layer 3: GORM models and repositories, external APIs
        └── delivery/        # Layer 4: Fiber handlers, routes; event consumers
pkg/                     # shared utilities (response, validator, money, jwt, logger, ...)
cmd/migrate/             # per-module migration runner (org first)
migrations/<module>/     # SQL up/down migrations per module, own version table (ADR-0008)
```

Skip a layer that has nothing to do rather than scaffolding it empty.

**Bootstrap per module:** each module registers its repositories, use cases, handlers, and event consumers in its own `internal/bootstrap/<module>.go` (`func registerSales(app *App) error`). The shared bootstrap only calls the register functions in order. Adding a module never edits another module's wiring, which keeps parallel work conflict-free.

## 2. Layer Rules
- **Dependency rule:** dependencies point inward. `domain` knows nothing about outer layers.
- **domain/**: pure Go only. **FORBIDDEN** to import `github.com/gofiber/fiber/v3` or `gorm.io/gorm`. Declares entities, repository interfaces, sentinel errors, and the module's published event types.
- **usecase/**: **FORBIDDEN** to import Fiber. Depends on interfaces, not implementations. `context.Context` is the first argument of every method.
- **infrastructure/**: the only place for GORM. Implements domain interfaces. Always `db.WithContext(ctx)`.
- **delivery/**: the only place for `fiber.Ctx`. Parse, validate, call usecase, map errors, respond. **No business logic or queries.**

## 3. Module Boundaries
- A module **never** reads or writes another module's tables, and **never** uses GORM `Preload()`/associations across modules.
- Each module owns a PostgreSQL schema: `sales.*`, `catalog.*`, `inventory.*`, `procurement.*`, `finance.*`, `hr.*`, `org.*`. Cross-schema foreign keys are not used, except references to `org` (company, outlet, user).
- **Reading another module's data:** inject that module's repository interface (or a read-only query interface it exposes) into the usecase. Define a minimal summary type in the consuming module (`OrderWithCashier{*Order, Cashier *UserSummary}`) and batch-fetch with `GetByIDs` for lists.
- **Changing another module's data:** never synchronously. Publish an event through the outbox; the owning module reacts. See `go-events-outbox.md`.
- Imports between modules go through `domain` packages only, never `infrastructure` or `delivery`. This is enforced by an import linter in CI.
