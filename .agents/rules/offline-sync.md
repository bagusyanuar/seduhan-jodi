---
description: PowerSync offline-first rules for the POS. Local-first writes, device bill ownership, idempotent uploads, scoped and safe sync rules.
trigger: glob
globs: "**/modules/sales/**,**/*sync*.go,**/*upload*.go,**/*.dart,**/powersync/**,**/sync-rules*"
paths:
  - "**/modules/sales/**"
  - "**/*sync*.go"
  - "**/*upload*.go"
  - "**/*.dart"
  - "**/powersync/**"
  - "**/sync-rules*"
---

# Offline Sync Rules (PowerSync)

Decision and rationale: [ADR-0004](../../docs/architecture/adr/0004-powersync-offline-first-pos.md).

## 1. Client (Flutter)
- **Local-first:** every POS read and write goes to local SQLite through a single repository layer. No code path calls the API directly for POS operations.
- There is no user-facing "offline mode". Show only a sync status indicator and the pending upload count.
- **IDs are generated on the device** with UUID v7.
- **Orders are append-only operations** (`ItemAdded`, `ItemVoided`, `DiscountApplied`, `PaymentAdded`, ...). Never overwrite an order's state in place.
- **Bill ownership:** every bill stores the `device_id` that opened it. While offline, other devices may read it but not modify it. Taking over a bill requires a supervisor PIN and writes an audit entry.
- Kitchen tickets print directly from the tablet to the LAN printer.
- **QRIS is disabled while offline.** Offline payment methods are cash and EDC only.
- Secrets (refresh tokens) go to OS secure storage, never SQLite.

## 2. Server (Go)
- Upload endpoints are **idempotent** by client-generated ID. Replaying the same operation must not create duplicates or double-apply effects.
- The server **revalidates** prices, taxes, discounts, permissions, and outlet scope on every upload. Client totals are never trusted.
- Accepting an upload writes domain changes and outbox events in **one transaction** (see `go-events-outbox.md`).
- Rejected operations return a machine-readable error code so the client can surface or discard them; they must not block the rest of the queue.
- Upload endpoints stay backward compatible with the previous released POS version.

## 3. Sync Rules
- Bucket by `outlet_id`. A device receives only its registered outlet's data.
- Sync rules are a **security boundary**. Never sync: `password_hash`, refresh tokens, cost prices, HPP, margins, payroll, or any data not needed at the counter.
- Offline PIN checks use a separate `pin_hash`, scoped to active staff of that outlet.
- Review every sync rule change like a permission change.
