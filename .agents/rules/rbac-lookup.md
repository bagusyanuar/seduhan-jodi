---
description: RBAC with per-outlet roles and permission codes; admin endpoints decoupled from minimal /lookup endpoints; Fiber route order.
trigger: glob
globs: "**/delivery/**/*.go,**/domain/**/*.go,**/infrastructure/**/*.go,**/platform/middleware/**,**/migrations/**"
paths:
  - "**/delivery/**/*.go"
  - "**/domain/**/*.go"
  - "**/infrastructure/**/*.go"
  - "**/platform/middleware/**"
  - "**/migrations/**"
---

# RBAC & Lookup Endpoints

Implementation recipe: `rbac-lookup` skill.

## 1. Roles (F&B)
Roles are assigned **per outlet** unless marked company-wide (the Yuli system has no outlets, so its roles are company-wide). Final matrix: PRD of each feature; built-in roles: Office PRD, feature `ROL`.

| Role | Scope | Typical access |
|---|---|---|
| `DEVELOPER` | System | Technical support account; **no bypass**, permissions granted explicitly like any role; hidden from every lookup |
| `OWNER` | Company | Everything, cross-outlet reports |
| `ADMIN` | Company | Master data, users, roles, configuration |
| `FINANCE` | Company | Journals, AP/AR, tax, financial reports, cost data |
| `HR` | Company | Employees, attendance, leave, payroll |
| `OUTLET_MANAGER` | Outlet | Outlet operations, reports, stock approvals |
| `SUPERVISOR` | Outlet | Void, refund, discount approval, bill takeover, shift close |
| `CASHIER` | Outlet | Orders, payments, own shift |
| `WAITER` | Outlet | Table orders only, no payments |
| `KITCHEN` | Outlet | KDS: order item status |
| `WAREHOUSE` | Outlet / warehouse | Goods receipt, transfers, stock opname |
| `PURCHASING` | Company (Yuli) | Suppliers, purchase orders, purchase returns |
| `SALES_ADMIN` | Company (Yuli) | Customers, price lists, sales orders, invoices |

## 2. Permissions
- Every authenticated route uses `guard.Auth()`. Read identity and scope from `middleware.SubjectFrom(c)` or `pkg/contextutil`, never from the request.
- Endpoints check **permission codes** `<module>.<resource>.<action>` (`catalog.menu_item.update`, `sales.order.void`, `procurement.purchase_order.approve`), never role names. No role skips the check; the Owner role simply holds every permission, including new ones.
- Roles and permissions belong to one system (ADR-0010). Built-in roles per system and admin-defined roles: Office PRD, feature `ROL`.
- New permission codes are seeded in the module's migration and removed in its `.down.sql`.

## 3. Lookup Endpoints
Operational screens need dropdown data without admin access.
- Path: `GET /api/v1/<resources>/lookup`, authenticated, no admin permission.
- **Payload allowlist:** `id`, display label (`name`), and required operational fields (`code`, `sku`, `uom`). **Forbidden:** password/PIN hashes, contact PII, cost prices, HPP, margins, audit metadata.
- Active records only by default; exclude `DEVELOPER` users.
- Scoped to the caller's company, plus the outlet or location for outlet-level and stock data (`multi-outlet.md`; the warehouse system has no outlets). Paginated with `search`.

## 4. Fiber Route Order
Register static routes **before** parameterized ones, or `/:id` captures `lookup`:

```go
group.Get("", h.List)
group.Get("/lookup", h.GetLookup)
group.Get("/:id", h.GetByID)
```
