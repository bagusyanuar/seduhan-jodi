---
description: Mandatory constraints when changing the shared Go foundation (pkg/ and platform/).
trigger: glob
globs: "**/pkg/**/*.go,**/platform/**/*.go"
paths:
  - "**/pkg/**/*.go"
  - "**/platform/**/*.go"
---

# Shared Foundation Constraints

Package list and boundaries: `go-architecture.md` section 4. Mandatory for any change to `pkg/` or `platform/`:
- **Sorting is whitelisted.** `sort_by` from the query string is mapped through a per-endpoint allowlist of columns; it is never interpolated into `ORDER BY`. Column names passed to `gormscope` are constants from code, never user input.
- **Money never uses floats** (no `float64` multiply or percentage). Rates use `decimal` with an explicit rounding rule from the PRD. Money **may be negative** (refunds, adjustments, variances, journal lines).
- **JWT verification checks `iss` and `aud`** in addition to the algorithm and expiry. Claims are this project's (`sub`, `company_id`, `outlet_id`, `device_id`), not a single role name. JWKS can hold more than one key for rotation.
- **No hard-coded role bypasses** (such as a `DEVELOPER` or `ADMINISTRATOR` role skipping checks) in middleware. Access is permission-based (`rbac-lookup.md`).
- **Production logs are JSON to stdout**; human-readable console output only in development.
- The in-memory limiter is acceptable for a single API instance only; switch the implementation (for example to PostgreSQL) before running several instances.
