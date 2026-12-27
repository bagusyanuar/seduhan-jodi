---
name: rbac-lookup
description: >-
  Implement permission-guarded endpoints and minimal, outlet-scoped /lookup endpoints for UI
  dropdowns, including permission seeding. Use when adding authorization checks, permission codes,
  or combobox/reference endpoints.
---

# RBAC & Lookup Implementation

Constraints (roles, payload allowlist, route order): `rbac-lookup.md` rule. This skill is the recipe.

## 1. Adding a Lookup Endpoint

### Domain
```go
// MenuItemLookup is the minimal projection for dropdowns.
type MenuItemLookup struct {
    ID   string
    Name string
    SKU  string
}

type MenuItemLookupFilter struct {
    Search     string
    CategoryID *string
}

type MenuItemRepository interface {
    // ...
    GetLookup(ctx context.Context, scope Scope, filter MenuItemLookupFilter, params response.PaginationParams) ([]*MenuItemLookup, int64, error)
}
```

### Infrastructure
```go
func (r *menuItemRepository) GetLookup(ctx context.Context, scope domain.Scope, f domain.MenuItemLookupFilter, p response.PaginationParams) ([]*domain.MenuItemLookup, int64, error) {
    q := r.db.WithContext(ctx).
        Model(&MenuItemModel{}).
        Select("id", "name", "sku").
        Where("company_id = ?", scope.CompanyID).
        Where("is_active = ?", true)

    if f.CategoryID != nil {
        q = q.Where("category_id = ?", *f.CategoryID)
    }
    if f.Search != "" {
        q = q.Where("name ILIKE ?", "%"+f.Search+"%")
    }

    var total int64
    if err := q.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    var models []MenuItemModel
    if err := q.Order("name ASC").Offset(p.Offset()).Limit(p.PerPage).Find(&models).Error; err != nil {
        return nil, 0, err
    }

    out := make([]*domain.MenuItemLookup, len(models))
    for i, m := range models {
        out[i] = &domain.MenuItemLookup{ID: m.ID, Name: m.Name, SKU: m.SKU}
    }
    return out, total, nil
}
```

Users lookup additionally excludes `DEVELOPER` and filters to staff assigned to the caller's outlet.

### Usecase
Map to a `LookupResponse` DTO containing only allowlisted fields.

### Delivery
```go
group := api.Group("/menu-items", middleware.Auth(jwtManager))
group.Get("", middleware.RequirePermission(permChecker, "catalog.view"), h.List)
group.Get("/lookup", h.GetLookup) // authenticated only
group.Get("/:id", middleware.RequirePermission(permChecker, "catalog.view"), h.GetByID)
```
Return with `response.SuccessWithMeta`.

### Spec
Document the endpoint in the module's spec file (`api-spec/modules/<module>.yaml` or `<module>/<feature>.yaml`) with the minimal schema (`add-endpoint` skill).

## 2. Adding Permission Codes
1. Choose codes `<module>.<resource>.<action>`: CRUD (`view`, `create`, `update`, `delete`) plus domain actions (`sales.order.void`, `sales.order.refund`, `inventory.stock_count.finalize`), each with an Indonesian label and group for the role editor (Office feature `ROL`).
2. Seed them in the module migration with `ON CONFLICT (code) DO NOTHING`, delete them in `.down.sql` (`db-migration` skill).
3. Handlers accept `permChecker middleware.PermissionChecker`, wired with the RBAC usecase in bootstrap.
4. Permission checks are outlet-aware: the checker resolves the user's roles **for the outlet in scope**.
5. Update the role/permission matrix in the module PRD.

## 3. Approval Actions (POS)
Actions needing a supervisor (void, refund, discount above threshold, bill takeover):
- Request carries the approver's user ID and PIN verification result (verified on device offline, re-verified on upload when possible).
- Server checks the approver holds the permission at that outlet.
- Write an audit entry: requester, approver, device, reason, before/after values.
