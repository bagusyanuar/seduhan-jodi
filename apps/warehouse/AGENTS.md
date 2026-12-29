# Warehouse (`apps/warehouse`)

SvelteKit **SPA** (Svelte 5, Tailwind v4, TanStack Query/Table, superforms + Zod) for the **Yuli system** (B2B distributor): warehouse stock, purchasing from suppliers, Distribution (customers, sales orders, shipments, invoices, receivables), and Finance. It talks only to the Yuli deployment of the Go API, which has its own database (ADR-0010). Built first. Root instructions: [`../../AGENTS.md`](../../AGENTS.md). Decisions: [ADR-0006](../../docs/architecture/adr/0006-backoffice-svelte-spa.md), [ADR-0010](../../docs/architecture/adr/0010-separate-systems-per-management.md).

> **Not scaffolded yet.** This file exists so agents pick up web app conventions as soon as code lands. Check that files exist before referencing them.

## Essentials
- **SPA only** (`adapter-static`, `ssr = false`). Never create `+page.server.ts`, `hooks.server.ts`, or form actions. `+page.ts`/`+layout.ts` only guard and redirect.
- **pnpm only**, run through the workspace: `pnpm --filter @seduhan/warehouse <script>` or `pnpm turbo run <task> --filter=@seduhan/warehouse`.
- **API types and response schemas are hand-written** per feature in `infrastructure/<feature>.dto.ts` and verified against `api-spec/` via `pnpm turbo run contract` (ADR-0015). Shared HTTP/session/error plumbing lives in `@seduhan/web-core` (`packages/web-core`).
- **UI primitives** come from `@seduhan/ui` (`packages/ui`). Extend it instead of building one-off primitives here.
- **No outlets** in this system: no outlet switcher, no outlet in query keys. Company scope comes from the session.
- **Separate app, shared logic:** never import from `apps/backoffice`. Logic needed by both apps moves to `packages/domain/<module>` (`svelte-architecture.md` section 7).
- Svelte 5 runes only, no `any`, Indonesian UI copy.

## Rules that apply here
`svelte-architecture`, `svelte-best-practices`, `svelte-type-safety`, `svelte-naming`, `svelte-testing`, `svelte-tailwind`, `design-system`, `backoffice-layout`, plus the always-on rules (`multi-outlet`, `money-precision`, `tooling`).

## Skills
`feature-architecture` (new feature), `api-integration` (wiring endpoints), `superforms` (forms), `tanstack-svelte` (tables), `svelte-runes`, `cva-tailwind` (component variants), `interaction-states`, `ux-heuristics-slicing`, `visual-hierarchy-scale`, `layout-composition`, `ux-audit`.

## Commands (once scaffolded)
```sh
pnpm --filter @seduhan/warehouse run dev
pnpm --filter @seduhan/warehouse run check      # svelte-check, zero errors
pnpm --filter @seduhan/warehouse run lint
pnpm --filter @seduhan/warehouse exec vitest run --project server
```
