---
description: Flutter platform config (Android + iOS), permissions, secrets, dependencies, and testing standards with Riverpod overrides and offline scenarios.
trigger: glob
globs: "apps/pos/**,apps/kds/**,apps/ess/**,packages/dart/**"
paths:
  - "apps/pos/**"
  - "apps/kds/**"
  - "apps/ess/**"
  - "packages/dart/**"
---

# Flutter Platform, Dependencies & Testing

## 1. Verification (before calling a change done)
```bash
dart format .
flutter analyze        # must report "No issues found!"; no unjustified // ignore:
flutter test
```
Run them in every affected app and package. Generated code (`seduhan_api_client`) is not committed: run `pnpm turbo run generate` first on a fresh checkout or after spec changes. Run `flutter pub get` after changing a `pubspec.yaml`, and `dart run build_runner build --delete-conflicting-outputs` after changing Drift tables.

## 2. Platform Config
- Do not change Gradle files, `AndroidManifest.xml`, `Info.plist`, `minSdk`/`targetSdk`, or iOS deployment targets without a verified requirement.
- Permissions are added only when required, with the reason documented: local network (LAN printers, iOS `NSLocalNetworkUsageDescription`), Bluetooth (only if a Bluetooth printer is chosen), camera and location (ESS attendance).
- Versions are pinned through `.fvmrc` / `mise`; do not upgrade Flutter casually.

## 3. Secrets & PII
- No API keys, PowerSync tokens, or signing credentials in Dart source or committed config. Use `--dart-define` / `--dart-define-from-file` with uncommitted files.
- Tokens in `flutter_secure_storage`, never SQLite or shared preferences.
- Never log or send to crash reports: customer data, employee personal data, tokens, PINs, payment payloads.

## 4. Dependencies & Assets
- Prefer the SDK and existing packages; shared needs go into `packages/dart/*`, not duplicated per app.
- Register assets in `pubspec.yaml`; remove unused ones.

## 5. Testing
- `test/` mirrors `lib/` with `_test.dart`.
- Unit tests: use cases, entities, mappers, repositories (success, stream emissions, failure mapping).
- **POS invariants** get explicit tests: atomic transaction rollback, append-only operations, receipt numbering, bill ownership and takeover, idempotent replay.
- **Pricing** (tax, service charge, discount, rounding) runs against the shared fixtures also used by Go (`money-precision.md`).
- Riverpod: `ProviderContainer(overrides: [...])` with `addTearDown(container.dispose)` for notifiers; `ProviderScope(overrides: [...])` + app wrapper for widgets.
- Widget tests cover loading, data, empty, error, offline/sync states, and overflow at the smallest supported size and large font scale.
- Database tests use an in-memory Drift database, never a real device DB.
- Repeating animations: drive with `tester.pump(Duration)` instead of `pumpAndSettle()`. Toasts overlay the top area for their duration; pump past it before tapping there.
- Widget tests that render a feature with `MockFlags` off must override its remote data source, or the test binding fails on HTTP.
