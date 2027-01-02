---
description: Standard JSON response envelope via pkg/response for every Fiber handler.
trigger: glob
globs: "**/delivery/**/*.go,**/pkg/response/**,packages/go-core/platform/*.go,**/platform/middleware/**"
paths:
  - "**/delivery/**/*.go"
  - "**/pkg/response/**"
  - "packages/go-core/platform/*.go"
  - "**/platform/middleware/**"
---

# HTTP Response Guidelines

All Delivery layer HTTP handlers **MUST** use `pkg/response`. Never call `c.JSON(fiber.Map{...})` directly.

## 1. Envelope Structure

```json
{
  "success": true,
  "message": "resource created successfully",
  "data": { ... },
  "meta": {
    "pagination": {
      "page": 1,
      "per_page": 20,
      "total_data": 50,
      "total_pages": 3
    },
    "summary": { ... }
  },
  "error": null
}
```

*   `data`: Always present in the payload.
*   `message`: Short human-readable summary (omitted if empty).
*   `meta`: Present on paginated list and lookup endpoints. Contains nested `pagination` and optional `summary`.
*   `error`: Present on failure (`{"code": "...", "message": "...", "details": { ... }}`). `message` is Indonesian and user-facing; see `go-error-handling.md` section 3.

## 2. Handler Helpers

*   `response.Success(c, statusCode, message, data)`: For single-item or non-paginated endpoints.
*   `response.SuccessWithMeta(c, statusCode, message, data, meta)`: For paginated list endpoints.
*   `response.Fail(c, statusCode, code, message)`: For mapped errors.
*   `response.FailWithDetails(c, statusCode, code, message, details)`: For validation failures with per-field errors.

## 3. List Endpoint Pattern

```go
func (h *UserHandler) List(c fiber.Ctx) error {
    sub, ok := middleware.SubjectFrom(c)
    if !ok {
        return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
    }

    params := response.ParsePagination(c)
    items, total, err := h.list.List(c.Context(), sub.CompanyID,
        domain.UserFilter{Search: strings.TrimSpace(c.Query("search"))},
        domain.ListParams{Page: params.Page, PerPage: params.PerPage, SortBy: params.SortBy, SortOrder: params.SortOrder},
    )
    if err != nil {
        return err // platform error handler answers 500 INTERNAL_SERVER_ERROR and logs it
    }
    // map items to response DTOs (out)

    meta := response.NewMeta(params.Page, params.PerPage, total)
    return response.SuccessWithMeta(c, fiber.StatusOK, "", out, meta)
}
```
