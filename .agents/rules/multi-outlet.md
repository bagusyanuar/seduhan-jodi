---
description: Multi-outlet scoping. Operational data carries outlet_id; queries, permissions, and sync are scoped by outlet.
trigger: always_on
---

# Multi-Outlet Scoping

Seduhan Jodi serves an F&B business with **multiple outlets**. Scope is part of the data model from day one, not a later migration.

> The exact hierarchy (company, brand, outlet, central kitchen) is confirmed in `docs/product/overview.md`. Until then, assume **company → outlet**.

## 1. Which Tables Carry Scope
- **Outlet-level operational data MUST have `outlet_id`** (NOT NULL, FK to `org.outlets`): orders, bills, payments, shifts, cash movements, tables, stock balances, stock movements, attendance, devices.
- **Company-level master data** (menu items, recipes, suppliers, chart of accounts, employees) carries `company_id`. Outlet-specific overrides (price, availability) live in separate `*_outlet` tables with `outlet_id`.
- When unsure whether an entity is company- or outlet-level, stop and ask; do not guess.

## 2. Queries
- Every repository query on outlet-level data MUST filter by the outlet scope from the authenticated context.
- **Never trust a client-supplied `outlet_id`** without checking that the user (or device) has access to that outlet.
- Composite indexes start with the scope column: `(outlet_id, status)`, `(outlet_id, created_at)`.
- Cross-outlet reports (owner, finance) use explicit, permission-guarded queries, never an unscoped default.

## 3. Permissions
- Role assignments are per outlet: a user may be a cashier at outlet A and a supervisor at outlet B.
- Company-wide roles (owner, finance, HR) are explicit, not implied by the absence of an outlet.

## 4. Offline Sync
- PowerSync sync rules bucket data by `outlet_id`. A tablet only receives data for the outlet its device is registered to. See `offline-sync.md`.
