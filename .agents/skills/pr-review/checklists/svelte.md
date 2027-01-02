# Review Checklist: svelte lens

Distilled from the skills `svelte-runes`, `feature-architecture`, `api-integration`, `tanstack-svelte`, `superforms`, `interaction-states`, and `cva-tailwind`, and the rules `svelte-architecture`, `svelte-best-practices`, `svelte-naming`, `svelte-type-safety`, `svelte-tailwind`, and `svelte-testing`. This is also the Svelte part of the robustness hunt (`pr-review` section 4). It replaces reading the `svelte-*` rules: they still apply and win on conflict, so open one, like a skill, only when an item below needs its detail to confirm a finding. `design-system` and `backoffice-layout` are read in full when matched. When a skill or a `svelte-*` rule changes a rule that is checked here, update this file in the same PR.

## Runes (`svelte-runes`)
- No Svelte 4 syntax: `export let`, `on:event`, `<slot>`, `$:`, `svelte/store`, `createEventDispatcher`.
- `$props()` with an explicit props type extending `HTMLAttributes<T>` where it wraps an element; `class: className`; `...rest` spread; optional snippets rendered with `{@render x?.()}`.
- Computed values use `$derived` / `$derived.by`, not `$effect` writing `$state`.
- An `$effect` that writes `$state` either guards the write so its condition clears, writes only to non-reactive targets, or reads the written state inside `untrack` (including through spreads). No pair of effects syncing two values both ways.
- Effect-creating factories (`createDataTable`, query and mutation hooks, state classes with `$effect`) are constructed at component init, never in handlers, `$derived`, module top level, or a `.stories.svelte` instance script.
- Reactive values passed into options or context through getters (`get data()`), not snapshots.
- Runes only in `.svelte` or `.svelte.ts`; plain logic stays in `.ts`.
- Shared state classes: private fields plus getters; setters only for fields a page hook binds to. Session-like state is tri-state, one-time hydration single-flight.
- Prefer `$effect` with cleanup over `onMount`/`onDestroy`; intervals and subscriptions cleaned up.
- A new dependency that ships Svelte components or runes is in `optimizeDeps.exclude`.

## Robustness
- Stale responses never overwrite newer ones (abort or request guard); double submit blocked while pending; no unbounded list without pagination or virtualization.

## Feature layering (`feature-architecture`)
- Files sit in their layer and filename from the skill's table (`domain`, `infrastructure`, `application`, `presentation`).
- Repository methods return `Result<T>` and never throw; entity is the UI shape (money integer minor units, quantities decimal strings, dates `Date`).
- Mapper is pure, both directions, with a `.mapper.spec.ts`; no domain object goes to the wire as is; money and quantities stay precise and are formatted only in presentation.
- Mock repository behaves like the real one (same errors, filter, sort, paginate) with `delay()`; feature registered in `MOCK_FLAGS`, resolved only in the container.
- Every write goes through `createMutation` in `use-<feature>-mutations.svelte.ts`: `mutationFn` throws `Result.error`, invalidation in `onSuccess` (`lists()` prefix, plus detail), no `retry`. No component or form hook calls a use-case directly.
- Outlet-level query keys include the active outlet; a page's state lives in `use-<feature>-page.svelte.ts` and the route page only composes.
- Never: `+page.server.ts`, `hooks.server.ts`, form actions, fetching in `+page.ts`/`+layout.ts`, `useMock` flags outside `MOCK_FLAGS`, secrets in `VITE_*`, `any`.
- Nav entries and actions gated by permission. Guards are UX only: the API authorizes.
- Reads go through `createQuery` in `presentation/hooks/`; `+page.ts`/`+layout.ts` hold only guards and redirects.
- Dependencies point `presentation → application → domain` and `infrastructure → domain`; `application` never imports `presentation`; `src/lib/shared/` never imports `src/features/`.

## Apps and packages (`svelte-architecture`)
- `@seduhan/ui` is checked first; no primitive or behavior (focus trap, popover, listbox keys, table state) rebuilt in an app.
- Apps customize through props, variants, and content snippets (more than three: split or compound component); `class` is outer layout only, never color, padding, border, radius, or typography. A missing look or a styled box used twice goes into the package.
- `packages/ui` has no API calls, feature imports, or app state; `packages/domain/*` has no `.svelte` files; apps never import each other and packages never import apps.
- No branching on company or app name in shared code; `apps/warehouse` has no outlet switcher or outlet in query keys.

## API wiring (`api-integration`)
- DTO types and response Zod schemas in `infrastructure/<feature>.dto.ts`, registered in the contract check; mock seeds validated with the same schemas.
- Lists use `parseApiResponseWithMeta`, single resources `parseApiResponse`, inside `safeApiCall`.
- Never read `response.data.data` directly. An API shape the spec does not describe is fixed in the spec or handler, not in the DTO.
- Errors read `error.{code,message,details}`; branch on `code` with `isErrorCode`, never on `message`; no feature-local generic error strings; `CANCELED` never shown.
- Server-driven lists: params `search`, `sort_by`, `sort_order`, `page`, `per_page`; `manualSorting`, `manualPagination`, `rowCount`; search debounced; `keepPreviousData` with an `isFetching` cue; non-sortable columns have `enableSorting: false`.
- Dropdowns use `/lookup` endpoints, not admin lists. Signature changes: other consumers and the mock updated.

## Naming and types (`svelte-naming`, `svelte-type-safety`)
- Components `PascalCase.svelte`; folders and `.ts` files `kebab-case` with a layer suffix (`.entity`, `.schema`, `.repository`, `.dto`, `.mapper`, `.repository.impl`, `.repository.mock`, `.container`, `.use-cases`); hooks `use-<name>.svelte.ts`; column defs `<folder>.columns.ts`.
- Constants `UPPER_SNAKE_CASE`; types `PascalCase` without an `I` prefix; parameters and return types explicit.
- Form schemas pinned with `satisfies`, never annotated `: z.ZodType<T>`; Zod v4 top-level formats (`z.email()`); messages in Indonesian.
- Unparseable dates are rejected at the boundary (`dateStringSchema`); money is integer minor units with no float math; no `parseFloat` for quantity arithmetic.

## Tables (`tanstack-svelte`)
- No TanStack Table v8 API. Direct headless library imports are a lint error: check only that no PR disables the rule or sets `allowHeadlessUi` outside `packages/ui`.
- No hand-built table: `DataTable` and its parts, or the static table primitives; no raw `<table>` with ad-hoc classes.
- Parent owns all table state; `data` and state slices passed as getters; `autoResetAll` stays `false`; one app-wide feature set.
- Columns via `createDataTableColumnHelper` and `columnHelper.columns([...])`, layout in `meta`; refetch cue through `isFetching`, empty text through `labels.empty`, first load through the page's `Skeleton`.

## Forms (`superforms`)
- Form built in `use-<name>-form.svelte.ts`, `SPA: true`, `defaults` and `validators` from the same schema (`domain/<feature>.schema.ts`, `satisfies`).
- `onUpdate` calls `mutateAsync`, sets `message` on success and every failure, maps validation details with `applyServerErrors`; no `invalidateQueries` in the form hook.
- Component renders `message` (read inside `untrack`); create/edit reseeded from an effect on `open` via `form.reset({ data })`.
- Every field in `FormField` (groups: `Label`/`HelperText` with `aria-describedby`), with `id`, `name`, `bind:value`, `invalid`; money through the currency input, never a float text field.
- Redirect targets only same-origin relative paths, wrapped with `resolve()`.

## Interaction states (`interaction-states`)
- Data-bound views branch `isError`, then `isPending`, then empty, then populated; the error shows the real message; loading is a shaped `Skeleton` or `Spinner`.
- Submit and mutation buttons use `isLoading` (`$submitting` or `mutation.isPending`); `disabled` and the loading indicator read the same signal; mutation errors shown, never swallowed.
- Custom interactive elements keep a visible `focus-visible` ring (`FOCUS_RING`); disabled controls stay mounted; no interactive styling without behavior.

## Components in `packages/ui` (`cva-tailwind`)
- Variants with `cva` in `<name>.variants.ts`, merged with `cn()`; component, variants, and `index.ts` export split; consumers' `class` only for outer layout.
- Tokens and roles from the theme, no raw palette colors; text uses `<tone>-text` roles, never `<tone>-solid`.

## Styling (`svelte-tailwind`, markup and styles)
- No hex, raw palette class, or hand-written `dark:` pair; no `tailwind.config.js`; generated token blocks not hand-edited.
- Density tokens before raw spacing (`gap-tight|cozy|loose`, `p-compact|surface`); pages add no page padding.
- `text-sm` is the floor, no arbitrary text size, no `font-bold`; `font-mono` only for code and numeric alignment; table numbers right-aligned `tabular-nums`.
- `rounded-md` controls, `rounded-lg` containers; shadow only on floating surfaces; motion 150 to 200 ms; filled background only for primary or danger actions.
- No `@apply`; `<style>` only for third-party overrides or animations; arbitrary values only when no token fits; `cn()`/`cva()` for conditional classes; Tailwind v4 syntax (`font-bold!`, `bg-(--var)`).

## Tests (`svelte-testing`)
- Suffix picks the suite: `.spec.ts` (Node), `.svelte.spec.ts` (browser), `.stories.svelte`, `.e2e.ts`. Decision logic sits in `.ts` and is tested in Node.
- Fakes are injected, never `vi.mock`; non-trivial component setup uses a `*.demo.svelte` harness.
- A bug fix keeps a test that failed before it; assertions check what the user sees (`getByRole`, `exact: true` for prefix names).
- Guards and redirects need an e2e test, which logs in inside the test (mock session is memory only).
- Run one file: `pnpm exec vitest run <path> --project <server|client|storybook> --reporter=dot`. Client tests timing out on click: build `@seduhan/design-tokens` first.
