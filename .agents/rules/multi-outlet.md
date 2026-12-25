---
description: Multi-company and multi-outlet scoping. Data carries company_id, outlet data carries outlet_id, stock carries location_id; queries, permissions, and sync are scoped accordingly.
trigger: always_on
---

# Multi-Company and Multi-Outlet Scoping

The system serves **more than one company** under the same owner (ADR-0009): Seduhan Jodi (cafe, multiple outlets) and Yuli (B2B distributor, warehouse only, no outlets). Their data and books are never mixed. Scope is part of the data model from day one, not a later migration.

Hierarchy: **company → outlet** for sales and HR data, **company → location** for stock (a location is an outlet or a warehouse). Details: `docs/prd/overview.md`.

## 1. Which Tables Carry Scope
- **Every master and transaction table MUST have `company_id`** (NOT NULL). Data never crosses companies through foreign keys; inter-company links use `linked_company_id` plus events (ADR-0009).
- **Outlet-level operational data MUST have `outlet_id`** (NOT NULL, FK to `org.outlets`): orders, bills, payments, shifts, cash movements, tables, attendance, devices.
- **Stock data MUST have `location_id`** (NOT NULL, FK to `inventory.locations`): stock balances, stock movements, stock counts, and the destination of purchase orders and goods receipts (Seduhan Jodi outlets buy for themselves). Rows for an outlet location also store `outlet_id`.
- **Company-level master data** (items, menu items, recipes, suppliers, customers, chart of accounts, employees) carries `company_id`, with codes unique per company. Outlet-specific overrides (price, availability) live in separate `*_outlet` tables with `outlet_id`.
- When unsure whether an entity is company- or outlet-level, stop and ask; do not guess.

## 2. Queries
- Every repository query MUST filter by the company scope from the authenticated context, and by outlet or location scope for outlet-level and stock data.
- **Never trust a client-supplied `company_id`** either. A leak across companies is worse than across outlets because the businesses have different management.
- **Never trust a client-supplied `outlet_id`** without checking that the user (or device) has access to that outlet.
- Composite indexes start with the scope column: `(outlet_id, status)`, `(outlet_id, created_at)`, `(company_id, code)`.
- Cross-outlet and cross-company reports (owner, finance) use explicit, permission-guarded queries, never an unscoped default.

## 3. Permissions
- Role assignments are per outlet: a user may be a cashier at outlet A and a supervisor at outlet B.
- Company-wide roles (owner, finance, HR) are explicit, not implied by the absence of an outlet.
- Roles are granted per company. Access to a second company (e.g. the owner) is a separate, explicit grant.

## 4. Offline Sync
- PowerSync sync rules bucket data by `outlet_id`. A tablet only receives data for the outlet its device is registered to. See `offline-sync.md`.
