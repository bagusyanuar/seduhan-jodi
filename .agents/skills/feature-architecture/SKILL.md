---
name: feature-architecture
description: >-
  Clean Architecture + DDD layering for a backoffice feature in apps/<app>/src/features (entity, repository, form schema, DTO, mapper, mock, container, use-cases, store, query hooks, route). Use when creating a feature, wiring an endpoint into the backoffice, or deciding which layer a file belongs in.
---

# Feature Architecture (Backoffice)

Rules: `svelte-architecture.md`, `svelte-type-safety.md`, `svelte-naming.md`. API wiring details: `api-integration` skill. Forms: `superforms` skill. Paths are relative to the app root (`apps/warehouse/` or `apps/cafe/`). When a second app needs the same logic, move the non-UI layers to `packages/domain/<module>` (`svelte-architecture.md` section 7).

```
src/features/<feature>/
  domain/            pure; knows nothing about the outside world
  infrastructure/    DTOs + Zod schemas, apiClient calls, mappers; knows the backend
  application/       container, use-cases, store; orchestrates
  presentation/      pages, components, hooks, guards; renders
```

## Which Layer Does This File Go In

| The thing you are writing | Layer | Filename |
|---|---|---|
| Shape the UI works with | `domain` | `<feature>.entity.ts` |
| What the backend can do (contract) | `domain` | `<feature>.repository.ts` |
| Zod rules for a **form** | `domain` | `<feature>.schema.ts` |
| Hand-written DTOs + Zod response schemas | `infrastructure` | `<feature>.dto.ts` |
| DTO ↔ entity conversion | `infrastructure` | `<feature>.mapper.ts` |
| Real API calls (`@seduhan/web-core` `apiClient`) | `infrastructure` | `<feature>.repository.impl.ts` |
| Fake data for frontend-first work | `infrastructure` | `<feature>.repository.mock.ts` |
| Mock vs real choice | `application` | `<feature>.container.ts` |
| Operations the UI invokes | `application` | `<feature>.use-cases.ts` |
| Feature-wide reactive state | `application` | `<feature>.store.svelte.ts` |
| Route-level page | `presentation/pages` | `<Feature>Page.svelte` |
| Reused markup in the feature | `presentation/components` | `PascalCase.svelte` |
| Table column defs + its cells | `presentation/components/<subject>-table/` | `<subject>-table.columns.ts` |
| Query keys | `presentation/hooks` | `<feature>.query-keys.ts` |
| Mutations (create/update/delete + cache invalidation) | `presentation/hooks` | `use-<feature>-mutations.svelte.ts` |
| Page/form state | `presentation/hooks` | `use-<name>.svelte.ts` |
| Feature-specific redirect | `presentation/guards` | `<feature>.guard.ts` |

Register `<feature>.dto.ts` response schemas in the contract check against `api-spec/` (`pnpm turbo run contract`, ADR-0015).

## Build Order (inside out)

### 1. Entity (`domain/<feature>.entity.ts`)
The shape the UI wants, not the wire shape. Money is `number` (whole rupiah), quantities are decimal strings, timestamps are `Date`, and date-only values (PO date, due date) are `IsoDate` (`'YYYY-MM-DD'` string from `@seduhan/web-core`, `IsoDate | null` when optional; `docs/architecture/ui-form-inputs.md` section 6.1). Never turn a date-only value into a `Date`: `new Date('2026-12-30')` is midnight UTC and can show the previous day.

```ts
export interface MenuItem {
  id: string;
  name: string;
  categoryName: string;
  basePrice: number; // whole rupiah
  isActive: boolean;
  availableFrom: IsoDate | null; // date only
  updatedAt: Date;              // timestamp
}

export interface MenuItemInput {
  name: string;
  categoryId: string;
  basePrice: number;
  isActive: boolean;
  availableFrom: IsoDate | ''; // form value: '' when empty (optionalIsoDateSchema)
}
```

### 2. Repository contract (`domain/<feature>.repository.ts`)
Every method returns `Result<T>`; never throws.

```ts
export interface MenuItemRepository {
  list(params: MenuItemListParams): Promise<Result<PaginatedResult<MenuItem>>>;
  create(input: MenuItemInput): Promise<Result<MenuItem>>;
  update(id: string, input: MenuItemInput): Promise<Result<MenuItem>>;
  remove(id: string): Promise<Result<void>>;
}
export type MenuItemListParams = ListParams<'name' | 'created_at'>;
```

For outlet-level data (cafe), the repository sends the active outlet; the API client does not add it yet.

### 3. Form schema (`domain/<feature>.schema.ts`)
Pinned with `satisfies`; Indonesian messages. See `svelte-type-safety.md`.

### 4. Mapper (`infrastructure/<feature>.mapper.ts`)
Pure, both directions, with a `.mapper.spec.ts` in the `server` test project.

```ts
import { parseDateTime } from '@seduhan/web-core';
import type { MenuItemDto, MenuItemRequestDto } from './menu-item.dto';

export function mapMenuItemDtoToEntity(dto: MenuItemDto): MenuItem {
  return {
    id: dto.id,
    name: dto.name,
    categoryName: dto.category_name,
    basePrice: dto.base_price,
    isActive: dto.is_active,
    availableFrom: dto.available_from, // IsoDate stays a string (DTO checked by isoDateSchema)
    updatedAt: parseDateTime(dto.updated_at)
  };
}

export function mapMenuItemInputToDto(input: MenuItemInput): MenuItemRequestDto {
  return {
    name: input.name,
    category_id: input.categoryId,
    base_price: input.basePrice,
    is_active: input.isActive,
    available_from: input.availableFrom || null
  };
}
```

### 5. Repository impl (`infrastructure/<feature>.repository.impl.ts`)
Call → validate with the feature's Zod response schema → map, inside `safeApiCall`. Details in `api-integration`.

### 6. Mock (`infrastructure/<feature>.repository.mock.ts`)
Same behavioral contract as the real one (fails where it fails, filters/sorts/paginates the same way), with `delay()` so loading states show. Validate mock seeds with the same Zod schemas, and update the mock whenever the repository's params or return shape change.

### 7. `MOCK_FLAGS` + container
Add the feature to `src/lib/shared/infrastructure/di/mock-config.ts`, resolve it only in `application/<feature>.container.ts`.

### 8. Use-cases (`application/<feature>.use-cases.ts`)
Factory taking the repository, plus a pre-wired singleton. Pass-through is fine; it is the seam for later orchestration and for tests without `vi.mock`.

### 9. Store (only when feature-wide)
Only for state the whole feature or app shares (the `org` feature's session and active outlet are examples). Export the class and the singleton. Session-like state is tri-state; one-time hydration is single-flight.

### 10. Query keys, queries, and mutations (`presentation/hooks/`)
`apps/warehouse` has no outlets: never put an outlet in its keys. In `apps/cafe`, keys for outlet-level data also take the active outlet ID, before `params`.

```ts
export const menuItemKeys = {
  all: ['menu-item'] as const,
  lists: () => [...menuItemKeys.all, 'list'] as const,
  list: (params: MenuItemListParams) => [...menuItemKeys.lists(), params] as const
};
```

`createQuery` calls the use-case and throws on `Result.error`. A page's list state (query, table, dialogs) lives in `use-<feature>-page.svelte.ts`; the page component only composes. List pages use `createListState` and `listViewState` from `@seduhan/web-core` (with `createSvelteKitListUrl` from `$lib/shared/infrastructure/list-url.svelte`) so search, filters, sort, and page live in the URL and page size in `localStorage`. Values the template binds to are exposed as `get`/`set` pairs.

Every write goes through `createMutation`, one hook per feature. Each `mutationFn` calls the use-case and throws `Result.error` (an `AppError`), exactly like queries, and cache invalidation lives in the mutation's `onSuccess` so forms and buttons share it:

```ts
// presentation/hooks/use-menu-item-mutations.svelte.ts
function unwrap<T>(result: Result<T>): T {
  if (!result.success) throw result.error;
  return result.data;
}

export function useMenuItemMutations() {
  const queryClient = useQueryClient();
  const invalidateLists = () => queryClient.invalidateQueries({ queryKey: menuItemKeys.lists() });

  const create = createMutation(() => ({
    mutationFn: async (input: MenuItemInput) => unwrap(await menuItemUseCases.create(input)),
    onSuccess: invalidateLists
  }));
  const update = createMutation(() => ({
    mutationFn: async ({ id, input }: { id: string; input: MenuItemInput }) =>
      unwrap(await menuItemUseCases.update(id, input)),
    onSuccess: invalidateLists
  }));
  const remove = createMutation(() => ({
    mutationFn: async (id: string) => unwrap(await menuItemUseCases.remove(id)),
    onSuccess: invalidateLists
  }));

  return { create, update, remove };
}
```

- Call the hook during component or hook init (it uses context), never inside an event handler.
- Never set `retry` on a mutation (TanStack's default is 0): a retried POST can create twice. Safe repeats need an idempotency key designed in the spec.
- Invalidate the `lists()` prefix (and the `detail` key when the feature has one); do not hand-edit cached lists unless a design calls for optimistic updates.
- Forms call `mutateAsync` from `onUpdate` (`superforms` skill). Buttons outside a form (toggle status) call `mutate` and read `isPending` and `error` from the mutation. Inside `ConfirmDialog` (delete), return `mutateAsync` from `onConfirm` so the dialog can wait for it (`interaction-states` skill).

### 11. Route
`src/routes/(app)/<path>/+page.svelte` only renders the feature page via the `$features` alias. The `(app)` group's `+layout.ts` already guards authentication. Add the nav entry with its required permission.

## Never Create
- Server-only SvelteKit files (`+page.server.ts`, `hooks.server.ts`, form actions).
- Fetching in `+page.ts` / `+layout.ts`.
- Generated TypeScript DTOs or API clients; DTOs and response schemas are hand-written and checked against the spec (ADR-0015).
- `useMock` flags outside `MOCK_FLAGS`.
- Secrets in `VITE_*`.

## Verify
```sh
# <app> is warehouse or cafe; apps/cafe has no source code yet
pnpm --filter @seduhan/<app> run check
pnpm --filter @seduhan/<app> exec vitest run --project server
pnpm turbo run contract
```

- [ ] Repository methods return `Result`; responses pass through `parseApiResponse*` with the feature's Zod schemas
- [ ] Mapper covers both directions, has a spec, keeps money/quantities precise
- [ ] Use-case spec against a fake repository (success and error)
- [ ] Mock fails where the real one fails; `MOCK_FLAGS` entry added
- [ ] Outlet-level query keys include the active outlet
- [ ] Every write goes through `createMutation` in `use-<feature>-mutations.svelte.ts` (no `retry`, invalidation in `onSuccess`); no component or form hook calls a use-case directly
- [ ] Nav entry and actions gated by permission
- [ ] No `any`; route page only composes
