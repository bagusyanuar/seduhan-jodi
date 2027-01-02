---
description: Svelte/TS file, folder, type, and constant naming with layer dot-suffixes.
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

# Naming Conventions

## 1. Svelte Components
- `PascalCase`: `ProjectCard.svelte`.

## 2. Directories and Folders
- `kebab-case`: `src/features/project-management/`.

## 3. TypeScript Files (Business Logic & Architecture)

- **Rule:** `kebab-case` with dot notation indicating the architectural layer/role.
- **Example:**
  - `project.entity.ts` (Domain Layer)
  - `project.schema.ts` (Domain Layer — zod schemas for business/form rules)
  - `project.repository.ts` (Domain Layer — the contract)
  - `project.dto.ts` (Infrastructure Layer — hand-written DTO types + Zod response schemas, verified against `api-spec/` via `pnpm turbo run contract`)
  - `project.mapper.ts` (Infrastructure Layer — DTO ↔ entity)
  - `project.repository.impl.ts` / `project.repository.mock.ts` (Infrastructure Layer)
  - `project.container.ts` (Application Layer — composition root)
  - `project.use-cases.ts` (Application Layer)
  - `project.store.svelte.ts` (Application/State Layer)
  - `project.guard.ts` (Presentation/Guards Layer — `presentation/guards/`)
  - `use-project-filter.svelte.ts` (Presentation/Hooks Layer — `presentation/hooks/`)
  - `project-table.columns.ts` (Presentation/Components Layer — TanStack Table column defs, in `presentation/components/project-table/`, named after the folder it lives in, not the feature)
  - `format-date.ts` (Generic Utility)
- **Rule:** Component-local reactive state files in `presentation/hooks/` follow `use-[name].svelte.ts`, mirroring the `use` prefix convention for hook-like modules. Keep these scoped to a single feature's UI concerns — anything shared feature-wide belongs in `application/[feature].store.svelte.ts` instead.
- **Rule:** This applies to shared files too — `result.ts`, `app-error.ts`, `api-response.ts`, not `Result.ts` or `AppError.ts`. The exported type stays `PascalCase`; only the filename is kebab-case.
- **Rule:** The `.svelte.ts` suffix is not decorative — it is what allows runes to compile in a non-component file. Use it only when the module actually contains `$state`, `$derived`, or `$effect`, and keep rune-free logic in a plain `.ts` file so it stays unit-testable outside the browser.

## 4. Variables and Functions
- `camelCase`: `fetchProjectList()`, `isLoading`.

## 5. Constants
- `UPPER_SNAKE_CASE` for global immutable values: `MAX_UPLOAD_SIZE`.

## 6. Interfaces, Types, and Classes
- `PascalCase`, with no `I` prefix: `Project`, not `IProject`.

## 7. Monorepo Packages

- **`packages/ui`**: components `PascalCase.svelte` in `src/components/<name>/`, variants in `<name>.variants.ts`, types in `<name>.types.ts`. Package name `@seduhan/ui`.
- **`packages/web-core`**: shared web HTTP client, envelope/error helpers, session, guards, and utilities. Package name `@seduhan/web-core`.
- **`packages/web-kit`**: shared SvelteKit, TanStack Query, and superforms wiring (`createAppSession`, `createSessionHandlers`, `createQueryClient`, `createListUrl`, `applyServerErrors`, `createLookup`). Package name `@seduhan/web-kit`.
