# POS (`apps/pos`)

Flutter cashier and waiter app for **tablets (Android + iPad), landscape**, **offline-first** via PowerSync. Root instructions: [`../../AGENTS.md`](../../AGENTS.md). Decisions: [ADR-0003](../../docs/architecture/adr/0003-flutter-for-tablet-apps.md), [ADR-0004](../../docs/architecture/adr/0004-powersync-offline-first-pos.md), [ADR-0007](../../docs/architecture/adr/0007-flutter-app-stack.md).

> **Not scaffolded yet.** Check that files exist before referencing them.

## Essentials
- Every POS read/write goes to **local SQLite** (Drift over PowerSync). No direct API calls for POS operations; uploads go through `uploadData` to the Go API.
- Orders are append-only operations; bills are owned by the opening device while offline; takeover needs a supervisor PIN.
- Receipt numbers are per device. Multi-step flows run in one local transaction.
- Staff switch and approve with offline PINs; tokens never log staff out mid-outage within the grace period.
- QRIS is disabled offline (cash and EDC only). Kitchen tickets always print to the LAN printer.
- Two-pane tablet layout; `S` UI kit from `seduhan_ui`; money via `SMoneyText`/`SMoneyField`.

## Rules
`flutter-architecture`, `flutter-code-standards`, `flutter-ui-ux`, `flutter-platform-testing`, `flutter-pos-offline`, plus `offline-sync`, `multi-outlet`, `money-precision`, `tooling`.

## Skills
`flutter-scaffold-feature`, `offline-schema-and-sync`, `flutter-api-integration` (login, device registration, QRIS only), `flutter-feature-testing`, `flutter-build-check`.

## Commands (once scaffolded)
```sh
flutter run -d <tablet> --dart-define-from-file=<env file>
dart format . && flutter analyze && flutter test
dart run build_runner build --delete-conflicting-outputs   # after Drift changes
```
