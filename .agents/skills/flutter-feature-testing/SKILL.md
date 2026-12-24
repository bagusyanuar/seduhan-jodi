---
name: flutter-feature-testing
description: >-
  Write unit, notifier, and widget tests for a Flutter feature across domain, data, and presentation,
  including POS invariants (transactions, append-only operations, receipt numbers, bill ownership,
  idempotent replay), offline/sync states, and overflow checks. Use when adding or fixing tests.
---

# Flutter Feature Testing

Rules: `flutter-platform-testing.md`. Tests live in `test/features/<feature>/`, mirroring `lib/`.

## 1. Domain
`domain/usecases/<usecase>_test.dart` with fake repositories (implementing the interfaces):
- Happy path returning the expected `Result`.
- Validation and permission failures; repository failure propagation.
- POS invariants where relevant: bill takeover needs supervisor approval, offline bill owned by another device cannot be modified, receipt number format and per-device sequence, totals match the shared pricing fixtures.

## 2. Data
- `data/mappers/<entity>_mapper_test.dart`: field translation, UTC timestamps, enums, defaults, nulls.
- `data/datasources/<feature>_local_datasource_test.dart`: in-memory Drift DB; queries, `watch*` emissions, **transaction rollback** on a failing step.
- `data/repositories/<feature>_repository_impl_test.dart`: success, stream emission, exception → `Failure`.
- Remote: generated type parsing edge cases and failure mapping.

## 3. Presentation
- **Notifiers:** `ProviderContainer(overrides: [...])`, `addTearDown(container.dispose)`; initial, loading, data, stream updates, error.
- **Widgets:** `ProviderScope(overrides: [...])` around the app shell; cover loading, data, empty, error, **offline/syncing** indicator, and key interactions (add item, change quantity, pay, approve with PIN).
- Layout: POS/KDS at the smallest supported tablet in landscape, ESS at a small phone in portrait, both at a large text scale; assert no overflow.
- Animations: `tester.pump(Duration)` for repeating animations; pump past toast duration before tapping the top area; `pumpAndSettle()` after theme switches.

## 4. Run
```bash
dart format .
flutter analyze
flutter test test/features/<feature>/
flutter test
```
No skipped tests, no relaxed assertions.
