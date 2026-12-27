---
description: Authentication. RS256 JWT with kid/JWKS (PowerSync), refresh rotation, web cookies vs POS device sessions, bcrypt, staff PIN, per-system keys, SSO-ready identities.
trigger: glob
globs: "**/*.go"
paths:
  - "**/*.go"
---

# Authentication Rules

## 1. Access Token (RS256 JWT)
- Signed with an RSA private key (`pkg/jwt`) with a `kid` header. Public keys are exposed at `GET /.well-known/jwks.json`; PowerSync verifies tokens through it.
- Short lifetime (e.g. 15 minutes). Sent as `Authorization: Bearer <token>`.
- Claims include `sub` (user ID), `company_id`, `sid` (session), and the reserved `outlet_id` and `device_id` (empty for backoffice; set by the cafe POS extension). Permissions are not in the token; the `org` access resolver reads them per request with a cache (`docs/architecture/modules/org-contract.md` section 8).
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
- `guard.Auth()` on every authenticated route, where `guard` is the `*middleware.Guard` resolved from `app.Services` (`platform.Resolve`); `org` registers it.
- Read identity and scope via `pkg/contextutil` (`UserID`, `CompanyID`, `OutletID`, `DeviceID`).
- Guard administrative endpoints with `guard.RequirePermission("<module>.<resource>.<action>")`. See `rbac-lookup.md`.
- Signatures and error codes: `docs/architecture/modules/org-contract.md` section 8.

## 6. Separate Systems, SSO-Ready (ADR-0010)
Each system (Yuli, Seduhan Jodi) authenticates its own users with its own database and its **own JWT signing keys and JWKS**. Never share signing keys or accept another system's tokens. Single sign-on is a future option; nothing for SSO is built now, but nothing may block it:
- **Login identifier is the username or the email** in one field. Every user has a username; the email is optional. Both are unique within a system (BR-CORE-ORG-001, 011).
- **Identities are separate from users:** credentials live in `org.user_identities` (`user_id`, `provider`, `subject`, plus the password hash for `provider = password`). A user may later have an OIDC identity next to, or instead of, a password.
- **Login goes through one provider interface** in the `org` usecase layer (password is the first implementation). Handlers and middleware do not know how the user proved who they are.
- **Authorization stays local.** Roles and permissions are always assigned inside each system, never taken from an external identity provider.
- **The system keeps issuing its own access and refresh tokens** after any login method, so middleware, permissions, and PowerSync never change when SSO arrives.
- POS device sessions and staff PINs stay local and offline; they are not part of SSO.

When SSO is added (through its own ADR), the expected shape is:
- An external OIDC identity provider owned by neither system, so both stay standalone. Use mature open-source IdP software (e.g. Zitadel, Keycloak) branded as the group's own login, never a hand-built IdP.
- **Local login stays available next to SSO.** Each app keeps its own login page with email and password, plus a "sign in with the group account" button. An admin may require SSO-only for specific users (e.g. owner, finance).
- **Authorization Code flow with PKCE (`S256` only, never `plain`)**, with `state` and `nonce` checked and exact redirect URIs.
- Web apps: the Go API acts as the **confidential client** (backend-for-frontend). The browser never holds IdP tokens; the API sets its usual `HttpOnly` refresh cookie.
- Mobile (ESS): system browser with PKCE as a public client, then the app exchanges the result with its own Go API for internal tokens.
- **Account linking never creates a new user.** Linking adds a row to `org.user_identities` for the existing `user_id`, so all history (documents, approvals, audit) stays with the same user. Supported ways:
  - Self-service: a signed-in user links the group account from their profile (proves both the local credential and the IdP account).
  - Automatic on first SSO login by email, only when the IdP marks the email as verified and the IdP is company-managed.
  - Admin bulk preparation: group accounts created for existing users by email, linked on first login.
- One IdP identity (`provider` + `subject`) links to at most one user per system (unique constraint). Linking and unlinking are audited.
- Linking never changes roles; roles are still granted manually per system.
- One local admin account per system remains as break-glass access if the IdP is down.
