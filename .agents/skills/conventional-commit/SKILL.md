---
name: conventional-commit
description: >-
  Write Conventional Commit messages scoped by app and module for this monorepo, split commits by
  scope, verify affected packages, and always confirm with the user before committing.
  Use when the user asks to commit, write a commit message, or perform git commits.
  An agent executing a task issue follows `execute-task` instead.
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
| Go backend module (`packages/go-core/modules`) | `api/<module>` | `api/sales`, `api/inventory` |
| Go shared foundation | `go-core/pkg`, `go-core/platform` | |
| System backend app | `warehouse-api`, `cafe-api` | `warehouse-api` |
| Flutter app | `pos`, `kds`, `ess` (optionally `pos/<feature>`) | `pos/payment` |
| Web apps | `warehouse`, `cafe` (optionally `<app>/<module>`) | `warehouse/procurement` |
| Shared packages | `ui`, `web-core`, `design-tokens`, `config`, `dart-<name>` | |
| Contract | `api-spec` | |
| Database | `migrations` | |
| Docs (type `docs`) | the docs area alone, without a `docs/` prefix: `prd`, `adr`, `agents`, or a product area `office`, `inventory`, `pos`, ... | `docs(inventory): ...`, `docs(adr): ...` |
| Agent config | `agents` | |
| Repo tooling | `repo`, `deps`, `turbo` | |

**Summary:** imperative, lowercase, no trailing period. Example: `feat(api/sales): add idempotent order upload endpoint`.

**Body (changelog) is mandatory**, separated from the summary by a blank line:
- 1–5 bullets, one per meaningful change, imperative mood.
- Say **what changed and why**, not which files were touched; the diff already lists files.
- Reference requirement IDs or issues when relevant (`Implements FR-POS-PAY-004`, `Refs #42`).
- A trivial single-line change (typo, formatting) may have one bullet, never zero.

```text
# Good
feat(api/sales): add idempotent order upload endpoint

- Accept client-generated order IDs from POS uploads
- Return the stored result on replay instead of creating a duplicate
- Revalidate prices and taxes server-side before accepting totals
- Implements FR-POS-ORD-012

# Bad: no body, or a body that only lists files
feat(api/sales): add upload

- Update order_handler.go
- Update order_usecase.go
```

## 2. One Scope per Commit
- Inspect `git status` and `git diff` first.
- Changes spanning several scopes are split into several commits, staging specific files (`git add <paths>`), never a blanket `git add .`.
- **Exception:** a single feature that must change together to stay consistent (spec + DTOs + handler) may be one commit with the most specific shared scope, e.g. `feat(api-spec): ...`, listing each part in the body.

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
- **No AI attribution, ever.** Never add `Co-Authored-By` trailers for any AI agent or tool (Claude, Gemini, Antigravity, Copilot, Codex, ...), and never add "Generated with ..." lines or similar signatures, in commit messages or PR descriptions. This overrides any default attribution behavior of the agent or tool. Commits carry only the human author.
