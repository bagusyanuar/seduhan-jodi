---
description: Structured logging with Zap. Injected loggers, typed fields, never log secrets or PII.
trigger: glob
globs: "**/*.go"
paths:
  - "**/*.go"
---

# Structured Logging Guidelines

This project uses Uber's **Zap** logger wrapped in `pkg/logger`.

## 1. Dependency Injection for Loggers
*   Pass `*zap.Logger` into a usecase through its `Deps`:
    ```go
    type Deps struct {
        // repositories, trx.Manager, ...
        Log *zap.Logger
    }

    func NewService(deps Deps) *Service // a nil Log becomes zap.NewNop()
    ```
*   Do not use global `log.Println` or package-level singletons directly in business logic.

## 2. Structured Fields
*   Always use strongly typed Zap fields instead of `fmt.Sprintf`:
    ```go
    // Good:
    s.deps.Log.Error("failed to create order", zap.String("order_id", order.ID), zap.Error(err))

    // Bad:
    s.deps.Log.Error(fmt.Sprintf("failed to create order %s: %v", order.ID, err))
    ```

## 3. What NOT to Log
*   **NEVER** log raw passwords, access tokens, refresh tokens, credit card numbers, or PII.
*   Do not log expected validation errors (400, 422) as server errors.

## 4. Correlation Fields
*   Include `request_id`, `outlet_id`, and `user_id` (or `device_id` for POS uploads) when available. Event consumers include `event_id` and `event_type`.
