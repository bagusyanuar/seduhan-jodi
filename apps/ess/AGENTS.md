# ESS (`apps/ess`)

Flutter employee self-service app for **employees' phones, portrait**: attendance (clock in/out with selfie and location), schedules, leave requests, payslips. **Online-first** through the Go API. Root instructions: [`../../AGENTS.md`](../../AGENTS.md). Decision: [ADR-0007](../../docs/architecture/adr/0007-flutter-app-stack.md).

> **Not scaffolded yet.** Check that files exist before referencing them.

## Essentials
- Remote data sources through the generated `seduhan_api_client`; cache only what the HR PRD says must work offline.
- Photos compressed before upload; location and camera permissions requested just in time with a clear reason.
- Personal and payroll data never logged or sent to crash reports.
- Phone ergonomics: thumb-zone actions, bottom navigation, one task per screen; bento home allowed.

## Rules
`flutter-architecture`, `flutter-code-standards`, `flutter-ui-ux`, `flutter-platform-testing`, plus `multi-outlet`, `tooling`.

## Skills
`flutter-scaffold-feature`, `flutter-api-integration`, `bento-grid-ui`, `flutter-feature-testing`, `flutter-build-check`.
