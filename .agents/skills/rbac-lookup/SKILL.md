---
name: rbac-lookup
description: >-
  Implement permission-guarded endpoints and minimal, scope-filtered /lookup endpoints for UI
  dropdowns, including permission seeding. Use when adding authorization checks, permission codes,
  or combobox/reference endpoints.
---

# RBAC & Lookup Implementation

Constraints (roles, payload allowlist, route order): `rbac-lookup.md` rule. This skill is the recipe.

## 1. Adding a Lookup Endpoint

The working example is the role lookup in `modules/org` (`delivery/role_routes.go`, `delivery/role_handler.go`). Copy its shape.

### Usecase
`org` needs no lookup method on the repository: `role.Service.Lookup` reuses `List` with an active-status filter and maps to a minimal `LookupItem`.

```go
roles, total, err := s.deps.Roles.List(ctx, companyID, domain.RoleFilter{
    Status: domain.RoleStatusActive,
    Search: search,
}, params)
// map each row to LookupItem{ID, Name, Code}
```

The scope ID is always an explicit argument. When the table is wide or holds sensitive columns, add a repository method that selects the allowlisted columns only, with the same scope, active filter, `Count`, and pagination.

Users lookup additionally excludes `DEVELOPER`; in the cafe system it also filters to staff assigned to the caller's outlet.

### Delivery
The handler maps to a `<Entity>LookupItemResponse` DTO with allowlisted fields only, and answers with `response.SuccessWithMeta`.

```go
roles := api.Group("/roles", deps.Guard.Auth())
// Static route must be registered before parameterized /:id.
roles.Get("/lookup", h.Lookup) // authenticated only
roles.Get("", deps.Guard.RequirePermission("org.role.view"), h.List)
roles.Get("/:id", deps.Guard.RequirePermission("org.role.view"), h.Get)
```

### Spec
Document the endpoint in the module's spec file (`api-spec/modules/<module>.yaml` or `<module>/<feature>.yaml`) with the minimal schema (`add-endpoint` skill).

## 2. Adding Permission Codes
1. Choose codes `<module>.<resource>.<action>`: CRUD (`view`, `create`, `update`, `delete`) plus domain actions (`sales.order.void`, `sales.order.refund`, `inventory.stock_count.finalize`), each with an Indonesian label and group for the role editor (Office feature `ROL`).
2. Seed them in the module migration with `ON CONFLICT (code) DO NOTHING`, delete them in `.down.sql` (`db-migration` skill).
3. Guard routes with `guard.RequirePermission("<code>")`, after `guard.Auth()`. Inside `org` the guard is `deps.Guard`; another module resolves it with `platform.Resolve[*middleware.Guard](app.Services)`. There is no checker to wire per module.
4. Permission checks are outlet-aware: `Auth` resolves the subject's access **for the outlet in scope** (`modules/org/usecase/access`).
5. Update the role/permission matrix in the module PRD.

## 3. Approval Actions (POS)
Actions needing a supervisor (void, refund, discount above threshold, bill takeover):
- Request carries the approver's user ID and PIN verification result (verified on device offline, re-verified on upload when possible).
- Server checks the approver holds the permission at that outlet.
- Write an audit entry: requester, approver, device, reason, before/after values.
