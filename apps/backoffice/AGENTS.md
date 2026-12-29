# Backoffice (`apps/backoffice`)

SvelteKit **SPA** (Svelte 5, Tailwind v4, TanStack Query/Table, superforms + Zod) for the **Seduhan Jodi system**: Office, POS administration (menu, shifts, sales reports), outlet stock and purchasing, Finance, and HRIS administration. The final app name is still pending (ADR-0010). Yuli's system has its own app, [`apps/warehouse`](../warehouse/AGENTS.md). Root instructions: [`../../AGENTS.md`](../../AGENTS.md). Decisions: [ADR-0006](../../docs/architecture/adr/0006-backoffice-svelte-spa.md), [ADR-0010](../../docs/architecture/adr/0010-separate-systems-per-management.md).

> **Not scaffolded yet.** This file exists so agents pick up backoffice conventions as soon as code lands. Check that files exist before referencing them.

## Essentials
- **SPA only** (`adapter-static`, `ssr = false`). Never create `+page.server.ts`, `hooks.server.ts`, or form actions. `+page.ts`/`+layout.ts` only guard and redirect.
- **pnpm only**, run through the workspace: `pnpm --filter @seduhan/backoffice <script>` or `pnpm turbo run <task> --filter=@seduhan/backoffice`.
- **API types and response schemas are hand-written** per feature in `infrastructure/<feature>.dto.ts` and verified against `api-spec/` via `pnpm turbo run contract` (ADR-0015). Shared HTTP/session/error plumbing lives in `@seduhan/web-core` (`packages/web-core`).
- **UI primitives** come from `@seduhan/ui` (`packages/ui`). Extend it instead of building one-off primitives here.
- **Active outlet** is global state; outlet-level requests and query keys include it.
- Svelte 5 runes only, no `any`, Indonesian UI copy.

## Rules that apply here
`svelte-architecture`, `svelte-best-practices`, `svelte-type-safety`, `svelte-naming`, `svelte-testing`, `svelte-tailwind`, `design-system`, `backoffice-layout`, plus the always-on rules (`multi-outlet`, `money-precision`, `tooling`).

## Skills
`feature-architecture` (new feature), `api-integration` (wiring endpoints), `superforms` (forms), `tanstack-svelte` (tables), `svelte-runes`, `cva-tailwind` (component variants), `interaction-states`, `ux-heuristics-slicing`, `visual-hierarchy-scale`, `layout-composition`, `ux-audit`.

## Commands (once scaffolded)
```sh
pnpm --filter @seduhan/backoffice run dev
pnpm --filter @seduhan/backoffice run check      # svelte-check, zero errors
pnpm --filter @seduhan/backoffice run lint
pnpm --filter @seduhan/backoffice exec vitest run --project server
```
