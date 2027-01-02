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

Three Go modules joined by a committed `go.work`: one thin app per system and one shared module. Full file tree and app wiring (including `go.mod`): `docs/architecture/platform.md` sections 2 and 10.

- `packages/go-core/` (shared, no `replace` in its `go.mod`): `pkg/` (technical utilities), `platform/` (shared infrastructure), `modules/<module>/{domain,usecase,infrastructure,delivery,module.go}`, `migrations/<module>/` (own version table, ADR-0008). Modules: `org`, `catalog`, `sales`, `inventory`, `procurement`, `distribution`, `finance`, `hr`.
- `apps/warehouse-api`, `apps/cafe-api`: `cmd/{api,worker,migrate}`, `internal/config`, `internal/bootstrap/modules.go`.

Paths in rules and skills such as `modules/<module>/...`, `pkg/...`, `platform/...`, and `migrations/<module>/` are relative to `packages/go-core/`. `cmd/...` and `internal/bootstrap/...` are relative to a system app.

Skip a layer that has nothing to do rather than scaffolding it empty.

**System apps are thin.** They contain only processes (`cmd/`), system configuration, and the module list. No business logic, repositories, or handlers in a system app. A system that does not use a module does not import it, so it is not compiled in.

**Each module registers itself** in `modules/<module>/module.go` (`func Register(app *platform.App) error`, `func RegisterConsumers(w *platform.Worker) error`; `org` alone takes per-system options, `org.Register(app, opts org.Options)`, see `docs/architecture/modules/org-contract.md` section 10). A system app's `internal/bootstrap/modules.go` only calls the register functions of its modules, in order (`org` first). Adding a module to one system never edits another module's wiring, which keeps parallel work conflict-free.

**Boundaries inside `go-core`:** `pkg/` imports neither `platform/` nor `modules/`, and `platform/` does not import `modules/` (both enforced by `depguard` in CI). Modules import each other only through `domain` packages (section 3), which CI does not check.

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
Both systems and every developer use this one foundation (ADR-0011, ADR-0012). Never create a second version of something that exists here; extend it through a PR reviewed by the other team.

- **`pkg/`** (technical utilities only: no business terms, no imports from `platform/` or `modules/`): `response` (envelope, pagination, `ValidateOrFail`), `validator`, `money`, `quantity`, `idgen` (UUID v7), `jwt`, `password`, `trx` (transaction in `context.Context`), `contextutil` (identity and scope), `gormscope`, `logger`, `limiter`, `ptr`, `strutil`.
- **`platform/`** (may depend on config and the database): `database`, `migrate`, `outbox`, `eventbus`, `audit`, `docnumber` (document numbers), `middleware` (Auth, RBAC, scope, Logger, CORS, Recovery), `config`, and the server and worker helpers.

Constraints for changing anything in `pkg/` or `platform/`: `go-foundation.md`.
