---
description: Go naming conventions for files, packages, structs, interfaces, methods, DTOs, and error codes.
trigger: glob
globs: "**/*.go"
paths:
  - "**/*.go"
---

# Naming Convention Guidelines

Consistency in naming across all layers prevents confusion and reduces cognitive overhead.

## 1. Directory and File Names
*   **Lowercase with Underscore (snake_case)**: All Go files must be named using snake_case (e.g., `user_repository.go`, `auth_handler.go`, `order_usecase.go`).
*   **Package Names**: Short, concise, lowercase, single word where possible (e.g., `domain`, `usecase`, `infrastructure`, `delivery`).
*   **Module Directories**: Singular noun for domain modules (`sales`, `catalog`, `inventory`, `procurement`, `finance`, `hr`, `org`).

## 2. Struct and Interface Naming
*   **Entities**: Singular noun in PascalCase (e.g., `User`, `Order`, `Product`).
*   **Repository Interfaces**: Suffix with `Repository` in `domain/` (e.g., `UserRepository`, `OrderRepository`).
*   **Repository Implementations**: Unexported struct in `infrastructure/` (e.g., `userRepository`, `orderRepository`) exposed via constructor `NewUserRepository(db *gorm.DB) domain.UserRepository`.
*   **Usecases**: one package per feature, `usecase/<feature>/` (e.g. `usecase/role`). The type is `Service`, built by `NewService(Deps)`; a feature with one operation may name the type after it. Follow the neighboring package in the module.
*   **Handler Struct**: Suffix with `Handler` in `delivery/` (e.g., `UserHandler`, `OrderHandler`).
*   **DTOs**:
    *   Requests: Suffix with `Request` (e.g., `CreateOrderRequest`, `LoginRequest`).
    *   Responses: Suffix with `Response` (e.g., `UserResponse`, `OrderResponse`).

## 3. Method Naming
*   **Repository**: Focus on data access actions:
    *   `GetByID(ctx, id)`
    *   `GetByIDs(ctx, ids)`
    *   `List(ctx, filter, pagination)`
    *   `Create(ctx, entity)`
    *   `Update(ctx, entity)`
    *   `Delete(ctx, id)`
*   **Usecase**: Focus on business verbs:
    *   `CreateOrder`, `CancelOrder`, `GetUserProfile`, `Login`, `RefreshToken`.
*   **Handler**: Focus on HTTP action:
    *   `Create`, `GetByID`, `List`, `Update`, `Delete`.

## 4. Sentinel Errors
*   Always prefix with `Err` in PascalCase (e.g., `ErrUserNotFound`, `ErrEmailAlreadyExists`, `ErrInvalidCredentials`).
*   Error codes in HTTP responses are stable uppercase snake_case strings from the module contract's error table (e.g., `"NOT_FOUND"`, `"EMAIL_TAKEN"`, `"INVALID_CREDENTIALS"`); messages follow `go-error-handling.md` section 3.
