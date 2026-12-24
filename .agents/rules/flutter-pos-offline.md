---
description: Flutter implementation guardrails for offline-first POS and KDS. Local SQLite as source of truth, atomic transactions, append-only ledgers, device receipt numbers, two-layer auth, upload queue hygiene.
trigger: glob
globs: "apps/pos/**,apps/kds/**,packages/dart/database/**,packages/dart/hardware/**"
paths:
  - "apps/pos/**"
  - "apps/kds/**"
  - "packages/dart/database/**"
  - "packages/dart/hardware/**"
---

# POS Offline-First Guardrails (Flutter)

Policy (bill ownership, QRIS offline, sync rules, server revalidation): `offline-sync.md` and ADR-0004. This rule is how the Flutter side implements it.

## 1. Local SQLite Is the Source of Truth
- Every POS read and write (catalog, active order, open bills, payments, shift, cash movements) runs against local SQLite (Drift over PowerSync). Checkout behaves the same online and offline.
- Never block checkout, bill creation, or printing on a network call.
- Dio is used only for auth/device registration, QRIS creation, and inside PowerSync `uploadData`.

## 2. Schema Invariants
- **Client-generated UUID v7** primary keys (`TEXT`). No auto-increment.
- Synced tables carry `company_id` and/or `outlet_id`, plus `device_id`, `created_at`, `updated_at` (UTC ISO-8601). See `multi-outlet.md`.
- Money columns are `INTEGER` minor units; quantities are decimal `TEXT` (`money-precision.md`).

## 3. Conflict Prevention
- **Orders are append-only operations** (`ItemAdded`, `ItemVoided`, `DiscountApplied`, `PaymentAdded`, ...); current state is derived.
- **Bills store `device_id`** of the opener. While offline, another device reads but does not modify; takeover requires a supervisor PIN and writes an audit row.
- **Receipt numbers are per device:** `<OUTLET>-<DEVICE>-YYMMDD-NNNN`. Never a shared global counter.
- Stock is never edited on the tablet; stock movements are produced server-side from sale events (`go-events-outbox.md`).

## 4. Atomic Local Transactions
Multi-step operations run in one local `writeTransaction`: settling a bill writes the payment operations, closes the bill, frees the table, and enqueues the print job together, or nothing at all.

## 5. Upload (`uploadData` → Go API)
- Every mutation carries an idempotency key (the operation's UUID). Retries never duplicate.
- The server may reject an operation (price changed, permission revoked). Rejections are surfaced to the user and removed from the queue; they never block later operations.
- Show the pending upload count; shift close requires the queue to be empty or explicitly acknowledged by a supervisor.

## 6. Two-Layer Auth
- **Device layer:** tablet registered to one outlet (device session, refresh token in secure storage).
- **Staff layer:** cashier switching and approvals use local staff PINs (`pin_hash`, hashed in an isolate), fully offline.
- An expired access token during an outage must not log staff out; keep working within the offline grace period (value from the POS PRD, proposed 24 hours), then require reconnection before new shifts.

## 7. KDS
- KDS reads the kitchen queue from local SQLite via PowerSync. **While the internet is down, KDS does not receive new orders from other tablets** (ADR-0004, ADR-0007). The kitchen printer is the offline fallback: POS always prints kitchen tickets to the LAN printer, whether or not a KDS is in use.
- KDS shows its sync status prominently so the kitchen knows to rely on printed tickets while offline.

## 8. Printing
- Printing goes through `seduhan_hardware`. Prefer LAN printers (ESC/POS over TCP 9100).
- Print jobs are queued locally and retried; a failed print never rolls back a completed sale.
