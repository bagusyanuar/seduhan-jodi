---
name: add-endpoint
description: >-
  Add or change an API endpoint end to end, spec first: update the OpenAPI spec in api-spec/,
  run codegen for Go, TypeScript, and Dart, implement the Go handler, then consume the generated
  client in the backoffice or Flutter apps. Use for any new or changed REST endpoint.
---

# Add or Change an Endpoint (Spec First)

Constraints: `api-contract.md`, `go-response.md`, `money-precision.md`, `rbac-lookup.md`.

> Until `api-spec/` and the codegen pipeline are scaffolded, do steps 1, 3, and 4 and tell the user codegen is pending.

## 1. Locate Requirements
- Find the FR/US IDs in the feature PRD (`docs/prd/<system>/<area>/features/<feature>/`) that the endpoint serves.
- Decide the permission code and whether the caller is the backoffice, a tablet (via PowerSync upload), or both.

## 2. Update the Spec (`api-spec/modules/<module>.yaml`, or `api-spec/modules/<module>/<feature>.yaml` for a split module)
- Path under `/api/v1`, plural kebab-case resources, `snake_case` fields.
- Reuse shared components from `api-spec/common.yaml`: envelope, `PaginationMeta`, `BearerAuth`, error responses (`Unauthorized`, `Forbidden`, `NotFound`, `Conflict`, `ValidationError`).
- Money as `integer` (`int64`), quantities as decimal `string`, IDs as `string` `uuid`.
- Put `Permission: <module>.<resource>.<action>` in the operation description.
- List query parameters explicitly (`page`, `per_page`, `search`, filters).
- Check breaking-change rules; bump `info.version` (MINOR for additive, MAJOR for breaking).

## 3. Codegen
```bash
pnpm turbo run generate
```
Produces Go server types, the TypeScript client (`packages/api-client`), and the Dart client (`packages/dart/api_client`). Never edit generated output.

## 4. Implement in Go
Follow `go-module-generator` for the layers involved:
- DTOs from generated types, validation tags, handler, usecase, repository.
- Register routes (static before `/:id`), guard with the permission.
- Tablet-originated writes: idempotent by client ID, revalidate totals (`offline-sync.md`).
- Tests: usecase table-driven tests and a handler test for status codes and envelope.

## 5. Consume the Client
- **Backoffice (Svelte):** use the generated TypeScript client; no hand-written fetch types.
- **Flutter:** use the generated Dart client from `packages/dart/api_client`. POS writes still go through the local PowerSync repository, not direct API calls.

## 6. Finish
- Run checks for every affected package (Go, backoffice, Flutter).
- Update the PRD if behavior or permissions changed.
- Commit with the `conventional-commit` skill (spec + codegen + handler may be one commit).
