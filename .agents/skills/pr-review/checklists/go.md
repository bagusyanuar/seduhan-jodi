# Review Checklist: go lens

Distilled from the skills `go-best-practices`, `go-security-audit`, `go-test-generator`, `rbac-lookup`, and `observability-health`. This is also the Go part of the robustness hunt (`SKILL.md` section 4). The matched rules (`go-*`, `rbac-lookup`) still apply in full and win on conflict. Open a skill only when an item below needs its detail to confirm a finding. When a skill changes a rule that is checked here, update this file in the same PR.

## Queries (`go-query-optimization.md`)
- No repository or DB call inside a loop: batch fetch (`WHERE id IN ?`), `CreateInBatches`, batch upsert with `clause.OnConflict`. No `Preload` across modules.
- List endpoints paginated; no unbounded `Find`; selective `Select` on wide tables; new filters and sorts backed by an index in the migration, scope column first.
- Every query filters by company, and by outlet or location where the data has it; `sort_by` allowlisted.
- No `PerPage: 10000`-style limit hacks for cross-module filters: `SearchIDs`/`Pluck`, then enrich only the paginated slice.
- Queries start from `trx.GetDB(ctx, r.db)`.

## Races and transactions (`go-best-practices`)
- No check-then-act without a lock or unique constraint (read stock, then decrement); read-modify-write uses `SELECT ... FOR UPDATE`, an atomic `UPDATE ... SET x = x - ?`, or a `version` check; no lost updates on concurrent edits; double submit stopped by an idempotency key or unique constraint.
- `FOR UPDATE` only after read-only data is prefetched; multi-row locks in sorted ID order.
- State change, outbox event, and audit row in one transaction opened by the use case (`pkg/trx`), never by a repository; no HTTP or slow call inside; no swallowed error that lets a partial write commit.
- Document numbers from `platform/docnumber`, never `MAX()+1`.
- Event consumers idempotent; a publisher never touches another module's tables.

## Concurrency, resources, precision (`go-best-practices`)
- Every goroutine has a stop path and `defer recover()`; fan-out with `errgroup`; channel operations have a timeout or `ctx.Done()`; shared maps and slices synchronized.
- `ctx` propagated, never replaced by `context.Background()` in a request path; outbound calls have timeouts.
- `rows.Close` and response bodies closed; no `defer` inside loops; no connection held long enough to drain the pool.
- Errors wrapped with `%w` and mapped to domain sentinel errors; none swallowed.
- Money with `money.Money`, quantities with `decimal.Decimal`, never `float64`; rounding taken from the PRD.

## Security (`go-security-audit`)
- Scope from the token on every query; no client-supplied scope ID without an access check.
- Query parameters bound with `?`; dynamic `ORDER BY`, column, or table names checked against a whitelist.
- Passwords hashed with bcrypt or Argon2; secret comparisons constant-time.
- Passwords, tokens, PII, and DSNs never logged or returned; response DTOs exclude internal fields like `password_hash`.
- JWT: algorithm pinned, key ID checked; refresh cookies `HttpOnly`, `Secure`, `SameSite`.
- Auth and other sensitive routes rate-limited; CORS restrictive.
- Secrets and password hashes excluded from PowerSync publications and synced tables.

## Permissions and lookups (`rbac-lookup`)
- Permission codes `<module>.<resource>.<action>`, seeded in the module migration with `ON CONFLICT (code) DO NOTHING` and removed in `.down.sql`, with Indonesian label and group.
- Routes use `guard.Auth()` and `guard.RequirePermission`; access is resolved for the outlet in scope.
- `/lookup` endpoints return a `LookupResponse` with allowlisted fields only, are scoped to the caller (users lookup: no `DEVELOPER`, staff of the caller's outlet), and are in the spec with a minimal schema; role/permission matrix in the module PRD updated.

## Health and metrics (`observability-health`)
- No extra health routes in system apps or modules; readiness changes in `platform/health.go` with the contract, under the 2 s budget, failing with `503` `NOT_READY` and the cause logged at warn without the DSN.
- `/metrics` not exposed publicly.

## Tests (`go-test-generator`)
- Test names name the business rule (`TestBR_CORE_ORG_024_OwnerOnlyGrants`) when there is one, otherwise `Test<Struct>_<Method>_<Scenario>`; table-driven, isolated cases, hand-written mocks.
- Errors asserted with `assert.ErrorIs` against sentinels, not strings; logger `zap.NewNop()`.
- Integration tests skip cleanly without `TEST_DATABASE_URL`; risky paths have a test that fails without the fix; `go test -race` green in CI.
- Handler error tests assert `error.code` from the envelope, not only the HTTP status (#138, #140).
- Every new or changed repository query has a Postgres integration test; fakes alone do not prove SQL, joins, or `COUNT(DISTINCT ...)` (#135, #139, #140).
- Postgres-backed tests run only in CI (`TEST_DATABASE_URL` is not set locally): a PR that adds them is not a pass while its Go check is pending or red (#135, #140).
- Concurrency tests that wait on channels `select` on the other goroutine's error channel or a timeout, so a setup error fails fast instead of hanging the package (#140). Fixtures respect `uq_org_companies_singleton`: one company per test database (tests isolate by creating their own database); check company scoping by querying with a random company ID, never by creating a second company.
