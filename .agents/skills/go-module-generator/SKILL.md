---
name: go-module-generator
description: >-
  Scaffold or extend a Go backend module (domain, usecase, infrastructure, delivery) following
  the modular monolith rules: outlet scope, UUID v7, schema per module, events via outbox,
  permission seeding, and bootstrap wiring. Use when adding a new module, entity, CRUD, or feature
  to the Go backend.
---

# Go Module Generator

Rules this recipe applies (read them, do not restate them in code comments): `go-architecture.md`, `go-data-modeling.md`, `multi-outlet.md`, `money-precision.md`, `go-events-outbox.md`, `rbac-lookup.md`, `go-response.md`, `go-validation.md`, `go-error-handling.md`.

`modules/org` is the reference implementation. Open its equivalent file before writing a new one, and follow it when this recipe and the code differ.

## 0. Before Writing Code
1. Find the feature PRD (`docs/prd/<system>/<area>/features/<feature>/prd.md`, area rules in `docs/prd/<system>/<area>/prd.md`, shared module rules in `docs/architecture/modules/<module>.md`) and the FR/BR IDs the feature implements. If none exist, ask whether to proceed without them.
2. Decide the entity's scope: **outlet-level** (`outlet_id`) or **company-level** (`company_id`). If unclear, ask.
3. Decide whether the entity is **created on tablets** (synced via PowerSync). If yes, it accepts client-generated IDs and needs an idempotent upload path (`offline-sync.md`).
4. If the endpoint is new or changes the contract, follow the `add-endpoint` skill (spec first).

## 1. Domain (`modules/<module>/domain/`)
- `<entity>.go`: entity struct with UUID v7 `ID`, scope field, business fields, audit fields; constructor `New<Entity>(...)`.
  - Money: `money.Money`. Quantities: `decimal.Decimal`.
  - Client-created entities: constructor accepts an optional ID and generates UUID v7 only when empty.
- Repository interface:
  - `GetByID(ctx, companyID, id)`, `GetByIDs(ctx, companyID, ids)`, `List(ctx, companyID, filter, params)`, `Create(ctx, e)`, `Update(ctx, e)`
  - The scope ID (`companyID`, `outletID`, or `locationID`) is an explicit argument so implementations cannot forget the filter.
  - `params` is a `domain` type (see `domain.ListParams` in `org`); `domain` does not import `pkg/response`.
  - Add `GetLookup(...)` if the entity appears in dropdowns (`rbac-lookup` skill).
- `errors.go`: sentinel errors (`Err<Entity>NotFound`, ...).
- `events.go` (if the module publishes): event type constants and payload structs, e.g. `const EventOrderPaid = "sales.order_paid"`.
- **No Fiber or GORM imports.**

## 2. Usecase (`modules/<module>/usecase/<feature>/`)
One package per feature, as in `modules/org/usecase/role`.
- `service.go`: `Service` with `NewService(deps Deps)`. `types.go`: `Deps` (repository interfaces, `trx.Manager`, `audit.Recorder`, `outbox.Publisher` when it publishes, `*zap.Logger`, `Now func() time.Time`) and input/output types.
- Enforce business rules (cite BR IDs in test names, not in comments everywhere).
- Read other modules only through their domain interfaces; batch with `GetByIDs`.
- State change, audit entry, and outbox event in **one transaction**: `deps.Tx.Execute(ctx, func(txCtx context.Context) error { ... })`, passing `txCtx` to every call inside. Never a direct call that changes another module.
- Idempotent create for client-generated IDs: an existing ID with the same payload returns success, not a duplicate.

## 3. Infrastructure (`modules/<module>/infrastructure/`)
- `<entity>_model.go`: `<Entity>Model` with explicit `column:` tags, `TableName()` returning `"<schema>.<table>"`, mappers `ToDomain()` and `<Entity>ModelFromDomain()`.
- `<entity>_repository.go`: unexported `<entity>Repository` implementing the interface.
  - Get the connection with `trx.GetDB(ctx, r.db)` (`org` wraps it as `dbWithContext`) so the query joins the caller's transaction; never use `r.db` directly. Scope filter on every query.
  - Translate `gorm.ErrRecordNotFound` to the domain sentinel.
  - `List`: `Count` then paginated query (column selection: `go-query-optimization.md` section 3).

## 4. Delivery (`modules/<module>/delivery/`)
- `<entity>_dto.go`: hand-written request DTOs with `validate:` tags and response DTOs matching `api-spec/` (checked manually against the spec during PR review, ADR-0015).
- `<entity>_handler.go`:
  1. `c.Bind().Body(&req)` → 400 `INVALID_BODY`
  2. `if ok, err := response.ValidateOrFail(c, req); !ok { return err }` → 422
  3. Identity and scope from `middleware.SubjectFrom(c)` (or `pkg/contextutil`), call the usecase with `c.Context()`
  4. Map sentinel errors to status codes with `response.Fail`
  5. Respond with `response.Success` / `response.SuccessWithMeta`
- `<feature>_routes.go`: group with `guard.Auth()`, static (`/lookup`) before `/:id`, admin routes guarded by `guard.RequirePermission("<module>.<resource>.<action>")`. See `modules/org/delivery/role_routes.go`.
- Event consumers for events from other modules: `<event>_consumer.go`, idempotent via processed events.

## 5. Migration (`db-migration` skill)
- New module: create `migrations/<module>/` whose first migration creates the schema. The module is migrated by every system app whose `internal/bootstrap/modules.go` lists it.
- Create the table in the module's folder (timestamped file) and schema, with scope column, indexes leading with the scope column, and partial unique indexes for soft delete.
- Seed permission codes (`<module>.<resource>.view/create/update/delete` plus domain actions such as `<module>.<resource>.approve`, with an Indonesian label and group) with `ON CONFLICT (code) DO NOTHING`; remove them in `.down.sql`.

## 6. Register the Module (`modules/<module>/module.go`)
Each module wires itself; never add another module's wiring to it. Follow `modules/org/module.go`:

```go
func Register(app *platform.App) error {
    guard, err := platform.Resolve[*middleware.Guard](app.Services) // provided by org
    if err != nil {
        return fmt.Errorf("<module>: %w", err)
    }
    // build repositories from app.DB, provide read interfaces with platform.Provide,
    // then mount routes on app.API with app.Tx, app.Audit, app.Outbox, app.Log.
}
```

Then, in `internal/bootstrap/modules.go` of each system app that uses the module, add it to `Register`, `RegisterConsumers`, and `Migrations()`. `RegisterConsumers(w *platform.Worker)` subscribes with `w.Bus.Subscribe(eventType, "<module>.<consumer_name>", handler)`.

## 7. Finish
- Tests per `go-test-generator` (usecase table-driven tests at minimum, including scope and idempotency cases).
- From the repo root: `go build ./... && go vet ./... && go test ./...` for `packages/go-core` and every system app that uses the module.
- Update `docs/architecture/modules-and-events.md` if events were added.
