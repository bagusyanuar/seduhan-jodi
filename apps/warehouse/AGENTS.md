# Warehouse (`apps/warehouse`)

SvelteKit **SPA** (Svelte 5, Tailwind v4, TanStack Query/Table, superforms + Zod) for the **Yuli system** (B2B distributor): warehouse stock, purchasing from suppliers, Distribution (customers, sales orders, shipments, invoices, receivables), and Finance. It talks only to the Yuli deployment of the Go API, which has its own database (ADR-0010). Built first. Root instructions: [`../../AGENTS.md`](../../AGENTS.md). Decisions: [ADR-0006](../../docs/architecture/adr/0006-backoffice-svelte-spa.md), [ADR-0010](../../docs/architecture/adr/0010-separate-systems-per-management.md).

> **Skeleton only.** The app shell (`@seduhan/ui` `AppShell`, `Sidebar`, `Header`), the `(app)` route group guarded by `web-core`, and a temporary mock login (`/login`, epic #78 builds the real one) exist. The first feature (user list, #91) and every other screen do not. Check that files exist before referencing them.

## Essentials
- **SPA only** (`adapter-static`, `ssr = false`). Never create `+page.server.ts`, `hooks.server.ts`, or form actions. `+page.ts`/`+layout.ts` only guard and redirect.
- **pnpm only**, run through the workspace: `pnpm --filter @seduhan/warehouse <script>` or `pnpm turbo run <task> --filter=@seduhan/warehouse`.
- **API types and response schemas are hand-written** per feature in `infrastructure/<feature>.dto.ts` and verified against `api-spec/` via `pnpm turbo run contract` (ADR-0015). Shared HTTP/session/error plumbing lives in `@seduhan/web-core` (`packages/web-core`); SvelteKit, TanStack Query, and superforms glue (`createAppSession`, `createQueryClient`, `createListUrl`, `applyServerErrors`, `createLookup`) lives in `@seduhan/web-kit` (`packages/web-kit`).
- **UI primitives** come from `@seduhan/ui` (`packages/ui`). Extend it instead of building one-off primitives here.
- **No outlets** in this system: no outlet switcher, no outlet in query keys. Company scope comes from the session.
- **Separate app, shared logic:** never import from `apps/cafe`. Logic needed by both apps moves to `packages/domain/<module>` (`svelte-architecture.md` section 7).
- Svelte 5 runes only, no `any`, Indonesian UI copy.

## Rules that apply here
`svelte-architecture`, `svelte-best-practices`, `svelte-type-safety`, `svelte-naming`, `svelte-testing`, `svelte-tailwind`, `design-system`, `backoffice-layout`, plus the always-on rules (`multi-outlet`, `money-precision`, `tooling`).

## Skills
`feature-architecture` (new feature), `api-integration` (wiring endpoints), `superforms` (forms), `tanstack-svelte` (tables), `svelte-runes`, `cva-tailwind` (component variants), `interaction-states`, `ui-slicing`, `ux-audit`.

## Layout
- `src/routes/`: `+layout.ts` (`ssr = false`), `login/`, and the guarded `(app)/` group (shell, dashboard, `settings/` hub). Routes only guard and compose; screens live in `src/features/<feature>/presentation/pages/`.
- `src/lib/shared/infrastructure/`: `api.ts` (wires `createAppSession` from `@seduhan/web-kit`), `list-url.svelte.ts` (wraps `createListUrl` from `@seduhan/web-kit`), `nav.ts` (menu, settings hub cards, page titles), `query-client.ts` (instance of `createQueryClient` from `@seduhan/web-kit`), `di/mock-config.ts` (`MOCK_FLAGS`).
- Shared form/lookup glue (`applyServerErrors`, `createLookup`) lives in `@seduhan/web-kit`; `ForbiddenState` and `RouteError` live in `@seduhan/ui`.
- `src/features/auth/`: auth and credential repositories (real and mock), login page (`/login`), and forced password change page (`/account/password`). `MOCK_FLAGS` (`auth`, `company`, `user`) uses `VITE_MOCK === 'true'`; set `VITE_MOCK=true` in `apps/warehouse/.env.local` to work without a running API.
  Mock accounts: `admin` (`Rahasia#2027`, owner, all 8 `org.*` permissions), `kantor` (`Rahasia#2027`, all except `org.company_tax.manage`), `staf` (`Rahasia#2027`, no permissions), `baru` (`Sementara#2027`, `mustChangePassword: true`), `terkunci` (any password, `ACCOUNT_LOCKED`).
- Configuration is in `vite.config.ts`: SvelteKit 3 rejects a `svelte.config.js`. `$lib` and `$features` are `alias` entries there (deprecated in SvelteKit 3, kept because the contract and rules use them).

## Commands
```sh
pnpm dev:warehouse                              # from the repo root; same as the next line
pnpm --filter @seduhan/warehouse run dev        # set VITE_MOCK=true in .env.local to work without an API
pnpm --filter @seduhan/warehouse run check      # svelte-check, zero errors
pnpm --filter @seduhan/warehouse run lint
pnpm --filter @seduhan/warehouse exec vitest run --project server
pnpm --filter @seduhan/warehouse run e2e        # builds, serves `vite preview` on 4173, runs Playwright
```
Mock sessions live in memory: a page reload signs you out, and every e2e test signs in itself.
