---
description: Go error handling. Sentinel errors, wrapping, infrastructure translation, HTTP mapping in delivery, no panics.
trigger: glob
globs: "**/*.go"
paths:
  - "**/*.go"
---

# Error Handling Guidelines

Proper error handling is critical for security, observability, and client reliability.

## 1. Domain & Usecase Layers (Business Logic)
*   **Custom Sentinel Errors**: Define sentinel errors in `domain/errors.go` or `usecase/`:
    ```go
    var (
        ErrUserNotFound     = errors.New("user not found")
        ErrEmailAlreadyUsed = errors.New("email already in use")
    )
    ```
*   **Zero HTTP Coupling**: The Domain and Usecase layers must **never** reference HTTP status codes or Fiber packages. Return plain Go `error`.
*   **Wrapping**: Use `fmt.Errorf("context message: %w", err)` to wrap underlying technical errors.

## 2. Infrastructure Layer (Database)
*   Translate database technical errors (e.g. `gorm.ErrRecordNotFound`) into domain sentinel errors:
    ```go
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, domain.ErrUserNotFound
    }
    ```
*   Do not leak raw SQL syntax or database errors to higher layers.

## 3. Delivery Layer (Fiber Handlers)
*   **Inspect and Map**: The Handler maps domain errors to HTTP status codes and machine-readable error codes:
    ```go
    if errors.Is(err, domain.ErrUserNotFound) {
        return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", "User tidak ditemukan")
    }
    if errors.Is(err, domain.ErrEmailAlreadyUsed) {
        return response.Fail(c, fiber.StatusConflict, "EMAIL_TAKEN", "Email sudah dipakai user lain")
    }
    return err // unknown errors go to the platform error handler: 500 INTERNAL_SERVER_ERROR, logged with the request ID
    ```
*   **Standard Envelope**: Always use `pkg/response.Fail` or `pkg/response.FailWithDetails`.
*   **User-facing message (hybrid rule, `docs/architecture/web-foundation.md` section 7.1)**: `message` is shown to the user as-is by the web and Flutter apps, so it is **Indonesian, short, and actionable** ("Email sudah dipakai user lain"). Never pass `err.Error()`, SQL text, stack traces, IDs of other companies, or English library messages. Machine-readable data goes in `details` (for example `locked_until`).
*   **Codes**: `code` is a stable UPPER_SNAKE string from the module contract's error table; clients branch on `code`, never on `message`. Field-level problems use `VALIDATION_ERROR` (422) with `details` keyed by the field **path** (JSON names joined by dots, array indices as numbers, no root struct name: `items.0.unit_price`, built from `FieldError.Namespace()`) and messages **without the field name** ("wajib diisi", "minimal 8 karakter"); a business rule tied to one field keeps its own code (`EMAIL_TAKEN`, `CURRENT_PASSWORD_WRONG`) so the client can place it under that field.
*   **5xx**: never write a 5xx response by hand; return the error and let the platform handler answer `INTERNAL_SERVER_ERROR` (the client shows its own text plus the `X-Request-ID`).

## 4. Panics
*   Do not use `panic()` for control flow.
*   Ensure Fiber's `recover.New()` middleware is active to prevent unhandled runtime panics from crashing the server.
