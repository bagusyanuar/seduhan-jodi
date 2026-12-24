---
description: Authentication. RS256 JWT with kid/JWKS (PowerSync), refresh rotation, web cookies vs POS device sessions, bcrypt, staff PIN.
trigger: glob
globs: "**/*.go"
paths:
  - "**/*.go"
---

# Authentication Rules

## 1. Access Token (RS256 JWT)
- Signed with an RSA private key (`pkg/jwt`) with a `kid` header. Public keys are exposed at `GET /.well-known/jwks.json`; PowerSync verifies tokens through it.
- Short lifetime (e.g. 15 minutes). Sent as `Authorization: Bearer <token>`.
- Claims include `sub` (user ID), the active `outlet_id` scope, and `device_id` for POS devices.
- Verify the algorithm explicitly; reject `alg: none` and non-RS256 tokens.

## 2. Refresh Tokens
- Rotated on every `POST /api/v1/auth/refresh`; the previous token is invalidated.
- **Backoffice (web):** delivered only via `HttpOnly`, `Secure`, `SameSite=Strict` cookies, never in response bodies.
- **POS devices (Flutter):** stored in OS secure storage, backed by revocable `device_sessions` rows in PostgreSQL so an admin can revoke a lost tablet.

## 3. Devices and Staff on the POS
- A tablet is **registered to one outlet** (device session). Staff sign in on a registered device.
- Quick staff switching and supervisor approvals (void, discount, bill takeover) use a **PIN**, stored as a separate `pin_hash` (never the password hash) and synced only for active staff of that outlet.
- Every PIN-approved action writes an audit entry (who requested, who approved, device, time).

## 4. Passwords
- Hash with **bcrypt** (`pkg/password`).
- Never log, return, serialize, or sync `password_hash`.

## 5. Route Protection
- `middleware.Auth(jwtManager)` on every authenticated route.
- Read identity and scope via `pkg/contextutil` (`GetUserID`, `GetOutletID`, `GetDeviceID`).
- Guard administrative endpoints with `middleware.RequirePermission(permChecker, "<module>.<action>")`. See `rbac-lookup.md`.
