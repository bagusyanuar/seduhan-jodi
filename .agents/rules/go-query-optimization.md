---
description: GORM query performance. No N+1, mandatory pagination, explicit columns, context propagation, outlet-scoped indexes.
trigger: glob
globs: "**/*.go"
paths:
  - "**/*.go"
---

# Query Optimization Guidelines

Guidelines for high-performance GORM database interactions.

## 1. Avoid N+1 Queries (Batch Fetching)
*   **NEVER** query related records in a loop (N+1 queries).
*   For cross-module relations, collect foreign IDs in a slice, call `GetByIDs(ctx, ids)` once, and build an in-memory map:
    ```go
    // In Usecase:
    userIDs := make([]string, 0, len(orders))
    for _, o := range orders {
        userIDs = append(userIDs, o.UserID)
    }
    users, err := s.deps.Users.GetByIDs(ctx, companyID, unique(userIDs))
    userMap := toMap(users)
    ```

## 2. Mandatory Pagination & Scopes
*   List endpoints **MUST** use pagination. Never return unbounded result sets (`SELECT * FROM table`).
*   **Delivery** parses with `response.ParsePagination(c)` (clamps `page` and `per_page`, default 20, max 100) and maps the result into a `domain` type (`domain.ListParams` in `org`). `domain`, `usecase`, and repositories never take `response.PaginationParams`.
*   **Repository:** filter by scope, apply the filters, `Count` on that same query, then order and apply `Offset(params.Offset()).Limit(params.PerPage)`.
*   `sort_by` is mapped through an allowlist of columns, with `id` as the tiebreaker.
*   Reference: `List` in `modules/org/infrastructure/user_repo.go`. Copy its shape.

## 3. Explicit Column Selection
*   Avoid `SELECT *`. Explicitly specify columns needed using `.Select("id", "name", "price", ...)` to reduce memory allocation and database I/O.

## 4. Context and Transaction Propagation
*   Get the connection with `trx.GetDB(ctx, r.db).WithContext(ctx)` (`org` wraps it as `dbWithContext`). Never query on `r.db` directly: the query would run outside the caller's transaction.
*   If an HTTP client disconnects or times out, the database query will be promptly aborted.

## 5. No Arbitrary Pagination Limit Hacks for Cross-Module Filtering
*   **NEVER** pass an arbitrary large `PerPage` (e.g. `domain.ListParams{Page: 1, PerPage: 10000}`) to a paginated `List(...)` repository method to fetch all matching IDs or records for cross-module filtering.
*   Instead:
    1. Add a dedicated lightweight ID-projection method (e.g. `SearchIDs(ctx, companyID, filter)` using `Pluck("id")`) or minimal-column projection (e.g. `ListBalances` selecting only `id`, `item_id`, `qty_on_hand`).
    2. Filter and paginate IDs/records **before** enriching with `GetByIDs(...)` so only the single requested page is enriched.

## 6. Outlet Scope
*   Every query on outlet-level data filters by `outlet_id` from the authenticated scope (see `multi-outlet.md`), and composite indexes lead with `outlet_id`.
