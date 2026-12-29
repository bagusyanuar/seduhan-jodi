---
name: add-endpoint
description: >-
  Add or change an API endpoint end to end, spec first: update the OpenAPI spec in api-spec/,
  implement the Go handler with hand-written DTOs and kin-openapi spec validation, consume
  via hand-written DTO/Zod schemas in Web (verified by contract check) or generated Dart client
  in Flutter. Use for any new or changed REST endpoint.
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

## 3. Implement in Go
Follow `go-module-generator` for the layers involved:
- Hand-written DTOs in `delivery/`, validation tags, handler, usecase, repository.
- Register routes (static before `/:id`), guard with the permission.
- Tablet-originated writes: idempotent by client ID, revalidate totals (`offline-sync.md`).
- Tests: usecase table-driven tests, handler test for status codes and envelope, and integration test validating responses against `api-spec/` with `kin-openapi` (ADR-0015).

## 4. Consume the Client
- **Web (Svelte):** write DTO types and Zod response schemas in `infrastructure/<feature>.dto.ts`, register them in the contract check, and run `pnpm turbo run contract` (ADR-0015).
- **Flutter:** run Dart codegen (`packages/dart/api_client`, ADR-0007) and use the generated client. POS writes still go through the local PowerSync repository, not direct API calls.

## 5. Finish
- Run checks for every affected package (Go, web + `pnpm turbo run contract`, Flutter).
- Update the PRD if behavior or permissions changed.
- Commit with the `conventional-commit` skill (spec + handler/client may be one commit).
