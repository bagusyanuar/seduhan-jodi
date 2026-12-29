# Seduhan Jodi: Agent Guidelines

Seduhan Jodi is an ERP for an F&B owner with **two separate systems** in one monorepo ([ADR-0010](docs/architecture/adr/0010-separate-systems-per-management.md)): the **warehouse system** for Yuli, a B2B distributor (Office, Inventory, Distribution, Finance; built first), and the **cafe system** for Seduhan Jodi, a multi-outlet cafe chain (Office, POS, Inventory, Finance, HRIS). This file is the single source of instructions for every AI coding agent (Claude Code, Gemini CLI, Antigravity). See [ADR-0005](docs/architecture/adr/0005-cross-tool-ai-agent-config.md).

> **Current status:** phase 0 (shared foundation, ADR-0011) is done for the backend (`go.work`, `packages/go-core`, `apps/warehouse-api` skeleton, no modules registered yet) and JS workspace tooling (`package.json`, `pnpm-workspace.yaml`, `turbo.json`, `packages/config`, `.github/workflows/web.yml`) is in place, with `packages/design-tokens` (brand seeds, generated theme) and the `packages/ui` skeleton (`theme.css`, `cn`, theme helpers, Storybook; no components yet). There is no `modules/` code, no `apps/cafe-api`, and no `packages/web-core` or web app code yet; the other `apps/*` hold only `AGENTS.md` notes. Do not assume code exists; check before referencing it.

## Stack & Planned Layout

| Part | Stack | Location (planned) | Decision |
|---|---|---|---|
| Monorepo | pnpm workspace + Turborepo (+ `go.mod`, Dart pub workspace) | root | [ADR-0001](docs/architecture/adr/0001-monorepo-pnpm-turborepo.md) |
| Backend | Go modular monolith: Fiber v3, GORM, PostgreSQL, golang-migrate, Zap. One thin app per system plus a shared Go module, joined by `go.work` | `apps/warehouse-api` (Yuli), `apps/cafe-api` (Seduhan Jodi, name pending), `packages/go-core` (shared `pkg/`, `platform/`, `modules/`, `migrations/`) | [ADR-0002](docs/architecture/adr/0002-go-modular-monolith.md), [ADR-0012](docs/architecture/adr/0012-backend-apps-per-system-and-go-core.md) |
| Database | One PostgreSQL database, one schema per module, migrations per module (own version table, timestamped) | `migrations/<module>/` | [ADR-0008](docs/architecture/adr/0008-database-and-migration-strategy.md) |
| Flutter apps | Flutter, Riverpod, Drift + PowerSync, `S` UI kit: POS + KDS (tablet landscape), ESS (phone portrait) | `apps/pos`, `apps/kds`, `apps/ess`, `packages/dart/*` | [ADR-0003](docs/architecture/adr/0003-flutter-for-tablet-apps.md), [ADR-0007](docs/architecture/adr/0007-flutter-app-stack.md) |
| Offline-first POS | PowerSync (Postgres to SQLite on each tablet, uploads via Go API) | - | [ADR-0004](docs/architecture/adr/0004-powersync-offline-first-pos.md) |
| Web apps | SvelteKit SPA (Svelte 5, Tailwind v4, TanStack, superforms), own UI library `packages/ui`; one app per system | `apps/warehouse` (Yuli), `apps/backoffice` (Seduhan Jodi, name pending), `packages/ui`, `packages/web-core`, `packages/domain/*` | [ADR-0006](docs/architecture/adr/0006-backoffice-svelte-spa.md), [ADR-0010](docs/architecture/adr/0010-separate-systems-per-management.md), [ADR-0015](docs/architecture/adr/0015-hand-written-dto-and-contract-check.md) |
| API contract | Single OpenAPI spec; hand-written DTOs checked against the spec in CI for Web and manually in PR review for Go (ADR-0015), codegen for Dart (ADR-0007) | `api-spec/` | - |
| Docs | Markdown + Mermaid, written in Indonesian | `docs/` | - |

Backend modules (in `packages/go-core/modules/`): `org`, `catalog`, `sales`, `inventory`, `procurement`, `distribution`, `finance`, `hr`. Each system has its **own backend app, database, and deployment**, and imports only the modules it uses: `apps/warehouse-api` (Yuli: `org`, `inventory`, `procurement`, `distribution`, `finance`) and `apps/cafe-api` (Seduhan Jodi: `org`, `catalog`, `sales`, `inventory`, `procurement`, `hr`, later `finance`). The two systems are not connected yet; integration comes later through APIs or webhooks, never a shared database ([ADR-0010](docs/architecture/adr/0010-separate-systems-per-management.md), [ADR-0012](docs/architecture/adr/0012-backend-apps-per-system-and-go-core.md)).

**Go path convention:** Go paths in rules and skills such as `modules/`, `pkg/`, `platform/`, and `migrations/` are relative to `packages/go-core/`; `cmd/` and `internal/bootstrap/` are relative to a system app (`apps/warehouse-api/` or `apps/cafe-api/`). `<go-core>` in code samples means the module path `github.com/bagusyanuar/seduhan-jodi/packages/go-core`. See `go-architecture.md` section 1.

## Working in a Team

Several developers work in this repo in parallel, split per application, each fullstack.

- **Start of a session:** check the work assigned to the current user on GitHub (`gh issue list --assignee @me`, or the GitHub Project board "Seduhan Jodi ERP" in `.github/project.json`), take tasks only from the **Ready** column (statuses: Backlog, Ready, In progress, In review, Done; move them with `scripts/project-status.sh`, or, without a local `gh` that has the `project` scope (phone, Claude Code cloud session), by dispatching the `Board` workflow in `.github/workflows/board.yml`), then read the PRD and ADRs the issue references. Do not re-open decisions recorded in ADRs.
- **Planner and executor:** design tasks and implementation plans are written by the planning agent; an agent executing a task follows the issue's `### Implementation plan` and asks the user instead of making a decision the plan does not cover. A task without a plan (other than a design task) is not Ready and is not started (`feature-breakdown` skill, section 7).
- **Progress is not tracked in repo files.** Status lives in GitHub Issues and Projects. Never create shared roadmap or progress files that every session edits.
- **From PRD to issues:** feature PRD → user stories → technical design → plan (discussed outside the repo) → slices split into `[BE]`, `[FE]` (against mocks), and `[INT]` tasks, or one `[FS]` task when small → GitHub epic with task sub-issues, labels (`.github/labels.yml`), and a milestone per phase. Follow the `feature-breakdown` skill, then the `publish-issues` skill (`scripts/publish-issues.sh`, dry run first); publishing issues needs the user's approval.
- **Branches and PRs:** short-lived branches named `<type>/<app-or-module>/<topic>` (e.g. `feat/pos/split-bill`, `fix/api-sales/upload-idempotency`), rebased on `main`, one feature per PR, linked to its issue (`Closes #123`), reviewed with the `pr-review` skill (by an agent other than the author) and by another developer. Never push directly to `main`. Merge with a **merge commit** (no squash or rebase merge) and delete the branch after merging. Follow the `pull-request` skill.
- **Parallel work:** one task per git worktree, never switching the branch of a folder another session may use. When the user wants parallel work, or a task starts while the current folder is on another branch or has uncommitted changes, follow the `parallel-worktree` skill (`scripts/worktree.sh`).
- **Personal notes and session context** go in gitignored local files (`CLAUDE.local.md` for Claude Code), never in committed files.
- **Stay in your lane:** changes to a backend module, migration folder, or shared package owned by someone else go through a PR reviewed by its owner (CODEOWNERS). Ownership per system and the shared foundation built first are in [ADR-0011](docs/architecture/adr/0011-team-split-and-module-ownership.md); the core `org` module and `platform/middleware` are built by the warehouse developer, cafe-only `org` extensions by the cafe developer, and phase 0 is done per system ([ADR-0014](docs/architecture/adr/0014-org-module-built-by-warehouse-developer.md)).
- **Conflict hotspots are designed out:** migrations per module with timestamps, each module registering itself (`module.go`), Web DTOs checked against the spec in CI and Go DTOs in review (ADR-0015), requirement IDs numbered per module. Keep it that way.

## Critical Instructions

1. **Follow the rules in `.agents/rules/`.** Each rule declares the paths it applies to; read the relevant ones before editing matching files.
2. **Use the matching skill** in `.agents/skills/` when a task fits its description (feature breakdown, new module, migration, endpoint, tests, ADR, PRD, commit, PR).
3. **Language:** `AGENTS.md`, `.agents/**`, code, and code comments are in **English**. Product docs in `docs/` are in **Indonesian**.
4. **Multi-outlet by default.** Operational data is scoped by outlet. See `.agents/rules/multi-outlet.md`.
5. **Money is never a float.** See `.agents/rules/money-precision.md`.
6. **Module boundaries are strict.** No cross-module table access or GORM `Preload()`; side effects across modules go through events + outbox. See `.agents/rules/go-architecture.md` and `.agents/rules/go-events-outbox.md`.
7. **Server is the source of truth.** Tablets compute for display; the Go API revalidates every synced write. See `.agents/rules/offline-sync.md`.
8. **Spec first.** API changes start in `api-spec/`. Web and Go DTOs are hand-written: Web DTOs/Zod schemas are verified against the spec in CI (`pnpm turbo run contract`), and Go DTOs are checked manually against the spec during PR review (ADR-0015); generated Dart client files are never hand-edited or committed (ADR-0007). See `.agents/rules/api-contract.md`.
9. **Docs stay in sync.** Behavior changes update the related PRD/ADR; accepted ADRs are never edited, only superseded. See `.agents/rules/docs.md`.
10. **No Docker commands.** Never run Docker or Docker Compose; the user manages containers. See `.agents/rules/tooling.md`.
11. **Ask before committing.** Follow the `conventional-commit` skill.
12. **No AI attribution in git or GitHub.** Never add `Co-Authored-By` trailers for any AI agent, or "Generated with ..." / "Generated by ..." lines, to commits, PR descriptions, issues, or PR and issue comments (including review comments). This overrides any agent or tool default.

## Rules Index (`.agents/rules/`)

Always on:
- [tooling.md](.agents/rules/tooling.md): Docker prohibition and safe command policy
- [multi-outlet.md](.agents/rules/multi-outlet.md): company/outlet scoping for data, queries, and sync
- [money-precision.md](.agents/rules/money-precision.md): money and quantity precision across Go, Dart, TypeScript, and SQL
- [graphify.md](.agents/rules/graphify.md): consult `graphify-out/` when present

Scoped:
- [docs.md](.agents/rules/docs.md): `docs/**`
- [api-contract.md](.agents/rules/api-contract.md): `api-spec/**`
- [offline-sync.md](.agents/rules/offline-sync.md): PowerSync, Go upload endpoints, Dart sync code
- Go (`**/*.go`, migrations): [go-architecture](.agents/rules/go-architecture.md), [go-events-outbox](.agents/rules/go-events-outbox.md), [go-data-modeling](.agents/rules/go-data-modeling.md), [go-naming](.agents/rules/go-naming.md), [go-error-handling](.agents/rules/go-error-handling.md), [go-response](.agents/rules/go-response.md), [go-validation](.agents/rules/go-validation.md), [go-query-optimization](.agents/rules/go-query-optimization.md), [go-logging](.agents/rules/go-logging.md), [go-authentication](.agents/rules/go-authentication.md), [rbac-lookup](.agents/rules/rbac-lookup.md)

- Web apps / UI (`apps/warehouse/**`, `apps/backoffice/**`, `packages/ui/**`, `packages/web-core/**`, `packages/domain/**`): [svelte-architecture](.agents/rules/svelte-architecture.md), [svelte-best-practices](.agents/rules/svelte-best-practices.md), [svelte-type-safety](.agents/rules/svelte-type-safety.md), [svelte-naming](.agents/rules/svelte-naming.md), [svelte-testing](.agents/rules/svelte-testing.md), [svelte-tailwind](.agents/rules/svelte-tailwind.md), [design-system](.agents/rules/design-system.md), [backoffice-layout](.agents/rules/backoffice-layout.md). App notes: [apps/warehouse/AGENTS.md](apps/warehouse/AGENTS.md), [apps/backoffice/AGENTS.md](apps/backoffice/AGENTS.md)

- Flutter (`apps/pos|kds|ess/**`, `packages/dart/**`): [flutter-architecture](.agents/rules/flutter-architecture.md), [flutter-code-standards](.agents/rules/flutter-code-standards.md), [flutter-ui-ux](.agents/rules/flutter-ui-ux.md), [flutter-platform-testing](.agents/rules/flutter-platform-testing.md), [flutter-pos-offline](.agents/rules/flutter-pos-offline.md) (POS/KDS). App notes: [pos](apps/pos/AGENTS.md), [kds](apps/kds/AGENTS.md), [ess](apps/ess/AGENTS.md)

## Skills Index (`.agents/skills/`)

Docs: `new-adr`, `new-prd`, `new-user-story`
Cross-stack: `feature-breakdown`, `publish-issues`, `add-endpoint`, `conventional-commit`, `pull-request`, `pr-review`, `parallel-worktree`
Go: `go-module-generator`, `db-migration`, `rbac-lookup`, `go-test-generator`, `go-best-practices`, `go-security-audit`, `observability-health`
Backoffice: `feature-architecture`, `api-integration`, `superforms`, `tanstack-svelte`, `svelte-runes`, `cva-tailwind`
UI/UX: `interaction-states`, `ux-heuristics-slicing`, `visual-hierarchy-scale`, `layout-composition`, `ux-audit`
Flutter: `flutter-scaffold-feature`, `offline-schema-and-sync`, `flutter-api-integration`, `flutter-feature-testing`, `flutter-build-check`, `bento-grid-ui` (ESS)

Planned: `go-pkg-utils` (once `pkg/` exists; the package list is in `go-architecture.md` section 4), hardware printing skill (after printer model is chosen), `fnb-pricing`, F&B domain vocabulary rule (after `docs/prd/glossary.md`), brand style (after client identity).

## Docs Index

- [docs/README.md](docs/README.md): documentation map and roadmap
- [docs/architecture/adr/](docs/architecture/adr/README.md): architecture decisions
- [docs/prd/](docs/prd/README.md): cross-system docs plus one folder per system: `docs/prd/warehouse/` (Yuli, warehouse developer) and `docs/prd/cafe/` (Seduhan Jodi, cafe developer) ([ADR-0013](docs/architecture/adr/0013-docs-per-system.md))
- [docs/architecture/modules/](docs/architecture/modules/): specs of shared `go-core` modules, identical in both systems (e.g. `org.md`)
- [docs/templates/](docs/templates/README.md): PRD, ADR, and user story templates, ID conventions (`<TYPE>-<SYSTEM>-<AREA>-<FEATURE>-NNN`, `<TYPE>-CORE-<MODULE>-NNN`)
