---
name: flutter-api-integration
description: >-
  Connect a Flutter feature to the Go API through the generated Dart client: Dio client and auth
  interceptor with single-flight refresh, envelope and error mapping to Failure, MockFlags switch,
  photo uploads with compression, protected media, and tests. Use for remote data sources
  (ESS, login, device registration, QRIS, reports), not for POS operations that go through PowerSync.
---

# Flutter API Integration (Remote)

Contract: `api-spec/` (`api-contract.md`). Envelope: `go-response.md`. POS operations do **not** use this path; they write locally and sync (`offline-sync.md`).

## 1. The Spec Is the Contract
- Request/response types come from `seduhan_api_client`, generated from `api-spec/`. If the API disagrees with the spec, fix the spec and the Go handler, then regenerate. Never patch a Dart model by hand.
- Endpoint missing? Follow `add-endpoint` first; meanwhile use the mock data source.

## 2. Envelope & Errors
- Success: `{ success, message?, data, meta? }`, lists with `meta.pagination` `{ page, per_page, total_data, total_pages }`.
- Error: `{ success: false, data: null, error: { code, message, details? } }`.
- `seduhan_core`'s HTTP error mapper converts Dio errors and error envelopes to typed `Failure`s (`UnauthorizedFailure`, `ForbiddenFailure`, `NotFoundFailure`, `ValidationFailure` with field details, `ConflictFailure`, `NetworkFailure`, `ServerFailure`). Show the backend's message.

## 3. Auth
- Dio client with base URL from `--dart-define`, generous timeouts for uploads.
- Auth interceptor: attach the access token; on 401 run **one** refresh for all concurrent requests (single-flight queue), replace both tokens, replay. Refresh failure clears tokens and routes to login.
- POS exception: an expired token during an outage never logs staff out within the grace period (`flutter-pos-offline.md`).
- Tokens live in secure storage only.

## 4. Remote Data Source & Repository
- `<feature>_remote_datasource.dart`: interface + `Impl` calling the generated client.
- Repository impl maps generated types to entities via the ACL mapper and exceptions to `Failure` via the shared mapper.
- Switch mock vs real only through `MockFlags.<feature>`; flags may be granular per data source.

## 5. Uploads & Media (ESS)
- Photos (attendance selfie, documents): compress before upload (longest side ≤ 1920 px, JPEG ~80, target ≤ 1 MB), send as multipart with a client-generated request ID for idempotency.
- Attach location and capture time only when the PRD requires them; ask for permissions just in time with a clear reason.
- Protected media URLs need the bearer token on image requests.
- Never log or send personal data to crash reports.

## 6. Tests
- Mapper tests (generated type → entity, nulls, enums, dates).
- Repository tests with a fake remote data source: success and each failure mapping.
- Interceptor test: concurrent 401s trigger a single refresh.
- Widget tests that render the feature with `MockFlags` off override the remote data source provider.
- `dart format . && flutter analyze && flutter test`.
