---
description: Data scoping inside each system. Data carries company_id, outlet data carries outlet_id, stock carries location_id; queries, permissions, and sync are scoped accordingly. Yuli and Seduhan Jodi are separate systems with separate databases.
trigger: always_on
---

# Multi-Company and Multi-Outlet Scoping

The owner runs **two separate systems** from one codebase (ADR-0010): **Yuli** (B2B distributor, one warehouse, no outlets) and **Seduhan Jodi** (cafe chain, multiple outlets). Each system has its **own database and deployment**; their data is never in the same database. Inside each system, scope is part of the data model from day one, not a later migration.

Hierarchy inside a system: **company → outlet** for sales and HR data, **company → location** for stock (a location is an outlet in Seduhan Jodi, the warehouse in Yuli). Each system currently holds one company. Details: `docs/prd/overview.md`.

## 1. Which Tables Carry Scope
- **Every master and transaction table MUST have `company_id`** (NOT NULL), even though each system holds one company today.
- **Nothing links across systems** through foreign keys or shared tables. Documents that a future integration will connect (purchase orders, sales orders, shipments, invoices) carry a nullable `external_ref`, and suppliers/customers carry a nullable `partner_link` (ADR-0010).
- **Outlet-level operational data MUST have `outlet_id`** (NOT NULL, FK to `org.outlets`) in the Seduhan Jodi system: orders, bills, payments, shifts, cash movements, tables, attendance, devices.
- **Stock data MUST have `location_id`** (NOT NULL, FK to `inventory.locations`): stock balances, stock movements, stock counts, and the destination of purchase orders and goods receipts (Seduhan Jodi outlets buy for themselves). Rows for an outlet location also store `outlet_id`.
- **Company-level master data** (items, menu items, recipes, suppliers, customers, chart of accounts, employees) carries `company_id`, with codes unique per company. Outlet-specific overrides (price, availability) live in separate `*_outlet` tables with `outlet_id`.
- When unsure whether an entity is company- or outlet-level, stop and ask; do not guess.

## 2. Queries
- Every repository query MUST filter by the company scope from the authenticated context, and by outlet or location scope for outlet-level and stock data.
- **Never trust a client-supplied `company_id`** either.
- **Never trust a client-supplied `outlet_id`** without checking that the user (or device) has access to that outlet.
- Composite indexes start with the scope column: `(outlet_id, status)`, `(outlet_id, created_at)`, `(company_id, code)`.
- Cross-outlet reports (owner, finance) use explicit, permission-guarded queries, never an unscoped default. Reports across the two systems are not possible by query; they come with the phase 2 integration.

## 3. Permissions
- Role assignments are per outlet: a user may be a cashier at outlet A and a supervisor at outlet B.
- Company-wide roles (owner, finance, HR) are explicit, not implied by the absence of an outlet.
- Users exist per system. The owner has a separate account in each system.

## 4. Offline Sync
- PowerSync sync rules bucket data by `outlet_id`. A tablet only receives data for the outlet its device is registered to. See `offline-sync.md`.
