---
name: api-integration
description: >-
  Wire a backoffice feature to the Go API through @seduhan/web-core:
  hand-written DTOs and Zod schemas checked against api-spec, envelope and error shapes,
  parseApiResponse, server-driven pagination with TanStack Table, outlet-scoped requests,
  mock parity, and the $effect self-loop trap.
  Use when writing a repository.impl, flipping a MOCK_FLAGS entry to false, or wiring search/sort/pagination.
---

# API Integration (Backoffice)

Contract source of truth: `api-spec/` (`api-contract.md`). Envelope: `go-response.md`. Layering: `feature-architecture` skill.

## 1. The Spec Is the Contract
- DTO types and response Zod schemas are hand-written per feature in `infrastructure/<feature>.dto.ts` and verified against `api-spec/` via `pnpm turbo run contract` (ADR-0015). If the API returns something the spec does not describe, that is a **backend or spec bug**: fix the spec (and the Go handler), update the DTO schema, never patch around it silently.
- If the endpoint is not in the spec yet, follow the `add-endpoint` skill first. Until it lands, work against the mock repository.

## 2. Envelope and Errors
Success: `{ success: true, message?, data, meta? }`, where list endpoints carry `meta.pagination` `{ page, per_page, total_data, total_pages }`.
Error: `{ success: false, data: null, error: { code, message, details? } }`. Error fields are **nested under `error`**.

- `@seduhan/web-core` defines the envelope schema (`data: z.unknown()`, validated in a second step) and:
  - `parseApiResponse(schema, raw)` for single resources (discards meta)
  - `parseApiResponseWithMeta(schema, raw)` for lists (`{ data, meta }`)
- `mapApiError` (inside `safeApiCall`) maps by code first, then status, to `AppError` subclasses: `ValidationError`, `UnprocessableError`, `UnauthorizedError`, `ForbiddenError`, `NotFoundError`, `ConflictError`, `LockedError`, `ServerError` (with `requestId`), `NetworkError`, `ResponseShapeError` (`web-foundation.md` section 7.1).
- Messages are hybrid: show `error.message` as-is. The backend writes it in Indonesian; `mapApiError` already replaces it with local text for network, response-shape, 5xx, 429, and unknown errors. Never write your own generic string in a feature, and never branch on `message`: branch on `code` with `isErrorCode`.
- `CANCELED` errors (aborted requests) are never shown.
- `VALIDATION_ERROR` details map back onto form fields through `applyServerErrors` (`superforms` skill).

## 3. Repository Impl
The class takes the HTTP getter from the app's client (`apiClient` in `src/lib/shared/infrastructure/api.ts`, wired in the feature container as `() => apiClient.http`). Working example: `apps/warehouse/src/features/user/`.

```ts
list(params: UserListParams, filters?: UserListFilters): Promise<Result<PaginatedResult<User>>> {
	return safeApiCall(async () => {
		const response = await this.#http().get<unknown>('/users', {
			params: toListQuery(params, { status: filters?.status, role_id: filters?.roleId })
		});
		const { data, meta } = parseApiResponseWithMeta(userListResponseDto, response.data);
		return { items: data.map(mapUserListItemDtoToEntity), meta: mapPaginationMeta(meta) };
	});
}
```

- `createApiClient` (`@seduhan/web-core`) handles the base URL, bearer token, and refresh queue. It knows nothing about routing; a dead session is reported through `onSessionEnded`.
- Sending the active outlet with requests is **not built yet** (only `apps/cafe` needs it). Do not assume the client adds it.

## 4. Server-Driven Lists
- Search, sort, and pagination are query params (`search`, `sort_by`, `sort_order`, `page`, `per_page`). Use the shared `ListParams<TSortField>` and `PaginatedResult<T>` from `src/lib/shared/domain/types/pagination.ts`.
- TanStack Table: `manualSorting`, `manualPagination`, `rowCount` from `meta.totalData`. Disable sorting on columns the endpoint cannot sort (`enableSorting: false`).
- Debounce search before it reaches the query key.
- `placeholderData: keepPreviousData` keeps rows visible during refetch; show an `isFetching` cue (`interaction-states`).
- Query keys and invalidation: `feature-architecture` step 10.
- Dropdowns use the entity's `/lookup` endpoint (`rbac-lookup.md`), not the admin list. In `apps/warehouse`, wire `<Combobox serverSearch ... />` with `createLookup` (`$lib/shared/lookup/create-lookup.svelte.ts`) during component init: it enables the `createInfiniteQuery` only on first open, debounces `search` (300 ms, capped at 100 chars, empty search immediate), deduplicates pages, keeps `selected()` visible before opening on edit forms, and exposes `loadMore`, `retry`, and `setOpen` for `onLoadMore`, `onRetry`, and `onOpenChange`.

## 5. Changing a Signature
Before changing a repository or use-case signature, find other consumers:

```sh
grep -rn "menuItemUseCases\." apps/*/src packages/domain --include="*.ts" --include="*.svelte"
```

## 6. The `$effect` Self-Loop Trap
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
- [ ] DTO types and response Zod schemas in `infrastructure/<feature>.dto.ts` registered in contract check (`pnpm turbo run contract`); mock seeds validated with the same schemas
- [ ] Lists use `parseApiResponseWithMeta`, others `parseApiResponse`
- [ ] Error path reads `error.{code,message,details}`
- [ ] Outlet-level features (cafe): requests and query keys carry the active outlet
- [ ] Table wired for server-side sort/pagination; search debounced
- [ ] Other consumers checked after signature changes; mock updated
- [ ] No `$effect` reads the state it writes outside `untrack`
- [ ] `check`, `lint`, and server-project tests pass for the app you changed (`@seduhan/<app>`)
