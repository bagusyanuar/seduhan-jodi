# Cafe (`apps/cafe`)

SvelteKit **SPA** (Svelte 5, Tailwind v4, TanStack Query/Table, superforms + Zod) for the **Seduhan Jodi system**: Office, POS administration (menu, shifts, sales reports), outlet stock and purchasing, Finance, and HRIS administration. The folder name is final; the name shown to users is still open (overview Q18). Yuli's system has its own app, [`apps/warehouse`](../warehouse/AGENTS.md). Root instructions: [`../../AGENTS.md`](../../AGENTS.md). Decisions: [ADR-0006](../../docs/architecture/adr/0006-backoffice-svelte-spa.md), [ADR-0010](../../docs/architecture/adr/0010-separate-systems-per-management.md).

> **Not scaffolded yet.** This file exists so agents pick up backoffice conventions as soon as code lands. Check that files exist before referencing them.

## Essentials
- **SPA only** (`adapter-static`, `ssr = false`). Never create `+page.server.ts`, `hooks.server.ts`, or form actions. `+page.ts`/`+layout.ts` only guard and redirect.
- **pnpm only**, run through the workspace: `pnpm --filter @seduhan/cafe <script>` or `pnpm turbo run <task> --filter=@seduhan/cafe`.
- **API types and response schemas are hand-written** per feature in `infrastructure/<feature>.dto.ts` and verified against `api-spec/` via `pnpm turbo run contract` (ADR-0015). Shared HTTP/session/error plumbing lives in `@seduhan/web-core` (`packages/web-core`); SvelteKit, TanStack Query, and superforms glue lives in `@seduhan/web-kit` (`packages/web-kit`).
- **UI primitives** come from `@seduhan/ui` (`packages/ui`). Extend it instead of building one-off primitives here.
- **Active outlet** is global state; outlet-level requests and query keys include it.
- Svelte 5 runes only, no `any`, Indonesian UI copy.

## Rules that apply here
`svelte-architecture`, `svelte-best-practices`, `svelte-type-safety`, `svelte-naming`, `svelte-testing`, `svelte-tailwind`, `design-system`, `backoffice-layout`, `backoffice-nav-cafe`, plus the always-on rules (`multi-outlet`, `money-precision`, `tooling`).

## Skills
`feature-architecture` (new feature), `api-integration` (wiring endpoints), `superforms` (forms), `tanstack-svelte` (tables), `svelte-runes`, `cva-tailwind` (component variants), `interaction-states`, `ui-slicing`, `ux-audit`.

## Commands (once scaffolded)
```sh
pnpm --filter @seduhan/cafe run dev
pnpm --filter @seduhan/cafe run check      # svelte-check, zero errors
pnpm --filter @seduhan/cafe run lint
pnpm --filter @seduhan/cafe exec vitest run --project server
```
