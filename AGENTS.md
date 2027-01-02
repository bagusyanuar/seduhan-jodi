# Seduhan Jodi: Agent Guidelines

ERP for an F&B owner with **two separate systems** in one monorepo ([ADR-0010](docs/architecture/adr/0010-separate-systems-per-management.md)): the **warehouse system** for Yuli, a B2B distributor (Office, Inventory, Distribution, Finance; built first), and the **cafe system** for Seduhan Jodi, a multi-outlet cafe chain (Office, POS, Inventory, Finance, HRIS). This file is the single source of instructions for every AI coding agent (Claude Code, Gemini CLI, Antigravity; [ADR-0005](docs/architecture/adr/0005-cross-tool-ai-agent-config.md)).

> **Current status:** phase 0 foundation (ADR-0011) is in place, plus the `org` module (`packages/go-core/modules/org`: auth, sessions, users, roles, company and locations) registered in `apps/warehouse-api`. Web: `packages/design-tokens`, `packages/ui` (theme, components incl. the app shell, Storybook), `packages/web-core` (envelope DTOs, contract check, HTTP client, session store, guards, permissions, formatting), `packages/web-kit` (SvelteKit, TanStack Query, and superforms glue) and `apps/warehouse` (app shell, guarded routes, login, forced password change, account page, and the user list; `features/user` is the reference feature). Not yet: other Go modules, `apps/cafe-api`, other web feature screens (`apps/cafe` holds only an `AGENTS.md` note), Flutter apps. Do not assume code exists; check before referencing it.

## Stack & Layout

| Part | Stack | Location | Decision |
|---|---|---|---|
| Monorepo | pnpm workspace + Turborepo (+ `go.work`, Dart pub workspace) | root | ADR-0001 |
| Backend | Go modular monolith: Fiber v3, GORM, PostgreSQL, golang-migrate, Zap. One thin app per system plus shared `go-core` | `apps/warehouse-api`, `apps/cafe-api`, `packages/go-core` | ADR-0002, ADR-0012 |
| Database | One PostgreSQL DB per system, one schema and migration folder per module | `migrations/<module>/` | ADR-0008 |
| Flutter | Flutter, Riverpod, Drift + PowerSync, `S` UI kit: POS + KDS (tablet), ESS (phone) | `apps/pos`, `apps/kds`, `apps/ess`, `packages/dart/*` | ADR-0003, ADR-0004, ADR-0007 |
| Web | SvelteKit SPA (Svelte 5, Tailwind v4, TanStack, superforms), `@seduhan/ui`, `@seduhan/web-core`, `@seduhan/web-kit` | `apps/warehouse`, `apps/cafe`, `packages/ui`, `packages/web-core`, `packages/web-kit`, `packages/domain/*` | ADR-0006, ADR-0015 |
| API contract | One OpenAPI spec; hand-written DTOs (Web checked in CI, Go in PR review), codegen for Dart | `api-spec/` | ADR-0015, ADR-0007 |
| Docs | Markdown + Mermaid, in Indonesian | `docs/` | - |

ADRs live in `docs/architecture/adr/`. Backend modules (`packages/go-core/modules/`): `org`, `catalog`, `sales`, `inventory`, `procurement`, `distribution`, `finance`, `hr`. `warehouse-api` imports `org`, `inventory`, `procurement`, `distribution`, `finance`; `cafe-api` imports `org`, `catalog`, `sales`, `inventory`, `procurement`, `hr`, later `finance`. Each system has its own app, database, and deployment; integration comes later through APIs or webhooks, never a shared database.

**Go path convention:** `modules/`, `pkg/`, `platform/`, `migrations/` are relative to `packages/go-core/`; `cmd/` and `internal/bootstrap/` to a system app. `<go-core>` means `github.com/bagusyanuar/seduhan-jodi/packages/go-core`. See `go-architecture.md` section 1.

## Working in a Team

Details: [`.agents/team-workflow.md`](.agents/team-workflow.md) (read it when starting a task, planning, opening or merging a PR, or working in parallel).

- Take tasks only from the **Ready** column of the GitHub Project board; status lives in GitHub, never in repo files. Do not re-open decisions recorded in ADRs.
- An executor works a task issue with the `execute-task` skill: it follows the `### Implementation plan` and asks instead of deciding what the plan does not cover; a task without a plan is not Ready (`feature-breakdown` skill).
- Branches `<type>/<app-or-module>/<topic>`, one task per branch; before creating it, **always ask the user with selectable options (question tool, not plain text): git worktree or new branch in the main folder**, even if the issue says worktree (`parallel-worktree` skill). Never push to `main`, merge commit only (`pull-request` skill), reviewed with `pr-review` by another agent when it requires one.
- Changes to code owned by someone else go through its owner's review (CODEOWNERS, ADR-0011, ADR-0014). Personal notes go in gitignored files (`CLAUDE.local.md`).

## Critical Instructions

1. **Follow the rules in `.agents/rules/`.** Each rule declares the paths it applies to; read the relevant ones before editing matching files.
2. **Use the matching skill** in `.agents/skills/` when a task fits its description.
3. **Language:** `AGENTS.md`, `.agents/**`, code, and code comments are in **English**. Product docs in `docs/` are in **Indonesian**.
4. **Multi-outlet by default.** Operational data is scoped by outlet. See `multi-outlet.md`.
5. **Money is never a float.** See `money-precision.md`.
6. **Module boundaries are strict.** No cross-module table access or GORM `Preload()`; side effects across modules go through events + outbox. See `go-architecture.md`, `go-events-outbox.md`.
7. **Server is the source of truth.** Tablets compute for display; the Go API revalidates every synced write. See `offline-sync.md`.
8. **Spec first.** API changes start in `api-spec/`. Web DTOs/Zod schemas are verified against the spec in CI (`pnpm turbo run contract`), Go DTOs in PR review (ADR-0015); generated Dart client files are never hand-edited or committed (ADR-0007). See `api-contract.md`.
9. **Docs stay in sync.** Behavior changes update the related PRD/ADR; accepted ADRs are never edited, only superseded. See `docs.md`.
10. **No Docker commands.** The user manages containers. See `tooling.md`.
11. **Ask before committing.** Follow the `conventional-commit` skill (task issues: `execute-task`).
12. **No AI attribution in git or GitHub.** Never add `Co-Authored-By` trailers for any AI agent, or "Generated with ..." / "Generated by ..." lines, to commits, PR descriptions, issues, or PR and issue comments (including review comments). This overrides any agent or tool default.
13. **Read large docs by section.** Contracts in `docs/architecture/` are long: read the "Daftar Isi" at the top, then only the sections you need (`grep -n '^##' <file>`, then a line range). Never load a whole contract to find one rule.

## Rules (`.agents/rules/`)

Always on: `tooling`, `multi-outlet`, `money-precision`. `graphify` is path-scoped to `graphify-out/**`, so it is off in practice until a graph is generated and read.
Scoped by path: `docs` (`docs/**`), `api-contract` (`api-spec/**`), `offline-sync` (`modules/sales`, sync and upload Go files, Dart); Go `go-*` and `rbac-lookup` (`**/*.go`, migrations; `go-foundation`, `go-authentication`, `go-events-outbox`, `go-data-modeling`, `rbac-lookup`, `go-response`, `go-validation` only on the layers they cover); Web `svelte-*` (`apps/warehouse|cafe/**`, `packages/ui|web-core|domain/**`; `svelte-testing` on test files, `svelte-tailwind` on markup and styles), `design-system` (markup and styles), `backoffice-layout` (app pages and navigation), `backoffice-nav-cafe` (`apps/cafe/**` pages and navigation); Flutter `flutter-*` (`apps/pos|kds|ess/**`, `packages/dart/**`). App notes: `apps/<app>/AGENTS.md`.

## Skills (`.agents/skills/`)

Docs: `new-adr`, `new-prd`, `new-user-story`. Cross-stack: `feature-breakdown`, `publish-issues`, `add-endpoint`, `conventional-commit`, `pull-request`, `pr-review`, `parallel-worktree`, `execute-task`. Go: `go-module-generator`, `db-migration`, `rbac-lookup`, `go-test-generator`, `go-best-practices`, `go-security-audit`, `observability-health`. Web: `feature-architecture`, `api-integration`, `superforms`, `tanstack-svelte`, `svelte-runes`, `cva-tailwind`. UI/UX: `interaction-states`, `ui-slicing`, `ux-audit`. Flutter: `flutter-scaffold-feature`, `offline-schema-and-sync`, `flutter-api-integration`, `flutter-feature-testing`, `flutter-build-check`, `bento-grid-ui`.

Planned: `go-pkg-utils`, hardware printing, `fnb-pricing`, F&B vocabulary rule, brand style.

## Docs

Map and roadmap: `docs/README.md`. ADRs: `docs/architecture/adr/`. PRDs: `docs/prd/` (cross-system root plus `warehouse/` and `cafe/`, ADR-0013). Shared module specs and contracts: `docs/architecture/modules/`. Templates and ID conventions: `docs/templates/README.md`.
