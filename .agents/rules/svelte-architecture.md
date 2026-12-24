---
description: Backoffice SvelteKit SPA architecture. Feature-based Clean Architecture, generated API client and Zod schemas, mappers, mock repositories, client-side guards, outlet scope.
trigger: glob
globs: "apps/backoffice/**,packages/ui/**"
paths:
  - "apps/backoffice/**"
  - "packages/ui/**"
---

# Backoffice Architecture (SvelteKit SPA)

Decision: [ADR-0006](../../docs/architecture/adr/0006-backoffice-svelte-spa.md). Recipe: `feature-architecture` skill. Paths below are relative to `apps/backoffice/` unless they start with `packages/`.

## 1. SPA, Not SSR
`adapter-static` with `fallback: 'index.html'` and `ssr = false` in the root `+layout.ts`. The Go API is the only server.
- **Never create** `+page.server.ts`, `+layout.server.ts`, `hooks.server.ts`, or form actions. They never run.
- `+page.ts` / `+layout.ts` are for **guards and redirects only**. Data fetching lives in `presentation/hooks/` via TanStack Query.
- Guards are a UX affordance, never a security boundary. The API authorizes every request.
- Env vars are `VITE_*` and inlined into the bundle: never put a secret in one.
- The session survives reload only through the API (`getProfile()` once on boot, single-flight).

## 2. Data Flow (Anti-Corruption Layer)

```
API response → parseApiResponse(generated Zod schema) → generated DTO type → mapper → domain entity → UI
```

- **DTO types and response Zod schemas are generated** from `api-spec/` into `packages/api-client`. Never hand-write a DTO or response schema for an endpoint that exists in the spec; fix the spec instead (`api-contract.md`).
- **Mappers are hand-written**, pure, and go both ways (DTO → entity, entity input → request DTO). A domain object never goes to the wire as-is.
- Every response passes through `parseApiResponse` / `parseApiResponseWithMeta`. Reading `response.data.data` directly is a violation.
- Money arrives as integer minor units and quantities as decimal strings; mappers keep them precise (`money-precision.md`). Format only in presentation.

## 3. Feature Layout

```
src/features/<feature>/
  domain/          entity, repository interface, form schema (business rules)
  infrastructure/  mapper, repository.impl (generated client), repository.mock
  application/     container (mock vs impl), use-cases (factory + singleton), store (only if feature-wide)
  presentation/    pages/, components/, hooks/ (queries, forms, query keys), guards/
src/lib/shared/    result, app-error, api helpers (parseApiResponse, safeApiCall), MOCK_FLAGS
src/routes/        file-based routing; pages only compose feature pages
```

- **Dependency direction:** `presentation → application → domain`, `infrastructure → domain`. `application` never imports `presentation`. `src/lib/shared/` never imports `src/features/`.
- Features map to backend modules where possible (`sales`, `catalog`, `inventory`, `procurement`, `finance`, `hr`, `org`), split further by screen group when a module grows large.
- Zod appears in exactly two places per feature: form rules in `domain/<feature>.schema.ts` and generated response schemas from `packages/api-client`.

## 4. Mocks
- Mock vs real is chosen **only** in `src/lib/shared/infrastructure/di/mock-config.ts` (`MOCK_FLAGS`), resolved by each feature's `<feature>.container.ts`. No `useMock` flags anywhere else.
- A mock honors the **behavioral** contract of the real repository (fails where the real one fails, paginates and filters the same way), with an artificial delay.
- Audit `MOCK_FLAGS` before every release.

## 5. State
- Svelte 5 runes only (`svelte-best-practices.md`). No `svelte/store`.
- Session status is tri-state: `unknown | authenticated | anonymous`.
- **Active outlet** is app-wide state (`org` feature store): set from the header outlet switcher, sent with every scoped request, and part of every query key for outlet-level data so switching outlets never shows cached data from another outlet (`multi-outlet.md`).
- Menu items and actions are filtered by the user's permissions **for the active outlet**. Hiding is UX only; the API still enforces.

## 6. UI Components
- Primitives come from `packages/ui` (`@seduhan/ui`). Check it before writing markup; extend it rather than building one-off primitives in the app.
- `packages/ui` is presentation only: no API calls, no feature imports, no app state.
