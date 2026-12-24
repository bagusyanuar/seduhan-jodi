---
description: Flutter apps (POS, KDS, ESS) architecture. Feature-first Clean Architecture, shared Dart packages, local/remote/mock data sources, Riverpod DI and reactive streams.
trigger: glob
globs: "apps/pos/**,apps/kds/**,apps/ess/**,packages/dart/**"
paths:
  - "apps/pos/**"
  - "apps/kds/**"
  - "apps/ess/**"
  - "packages/dart/**"
---

# Flutter Architecture

Decisions: [ADR-0003](../../docs/architecture/adr/0003-flutter-for-tablet-apps.md), [ADR-0004](../../docs/architecture/adr/0004-powersync-offline-first-pos.md), [ADR-0007](../../docs/architecture/adr/0007-flutter-app-stack.md). Recipe: `flutter-scaffold-feature` skill.

## 1. Apps and Shared Packages

| Path | Package | Purpose |
|---|---|---|
| `apps/pos` | `seduhan_pos` | Cashier and waiter app, tablet landscape, offline-first |
| `apps/kds` | `seduhan_kds` | Kitchen display, tablet landscape |
| `apps/ess` | `seduhan_ess` | Employee self-service, **phone portrait**, online-first |
| `packages/dart/core` | `seduhan_core` | `Result`/`Failure`, config, logger, Dio client, auth interceptor, token storage |
| `packages/dart/api_client` | `seduhan_api_client` | **Generated** from `api-spec/`. Never edit by hand |
| `packages/dart/database` | `seduhan_database` | Drift + PowerSync schema, DB lifecycle, `BackendConnector`, sync status |
| `packages/dart/hardware` | `seduhan_hardware` | ESC/POS printing (LAN first), cash drawer, scanner |
| `packages/dart/ui` | `seduhan_ui` | `S`-prefixed UI kit and theme from shared design tokens |

Code used by more than one app lives in a package, never copied between apps. Packages never import an app.

## 2. App Layout

```text
apps/<app>/lib/
├── main.dart              # minimal: ProviderScope, bootstrap, root router
├── app/                   # router, bootstrap, app-level providers (session, outlet, device)
└── features/<feature>/
    ├── domain/            # pure Dart: entities/, repositories/, usecases/
    ├── data/              # datasources/, models/, mappers/, repositories/
    └── presentation/      # pages/, widgets/, providers/
```

## 3. Layer Rules
- **Dependency direction:** `presentation → domain ← data`.
- `domain/` is pure Dart: never import Flutter, `material_ui`, Riverpod, Dio, Drift, PowerSync, `data/`, or `presentation/`.
- In `presentation/` and `seduhan_ui`, import `package:material_ui/material_ui.dart` (not `package:flutter/material.dart`).
- **UseCases** are mandatory for business logic, validation, and multi-repository or transactional flows (checkout, settle bill, void/refund, bill takeover, shift close, stock movements). Simple reads may call the repository interface directly.
- **Anti-Corruption Layer:** `data/models/` are pure DTOs (Drift rows or generated API types); all field translation, defaults, and enum/date conversion happen in `data/mappers/`. Schema or API changes touch only `models/` and `mappers/`.
- Repositories convert exceptions (SQLite, network, mapping) to typed `Failure`/`Result`; raw exceptions never reach the UI.

## 4. Data Sources

| Kind | File | Used for |
|---|---|---|
| Local | `<feature>_local_datasource.dart` | All POS and KDS operations: Drift/PowerSync queries and `watch*` streams |
| Remote | `<feature>_remote_datasource.dart` | Only what must be online: login, device registration, QRIS creation, reports, most of ESS. Uses `seduhan_api_client` |
| Mock | `<feature>_mock_datasource.dart` | UI prototyping, switched in `lib/core/config/mock_flags.dart` |

- POS and KDS: no POS operation calls a remote data source directly (`offline-sync.md`). Remote writes reach the server through PowerSync `uploadData`.
- ESS: online-first with remote data sources; cache only what the PRD says must work offline.

## 5. State Management (Riverpod)
- `flutter_riverpod`: `Notifier`, `AsyncNotifier`, `StreamNotifier`, `AsyncValue`. DI chain: `DataSource → Repository → UseCase → Notifier`.
- Live POS screens (catalog, open bills, active order, kitchen queue) use repository `watch*` streams over local SQLite.
- `ref.watch` in `build()`, `ref.read` in handlers. Handle `loading`/`data`/`error` explicitly.
- `setState` only for ephemeral widget-local UI state.
- App-level state: session, registered device, active outlet, sync status.
