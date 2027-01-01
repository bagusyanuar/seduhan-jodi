---
name: go-security-audit
description: >-
  Security audit checklist for the Go backend: scope and permission bypass, SQL injection, sensitive
  data exposure, token and cookie handling, rate limiting, and CORS. Use when reviewing endpoints,
  auth code, raw SQL, or secrets.
---

# Go Security Audit

Auth design is in `go-authentication.md`, permissions in `rbac-lookup.md`, data scope in `multi-outlet.md`, logging in `go-logging.md`, sync exclusions in `offline-sync.md`. Read the one the finding touches; this skill is the checklist and the recipes they do not have.

## 1. Access Control (check first)
- Every query filters by the company scope from the token, plus outlet or location scope. Try another scope's ID: the answer must be not found or forbidden.
- No `company_id`, `outlet_id`, or `location_id` taken from the client without an access check.
- Every route has `guard.Auth()`; administrative routes also `guard.RequirePermission`.
- Response DTOs list their fields; a domain entity or GORM model is never serialized as is (`password_hash`, `pin_hash`, cost data).

## 2. Injection
- Values are always bound with `?`; never concatenated or `fmt.Sprintf`-ed into SQL.
- GORM does not parameterize `Order`, column, or table names. Sorting goes through `response.SortColumns` with `params.Sort(...)`, or an equivalent allowlist map in the repository.
- `ILIKE` and `LIKE` input is escaped so `%` and `_` are literal (`escapeLike` in `modules/org/infrastructure`).

## 3. Secrets and Tokens
- Compare secrets with `subtle.ConstantTimeCompare`.
- Nothing secret or personal in logs, error messages, audit snapshots, or PowerSync publications.
- JWT: `RS256` only, `alg: none` rejected, `kid`, `iss`, and `aud` checked (`pkg/jwt`).
- Web refresh tokens only in `HttpOnly`, `Secure`, `SameSite=Strict` cookies.

## 4. Abuse and Network
- Login and password endpoints limit failed attempts with `pkg/limiter` (`RateLimiter`). The in-memory one is safe for a single API instance only.
- CORS comes from `middleware.CORS` with configured origins; never `*` with credentials.

## 5. Checklist
- [ ] Scope and permission enforced server-side, and tested with a foreign ID
- [ ] All values bound; dynamic identifiers allowlisted
- [ ] No sensitive field in responses, logs, or synced tables
- [ ] Sensitive routes limit attempts
- [ ] Token, cookie, and CORS settings unchanged or justified
