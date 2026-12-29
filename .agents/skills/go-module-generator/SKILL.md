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
  - `GetByID(ctx, scope, id)`, `GetByIDs(ctx, scope, ids)`, `List(ctx, scope, filter, params)`, `Create(ctx, e)`, `Update(ctx, e)`, `Delete(ctx, scope, id)`
  - `scope` carries `OutletID` or `CompanyID` so implementations cannot forget the filter.
  - Add `GetLookup(...)` if the entity appears in dropdowns (`rbac-lookup` skill).
- `errors.go`: sentinel errors (`Err<Entity>NotFound`, ...).
- `events.go` (if the module publishes): event type constants and payload structs, e.g. `const EventOrderPaid = "sales.order_paid"`.
- **No Fiber or GORM imports.**

## 2. Usecase (`modules/<module>/usecase/`)
- `<entity>_usecase.go`: `New<Entity>Usecase(repo domain.<Entity>Repository, ..., log *zap.Logger)`.
- Enforce business rules (cite BR IDs in test names, not in comments everywhere).
- Read other modules only through their domain interfaces; batch with `GetByIDs`.
- State change + outbox event in **one transaction** (`pkg/trx`), never a direct call that changes another module.
- Idempotent create for client-generated IDs: an existing ID with the same payload returns success, not a duplicate.

## 3. Infrastructure (`modules/<module>/infrastructure/`)
- `<entity>_model.go`: `<Entity>Model` with explicit `column:` tags, `TableName()` returning `"<schema>.<table>"`, mappers `ToDomain()` and `<Entity>ModelFromDomain()`.
- `<entity>_repository.go`: unexported `<entity>Repository` implementing the interface.
  - `db.WithContext(ctx)` everywhere; scope filter on every query.
  - Translate `gorm.ErrRecordNotFound` to the domain sentinel.
  - `List`: `Count` then paginated query with explicit columns.

## 4. Delivery (`modules/<module>/delivery/`)
- `<entity>_dto.go`: hand-written request DTOs with `validate:` tags and response DTOs matching `api-spec/` (checked manually against the spec during PR review, ADR-0015).
- `<entity>_handler.go`:
  1. `c.Bind().Body(&req)` → 400 `INVALID_BODY`
  2. `if ok, err := response.ValidateOrFail(c, req); !ok { return err }` → 422
  3. Scope from `contextutil`, call usecase with `c.Context()`
  4. Map sentinel errors to status codes with `response.Fail`
  5. Respond with `response.Success` / `response.SuccessWithMeta`
- Routes: static (`/lookup`) before `/:id`; admin routes guarded by `middleware.RequirePermission(permChecker, "<module>.<resource>.<action>")`.
- Event consumers for events from other modules: `<event>_consumer.go`, idempotent via processed events.

## 5. Migration (`db-migration` skill)
- New module: create `migrations/<module>/` whose first migration creates the schema. The module is migrated by every system app whose `internal/bootstrap/modules.go` lists it.
- Create the table in the module's folder (timestamped file) and schema, with scope column, indexes leading with the scope column, and partial unique indexes for soft delete.
- Seed permission codes (`<module>.<resource>.view/create/update/delete` plus domain actions such as `<module>.<resource>.approve`, with an Indonesian label and group) with `ON CONFLICT (code) DO NOTHING`; remove them in `.down.sql`.

## 6. Register the Module (`modules/<module>/module.go`)
Each module wires itself; never add another module's wiring to it. Then add the module's register call to `internal/bootstrap/modules.go` of each system app that uses it (`apps/warehouse-api`, `apps/cafe-api`).
```go
<module>Repo := <module>infra.New<Entity>Repository(db)
<module>UC := <module>usecase.New<Entity>Usecase(<module>Repo, outbox, log)
<module>delivery.New<Entity>Handler(api, <module>UC, jwtManager, rbacUC)
```
Register event consumers in the module's `RegisterConsumers`, called by the system app's worker.

## 7. Finish
- Tests per `go-test-generator` (usecase table-driven tests at minimum, including scope and idempotency cases).
- From the repo root: `go build ./... && go vet ./... && go test ./...` for `packages/go-core` and every system app that uses the module.
- Update `docs/architecture/modules-and-events.md` if events were added.
