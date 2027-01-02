---
description: Backoffice SvelteKit SPA architecture. Feature-based Clean Architecture, hand-written DTOs and Zod schemas checked against api-spec, mappers, mock repositories, client-side guards, outlet scope, and the boundary between apps and the styled @seduhan/ui components.
trigger: glob
globs: "apps/cafe/**,apps/warehouse/**,packages/web-core/**,packages/web-kit/**,packages/domain/**,packages/ui/**"
paths:
  - "apps/cafe/**"
  - "apps/warehouse/**"
  - "packages/web-core/**"
  - "packages/web-kit/**"
  - "packages/domain/**"
  - "packages/ui/**"
---

# Backoffice Architecture (SvelteKit SPA)

Decision: [ADR-0006](../../docs/architecture/adr/0006-backoffice-svelte-spa.md) and [ADR-0015](../../docs/architecture/adr/0015-hand-written-dto-and-contract-check.md), with one web app per system ([ADR-0010](../../docs/architecture/adr/0010-separate-systems-per-management.md)): `apps/warehouse` (Yuli) and `apps/cafe` (Seduhan Jodi). Recipe: `feature-architecture` skill. Paths below are relative to the app root (`apps/<app>/`) unless they start with `packages/`.

Tests: read `svelte-testing.md` before adding or fixing one (the filename suffix picks the suite), and reproduce a reported bug with a failing test first.

## 1. SPA, Not SSR
`adapter-static` with `fallback: 'index.html'` and `ssr = false` in the root `+layout.ts`. The Go API is the only server.
- **Never create** `+page.server.ts`, `+layout.server.ts`, `hooks.server.ts`, or form actions. They never run.
- `+page.ts` / `+layout.ts` are for **guards and redirects only**. Data fetching **and mutations** live in `presentation/hooks/` via TanStack Query: reads through `createQuery`, every create/update/delete through `createMutation` in `use-<feature>-mutations.svelte.ts`. Components and form hooks never call use-cases directly; superforms handles validation and form state, then calls `mutateAsync` (`superforms` skill).
- Guards are a UX affordance, never a security boundary. The API authorizes every request.
- Env vars are `VITE_*` and inlined into the bundle: never put a secret in one.
- The session survives reload only through the API (`getProfile()` once on boot, single-flight).

## 2. Data Flow (Anti-Corruption Layer)

```
API response → parseApiResponse(Zod schema) → DTO type → mapper → domain entity → UI
```

- **DTO types and response Zod schemas are hand-written** per feature in `infrastructure/<feature>.dto.ts` and verified against `api-spec/` via `pnpm turbo run contract` (`api-contract.md`, ADR-0015). If the API returns something the spec does not describe, fix the spec (or the Go handler) rather than letting the DTO diverge.
- **Mappers are hand-written**, pure, and go both ways (DTO → entity, entity input → request DTO). A domain object never goes to the wire as-is.
- Every response passes through `parseApiResponse` / `parseApiResponseWithMeta`. Reading `response.data.data` directly is a violation.
- Money arrives as integer minor units and quantities as decimal strings; mappers keep them precise (`money-precision.md`). Format only in presentation.

## 3. Feature Layout

```
src/features/<feature>/
  domain/          entity, repository interface, form schema (business rules)
  infrastructure/  DTOs + Zod response schemas, mapper, repository.impl, repository.mock
  application/     container (mock vs impl), use-cases (factory + singleton), store (only if feature-wide)
  presentation/    pages/, components/, hooks/ (queries, mutations, forms, query keys), guards/
src/lib/shared/    result, app-error, api helpers (parseApiResponse, safeApiCall), MOCK_FLAGS
src/routes/        file-based routing; pages only compose feature pages
```

- **Dependency direction:** `presentation → application → domain`, `infrastructure → domain`. `application` never imports `presentation`. `src/lib/shared/` never imports `src/features/`.
- Features map to backend modules where possible (`sales`, `catalog`, `inventory`, `procurement`, `distribution`, `finance`, `hr`, `org`), split further by screen group when a module grows large.
- Zod appears in two places per feature: form rules in `domain/<feature>.schema.ts` and response/DTO schemas in `infrastructure/<feature>.dto.ts` (verified against `api-spec/`).

## 4. Mocks
- Mock vs real is chosen **only** in `src/lib/shared/infrastructure/di/mock-config.ts` (`MOCK_FLAGS`), resolved by each feature's `<feature>.container.ts`. No `useMock` flags anywhere else.
- A mock honors the **behavioral** contract of the real repository (fails where the real one fails, paginates and filters the same way), with an artificial delay.
- Audit `MOCK_FLAGS` before every release.

## 5. State
- Svelte 5 runes only (`svelte-best-practices.md`). No `svelte/store`.
- Session status is tri-state: `unknown | authenticated | anonymous`.
- **Active outlet** is app-wide state (`org` feature store): set from the header outlet switcher, sent with every scoped request, and part of every query key for outlet-level data so switching outlets never shows cached data from another outlet (`multi-outlet.md`).
- Menu items and actions are filtered by the user's permissions **for the active outlet**. Hiding is UX only; the API still enforces.

## 6. UI Components (`@seduhan/ui`)
Apps use **styled, fixed-look components** from `packages/ui`. The look is decided once in the package; apps choose among its options. Headless libraries are an implementation detail of the package, not an API for apps.

- **Check `@seduhan/ui` before writing markup.** A primitive (button, field, badge, dialog, table, menu) is never rebuilt in an app.
- **Headless libraries stay inside the package.** `apps/*` and `packages/domain/*` never import `bits-ui`, `@tanstack/svelte-table`, or `@tanstack/table-core` (ESLint error from `@seduhan/config`; only `packages/ui` sets `allowHeadlessUi`). `@seduhan/ui` re-exports the types and helpers apps need (`ColumnDef`, `SortingState`, `PaginationState`, `RowSelectionState`, `renderComponent`, `renderSnippet`). TanStack **Query** is data fetching and stays at app level.
- **Behavior is never hand-written.** Focus traps, popover positioning, listbox keyboard navigation, and table state come from `bits-ui` or TanStack inside the package.
- **Apps customize only through these channels:**
  - props and `cva` variants (`variant`, `size`, `tone`, `isLoading`);
  - snippets for content (label, icon, prefix/suffix, cell, footer);
  - `class` for **outer layout only**: width, margin, grid or flex placement, alignment in the parent.

  `class` never changes a component's color, internal padding, border, radius, or typography.
  ```svelte
  <TextField class="w-64" />                    <!-- fine: layout -->
  <Button class="col-span-2 justify-self-end">  <!-- fine: placement -->
  <Button class="bg-danger-solid rounded-none px-8"> <!-- wrong: restyles the button -->
  ```
- **A missing look goes into the package.** Add a variant or a component to `@seduhan/ui` in a PR; never override it in the app. The new option then exists for both apps and follows each brand's tokens.
- **App components compose, they do not style primitives.** A feature component (`UserTable.svelte`, `StockFilterBar.svelte`) arranges `@seduhan/ui` components and uses layout and density-token classes only. A styled box that appears twice becomes a package component.
- **Snippets carry content, not structure.** A component that needs more than three content snippets is split, or becomes a compound component (`Dialog.Root`, `Dialog.Content`), still styled by the package.
- `packages/ui` is presentation only: no API calls, no feature imports, no app state.

## 7. Multiple Web Apps (ADR-0010)
- Each app owns its routes, shell, menu, theme, and pages. **Never branch on the company or app name** in shared code; if two apps need different screens, each app has its own page.
- Shared code lives only in packages: `@seduhan/ui` (presentational), `@seduhan/web-core` (`packages/web-core`: HTTP client, envelope/error mapping, session, company/outlet context, guards, `MOCK_FLAGS` plumbing), `@seduhan/web-kit` (`packages/web-kit`: shared SvelteKit/TanStack Query/superforms glue), and `packages/domain/<module>` (headless: DTOs, entity, mapper, repository, use-cases, form schema; no `.svelte` files).
- Dependency direction: `apps → packages`. Apps never import each other; packages never import apps.
- Write a feature inside the app that needs it first. Move its non-UI layers to `packages/domain/<module>` when a second app needs the same logic, not earlier.
- `apps/warehouse` has no outlets (single warehouse), so it has no outlet switcher and no outlet in query keys; company scope still comes from the session.
