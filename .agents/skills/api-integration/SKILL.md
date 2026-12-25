---
name: api-integration
description: >-
  Wire a backoffice feature to the Go API through the generated client in @seduhan/api-client:
  envelope and error shapes, parseApiResponse with generated Zod schemas, server-driven pagination
  with TanStack Table, outlet-scoped requests, mock parity, and the $effect self-loop trap.
  Use when writing a repository.impl, flipping a MOCK_FLAGS entry to false, or wiring search/sort/pagination.
---

# API Integration (Backoffice)

Contract source of truth: `api-spec/` (`api-contract.md`). Envelope: `go-response.md`. Layering: `feature-architecture` skill.

## 1. The Spec Is the Contract
- Types and response schemas come from `@seduhan/api-client`, generated from `api-spec/`. If the API returns something the spec does not describe, that is a **backend or spec bug**: fix the spec (and the Go handler), regenerate, never patch the frontend type.
- If the endpoint is not in the spec yet, follow the `add-endpoint` skill first. Until it lands, work against the mock repository.

## 2. Envelope and Errors
Success: `{ success: true, message?, data, meta? }`, where list endpoints carry `meta.pagination` `{ page, per_page, total_data, total_pages }`.
Error: `{ success: false, data: null, error: { code, message, details? } }`. Error fields are **nested under `error`**.

- `src/lib/shared/infrastructure/api/api-schema.ts` defines the envelope schema (`data: z.unknown()`, validated in a second step) and:
  - `parseApiResponse(schema, raw)` for single resources (discards meta)
  - `parseApiResponseWithMeta(schema, raw)` for lists (`{ data, meta }`)
- The error mapper reads `response.data.error.{code,message,details}` and maps codes to `AppError` subclasses (`UnauthorizedError`, `ForbiddenError`, `NotFoundError`, `ValidationError`, `ConflictError`). Show the backend's message; do not replace it with a generic string.
- `VALIDATION_ERROR` details map back onto form fields (`superforms` skill).

## 3. Repository Impl

```ts
import { menuItemDtoSchema, type MenuItemListParamsDto } from '@seduhan/api-client';

export class MenuItemRepositoryImpl implements MenuItemRepository {
  async list(params: MenuItemListParams): Promise<Result<PaginatedResult<MenuItem>>> {
    return safeApiCall(async () => {
      const response = await apiClient.get('/menu-items', { params: toListQuery(params) });
      const { data, meta } = parseApiResponseWithMeta(z.array(menuItemDtoSchema), response.data);
      return { items: data.map(mapMenuItemDtoToEntity), meta: mapPaginationMeta(meta) };
    });
  }
}
```

- `apiClient` is the shared HTTP client: base URL, bearer token, refresh-token queue, and the **active outlet header/param** injected from the org store. It knows nothing about routing; a dead session is reported through an unauthorized handler the auth store registers.
- If the generator emits typed functions instead of a raw client, call those; the validate → map steps stay the same.

## 4. Server-Driven Lists
- Search, sort, and pagination are query params (`search`, `sort_by`, `sort_order`, `page`, `per_page`). Use the shared `ListParams<TSortField>` and `PaginatedResult<T>` from `src/lib/shared/domain/types/pagination.ts`.
- TanStack Table: `manualSorting`, `manualPagination`, `rowCount` from `meta.totalData`. Disable sorting on columns the endpoint cannot sort (`enableSorting: false`).
- Debounce search before it reaches the query key.
- `placeholderData: keepPreviousData` keeps rows visible during refetch; show an `isFetching` cue (`interaction-states`).
- Key queries on the full params (and active outlet); invalidate on the `lists()` prefix after mutations.
- Dropdowns use the entity's `/lookup` endpoint (`rbac-lookup.md`), not the admin list.

## 5. Changing a Signature
Before changing a repository or use-case signature, find other consumers:

```sh
grep -rn "menuItemUseCases\." apps/*/src packages/domain --include="*.ts" --include="*.svelte"
```

## 6. Mock Parity
When the real repository changes params or return shape, update `<feature>.repository.mock.ts` to match (search/sort/paginate the in-memory seed, same errors). `MOCK_FLAGS` can flip back to the mock at any time.

## 7. The `$effect` Self-Loop Trap
An effect that writes a `$state` must not read it outside `untrack`, including through a spread:

```ts
// WRONG: reads and writes `pagination`, loops forever
$effect(() => {
  void debouncedSearch;
  pagination = { ...pagination, pageIndex: 0 };
});

// RIGHT
$effect(() => {
  void debouncedSearch;
  untrack(() => {
    if (pagination.pageIndex !== 0) pagination = { ...pagination, pageIndex: 0 };
  });
});
```

## Checklist
- [ ] Types and response schemas imported from `@seduhan/api-client`; no hand-written DTOs
- [ ] Lists use `parseApiResponseWithMeta`, others `parseApiResponse`
- [ ] Error path reads `error.{code,message,details}`
- [ ] Requests carry the active outlet; outlet-level query keys include it
- [ ] Table wired for server-side sort/pagination; search debounced
- [ ] Other consumers checked after signature changes; mock updated
- [ ] No `$effect` reads the state it writes outside `untrack`
- [ ] `check`, `lint`, and server-project tests pass for `@seduhan/backoffice`
