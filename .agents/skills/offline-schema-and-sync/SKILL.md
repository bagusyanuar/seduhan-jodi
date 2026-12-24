---
name: offline-schema-and-sync
description: >-
  Add or change a synced table end to end: Postgres migration, PowerSync sync rules, Drift/PowerSync
  local schema, local data source and mappers, uploadData mapping, and the idempotent Go upload
  handler. Use when a POS/KDS entity must be stored locally, synced, or written offline.
---

# Offline Schema & Sync (PowerSync)

Policy: `offline-sync.md`, ADR-0004. Flutter guardrails: `flutter-pos-offline.md`. Server side: `db-migration`, `go-module-generator`.

## 0. Checklist Before Coding
1. Which **direction**? Down-only (menu, prices, tables, staff PINs), up (orders, payments, shifts), or both.
2. **Scope:** bucket by `outlet_id` (or company-level master data filtered to the device's outlet).
3. **Sensitive columns** excluded from sync (cost, HPP, margins, password hashes, payroll).
4. **Writes offline?** Then: client UUID v7, append-only operations, `device_id`, idempotent upload.
5. Does the currently released POS version keep working after this change?

## 1. Server Schema (Postgres)
- Migration in the owning module's schema (`db-migration` skill). IDs without DB default (client-generated). `outlet_id`, `device_id`, timestamps.
- Tables PowerSync replicates must be in the replication publication.

## 2. Sync Rules
- Add or extend the bucket definition, parameterized by the device's `outlet_id` from the JWT.
- Select only the columns the tablet needs. Review like a permission change.

## 3. Local Schema (`packages/dart/database`)
- Add the table to the PowerSync schema and the matching Drift table definition (same column names, `TEXT` UUIDs, `INTEGER` money, `TEXT` decimals, UTC ISO timestamps).
- Indexes for frequent POS queries (`outlet_id`, `status`, `created_at`, foreign ids).
- Run `dart run build_runner build --delete-conflicting-outputs`.

## 4. Feature Data Layer
- Local data source: queries, `watch*` streams, and multi-table writes inside one `writeTransaction`.
- Mapper: Drift row ↔ entity.
- Mock data source kept in sync with the interface.

## 5. Upload Path
- `BackendConnector.uploadData()` maps CRUD batches for the table to the Go upload endpoint via the generated client. Each mutation carries its idempotency key (operation ID).
- Map server rejections to user-visible messages and drop the rejected entry; never retry a permanently rejected operation forever.

## 6. Go Upload Handler
- Endpoint documented in `api-spec/` (`add-endpoint` skill).
- Idempotent by client ID; validates outlet scope, device registration, permissions; recomputes prices/taxes; writes state + outbox events in one transaction (`go-events-outbox.md`).
- Backward compatible with the previous released POS version.

## 7. Tests
- Flutter: mapper, local data source against in-memory Drift, transaction rollback, stream emissions, idempotent replay.
- Go: upload handler idempotency (same ID twice), scope violation, revalidation mismatch.
- Run `dart format . && flutter analyze && flutter test` and `go test ./...`.
