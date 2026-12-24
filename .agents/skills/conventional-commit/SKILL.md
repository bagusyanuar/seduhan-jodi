---
name: conventional-commit
description: >-
  Write Conventional Commit messages scoped by app and module for this monorepo, split commits by
  scope, verify affected packages, and always confirm with the user before committing.
  Use when the user asks to commit, write a commit message, or perform git commits.
---

# Conventional Commit Workflow

## 1. Format

```text
<type>(<scope>): <short summary>

- <change 1>
- <change 2>
```

**Types:** `feat`, `fix`, `refactor`, `perf`, `test`, `docs`, `style`, `build`, `ci`, `chore`.

**Scope** = where the change lives:

| Area | Scope format | Examples |
|---|---|---|
| Go backend module | `api/<module>` | `api/sales`, `api/inventory` |
| Go platform/shared | `api/platform`, `api/pkg`, `api/bootstrap` | |
| Worker | `worker/<module>` | `worker/finance` |
| Flutter app | `pos`, `kds`, `ess` (optionally `pos/<feature>`) | `pos/payment` |
| Backoffice | `backoffice` (optionally `backoffice/<module>`) | `backoffice/finance` |
| Shared packages | `ui`, `api-client`, `dart-<name>` | |
| Contract | `api-spec` | |
| Database | `migrations` | |
| Docs | `docs`, `docs/<area>`, `adr` | `docs/pos`, `adr` |
| Agent config | `agents` | |
| Repo tooling | `repo`, `deps`, `turbo` | |

**Summary:** imperative, lowercase, no trailing period. Example: `feat(api/sales): add idempotent order upload endpoint`.

**Body:** one bullet per meaningful change. Reference requirement IDs when relevant (`Implements FR-POS-012`).

## 2. One Scope per Commit
- Inspect `git status` and `git diff` first.
- Changes spanning several scopes are split into several commits, staging specific files (`git add <paths>`), never a blanket `git add .`.
- **Exception:** a single feature that must change together to stay consistent (spec + generated clients + handler) may be one commit with the most specific shared scope, e.g. `feat(api-spec): ...`, listing each part in the body.

## 3. Verify Before Proposing
Run checks only for affected packages:
- Go: `go build ./... && go vet ./... && go test ./...`
- JS/Svelte: `pnpm turbo run lint test --filter=<package>`
- Flutter: `flutter analyze && flutter test` in the app
Report failures instead of committing.

## 4. Always Confirm
Never run `git commit` without approval:
1. Show the exact message and the list of staged files.
2. Ask for explicit approval.
3. Commit only after approval; otherwise adjust.

## 5. Safety
- Never commit secrets, `.env` files, build outputs (`bin/`, `build/`, `.svelte-kit/`), or signing keys.
- New commits, not `--amend` on pushed commits.
- Add the co-author trailer if the active agent's instructions require one.
