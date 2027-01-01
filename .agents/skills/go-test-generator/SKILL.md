---
name: go-test-generator
description: >-
  Generate clean, robust unit and integration tests for Clean Architecture + DDD Go backends.
  Use when writing unit tests for usecases with mocks, HTTP delivery handler tests with Fiber,
  or table-driven tests.
---

# Go Test Generator Playbook

This skill provides patterns, recipes, and best practices for writing comprehensive tests in this Clean Architecture & DDD codebase.

---

## 1. Testing Philosophy & Test Pyramid

* **Usecases (Layer 2)**: **Top Priority**. Pure unit tests with mocked domain repository interfaces. Fast, isolated, zero database dependency.
* **Delivery Handlers (Layer 4)**: Test HTTP binding, request validation DTOs, and HTTP status code mappings using Fiber's in-memory `app.Test(...)`.
* **Domain (Layer 1)**: Test pure business methods, constructors, and validation functions.
* **Infrastructure (Layer 3)**: Integration tests against real PostgreSQL (e.g. test database or testcontainers).

---

## 2. Usecase Unit Testing (Handwritten Fakes)

Usecases depend only on interfaces, so tests pass in-memory fakes. No mock generator. The reference is `modules/org/usecase/role/service_test.go`:

* One fake per interface (`memRoleRepo`, `recordedAudit`) that behaves like the real one: filters by company scope, returns the same sentinel errors, paginates.
* A `fakeTx` whose `Execute` just calls `fn(ctx)`.
* One `setupTestService(t)` helper that seeds data, injects a fixed `Now`, and returns the service with the fakes to assert on.
* `require` for preconditions, `assert` for the behavior under test.
* Test names name the business rule (`TestBR_CORE_ORG_024_OwnerOnlyGrants`) when there is one, otherwise `Test<Struct>_<Method>_<Scenario>`.

### 2.1 Table-Driven Usecase Test

```go
func TestRoleService_Create(t *testing.T) {
    tests := []struct {
        name        string
        input       role.CreateInput
        callerOwner bool
        wantErr     error
    }{
        {name: "creates a custom role", input: role.CreateInput{Name: "Checker", PermissionCodes: []string{"inventory.item.view"}}},
        {name: "rejects a taken name", input: role.CreateInput{Name: "Admin"}, wantErr: domain.ErrRoleNameTaken},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            svc, _, _, aud, companyID, actorID := setupTestService(t)

            detail, err := svc.Create(context.Background(), companyID, actorID, tt.callerOwner, tt.input)

            if tt.wantErr != nil {
                require.ErrorIs(t, err, tt.wantErr)
                assert.Empty(t, aud.entries)
                return
            }
            require.NoError(t, err)
            assert.Equal(t, tt.input.Name, detail.Name)
            assert.Len(t, aud.entries, 1)
        })
    }
}
```

Tests that need PostgreSQL skip when `TEST_DATABASE_URL` is unset and create their own database (`openIsolatedGormDB` in `modules/org/setup_test.go`). A fake cannot prove locking, unique constraints, or transaction rollback; test those there.

---

## 3. Delivery / HTTP Handler Testing (Fiber v3)

Mount the module's real routes on a Fiber app with stub repositories, a generated JWT key, and a stub access resolver, then call `app.Test(req)`. This also proves route order and permission guards. The reference is `setupRoleTestApp` in `modules/org/delivery/role_handler_test.go`.

```go
app, token, existingID, _ := setupRoleTestApp(t, middleware.Access{
    Active:      true,
    Permissions: map[string]struct{}{},
})

req := httptest.NewRequest(http.MethodGet, "/api/v1/roles/"+existingID, nil)
req.Header.Set("Authorization", "Bearer "+token)
resp, err := app.Test(req)
require.NoError(t, err)
assert.Equal(t, http.StatusForbidden, resp.StatusCode)
```

Cover per endpoint: the guard (401, 403), validation (422), each mapped sentinel error, and the success envelope.

---

## 4. Test Execution & Coverage Commands

```bash
# Run all unit tests
go test ./...

# Run unit tests with verbosity and race detector
go test -v -race ./...

# Run tests with coverage summary
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out

# View HTML coverage report
go tool cover -html=coverage.out -o coverage.html
```

---

## 5. Testing Checklist

Before completing any test task:
- [ ] Do test names name the business rule (`TestBR_CORE_ORG_024_OwnerOnlyGrants`) when there is one, otherwise `Test<Struct>_<Method>_<Scenario>`?
- [ ] Are tests isolated (no shared mutable state across test cases)?
- [ ] Are errors asserted using `assert.ErrorIs(t, err, domain.ErrExpected)` instead of checking raw error strings?
- [ ] Is logger instantiated with `zap.NewNop()` for fast, clutter-free test output?
- [ ] Did `go test -race ./...` run without any data race warnings?
