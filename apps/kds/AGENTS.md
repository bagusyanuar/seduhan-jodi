# KDS (`apps/kds`)

Flutter kitchen display for **mounted tablets, landscape**. Reads the kitchen queue from local SQLite synced by PowerSync. Root instructions: [`../../AGENTS.md`](../../AGENTS.md). Decisions: [ADR-0004](../../docs/architecture/adr/0004-powersync-offline-first-pos.md), [ADR-0007](../../docs/architecture/adr/0007-flutter-app-stack.md).

> **Not scaffolded yet.** Check that files exist before referencing them.

## Essentials
- **Offline limitation:** while the internet is down, KDS receives no new orders from POS tablets. The kitchen relies on printed tickets (POS always prints them). Show sync status prominently.
- Large, high-contrast order cards by status, elapsed time, one-tap status changes; readable from a distance.
- Status changes are local writes synced via PowerSync, idempotent like every POS operation.

## Rules
`flutter-architecture`, `flutter-code-standards`, `flutter-ui-ux`, `flutter-platform-testing`, `flutter-pos-offline`, plus `offline-sync`, `multi-outlet`, `tooling`.

## Skills
`flutter-scaffold-feature`, `offline-schema-and-sync`, `flutter-feature-testing`, `flutter-build-check`.
