---
description: Spec-first API contract. OpenAPI in api-spec/ is the source of truth; generated code is never edited by hand.
trigger: glob
globs: api-spec/**
paths:
  - "api-spec/**"
---

# API Contract Rules

The OpenAPI spec in `api-spec/` is the single contract between the Go API, the Svelte backoffice, and the Flutter apps. Use the `add-endpoint` skill for the full workflow.

## 1. Spec First
- Change the spec **before** writing handler or client code.
- **Web (TypeScript) and Go use hand-written DTOs** kept equal to `api-spec/` (ADR-0015):
  - Web: DTOs and Zod response schemas in `infrastructure/<feature>.dto.ts` are checked automatically against `api-spec/` with `z.toJSONSchema()` (`pnpm turbo run contract`).
  - Go: DTOs in `modules/<module>/delivery/` are hand-written and checked manually against `api-spec/` during PR review (`pr-review` checklist).
- **Flutter (Dart):** after any spec change affecting Flutter, run Dart codegen (`packages/dart/api_client`, ADR-0007). Never hand-edit or commit generated Dart client files (`packages/dart/api_client` is gitignored).

## 2. Conventions
- OpenAPI 3.x with shared components in `api-spec/common.yaml`. A small module is one file, `api-spec/modules/<module>.yaml`. A module with several features is a folder, `api-spec/modules/<module>/<feature>.yaml`, where each file is a standalone OpenAPI document (own `info`, `paths`, `components`) and schemas used by more than one feature file live in `<module>/shared.yaml` (example: `api-spec/modules/org/`). Split a file when it grows past about 600 lines.
- Base path `/api/v1`. Resource paths are plural kebab-case: `/menu-items`, `/stock-movements`.
- JSON fields are `snake_case`.
- Responses use the standard envelope (`success`, `message`, `data`, `meta`, `error`). See `go-response.md`.
- Money fields: `integer` (int64 minor units). Quantities: decimal `string`. See `money-precision.md`.
- Lint spec changes with `pnpm spec:lint` (enforces `redocly.yaml` rules in CI).
- IDs: `string` with `format: uuid`.
- Document the required permission code in each operation's `description` (e.g. `Permission: catalog.menu_item.update`).
- `/lookup` endpoints are documented with their minimal projection.

## 3. Versioning
- Additive changes (new endpoint, new optional field) are non-breaking.
- Removing or renaming fields, changing types, or making a field required is **breaking**. Tablets may run an older app version for days, so breaking changes need a new version or an expand-and-contract rollout.
- PowerSync upload endpoints must keep accepting payloads from the previous released POS version.
