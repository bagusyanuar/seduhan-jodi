---
name: flutter-scaffold-feature
description: >-
  Scaffold a feature in a Flutter app (POS, KDS, ESS) with feature-first Clean Architecture:
  pure domain, local (Drift/PowerSync) or remote (generated client) data sources with MockFlags,
  ACL mappers, Riverpod providers and stream notifiers, thin pages with S UI kit sections, and
  mirrored tests. Use when creating a feature under apps/<app>/lib/features/.
---

# Flutter Scaffold Feature

Rules: `flutter-architecture.md`, `flutter-code-standards.md`, `flutter-ui-ux.md`, `flutter-platform-testing.md`; POS/KDS also `flutter-pos-offline.md` and `offline-sync.md`.

## 0. Decide First
1. App (`pos`, `kds`, `ess`) and `<feature>` in `snake_case` (`catalog`, `active_order`, `open_bills`, `payment`, `shift`, `kitchen_queue`, `attendance`).
2. **Data source kind:** POS/KDS operations are **local** (Drift over PowerSync). Remote only for login, device registration, QRIS, reports, and ESS. Unsure: ask.
3. Find the feature PRD and FR/US IDs (`docs/prd/<system>/<area>/features/<feature>/`).
4. Something reusable by another app (widget, printing, DB table)? It goes into `packages/dart/*`.

## 1. `domain/` (pure Dart)
- `entities/<entity>.dart`: `const` constructor, `final` fields, `String id` (UUID v7), `outletId`/`companyId` where applicable, money as `int` minor units.
- `repositories/<feature>_repository.dart`: `abstract interface class` with `Future<Result<T>>` commands and `Stream<T>` `watch*` queries for live screens.
- `usecases/<verb>_<noun>_usecase.dart`: required for validation, approvals, and transactional flows; exposes `Future<Result<T>> call(...)`.

## 2. `data/`
- `models/<entity>_model.dart`: for local data, the Drift row/companion; for remote, the generated type from `seduhan_api_client` (no hand-written JSON DTOs for spec'd endpoints).
- `mappers/<entity>_mapper.dart`: ACL `extension <Entity>Mapper on <Entity>Model { <Entity> toEntity() }` plus the reverse where writes happen. Safe defaults, UTC parsing, enum conversion, no `!`.
- `datasources/`:
  - `<feature>_local_datasource.dart`: interface + `Impl` over `seduhan_database` (queries, `watch*`, `writeTransaction`).
  - `<feature>_remote_datasource.dart` (only if needed): interface + `Impl` using the generated client.
  - `<feature>_mock_datasource.dart`: implements the same interface with realistic F&B seed data and a short delay; same failure behavior as the real one.
- `repositories/<feature>_repository_impl.dart`: maps models via the ACL, converts exceptions to `Failure`.

## 3. Providers (`presentation/providers/`)
- Add `static const bool <feature> = true;` to `lib/core/config/mock_flags.dart`.
- `<feature>_providers.dart`: data source provider switching mock/real by `MockFlags.<feature>`, repository provider, use case providers, UI providers (`StreamProvider`/`StreamNotifier` for live data, `AsyncNotifier` for commands).
- `<feature>_notifier.dart` when the feature has imperative actions.
- Read session, device, and active outlet from app-level providers; never pass them through widget constructors.

## 4. `presentation/`
- `pages/<feature>_page.dart`: thin orchestrator; handles `AsyncValue` (loading, data, empty, error) and sync state; assembles sections. POS/KDS layouts are tablet landscape; ESS is phone portrait.
- `widgets/<name>_section.dart` and item widgets built from `S` primitives (`seduhan_ui`).
- Scoped rebuilds with `select`, lazy builders for lists, `const` everywhere possible.

## 5. Tests (mirrored under `test/features/<feature>/`)
At minimum:
- `data/mappers/<entity>_mapper_test.dart`
- `data/repositories/<feature>_repository_impl_test.dart` (success, stream emission, failure)
- `domain/usecases/<usecase>_test.dart` for each use case (including POS invariants)
- `presentation/pages/<feature>_page_test.dart` with `ProviderScope(overrides: [...])`

Then `dart format . && flutter analyze && flutter test`. Details: `flutter-feature-testing`.
