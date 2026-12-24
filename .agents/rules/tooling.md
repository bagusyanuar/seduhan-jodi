---
description: Tooling policy. No Docker commands; prefer safe local commands; user controls the environment.
trigger: always_on
---

# Tooling & Execution Environment

## 1. Docker Policy
- **NEVER** run Docker or Docker Compose commands (`docker ps`, `docker compose up/down`, `docker exec`, etc.). The user manages the Docker daemon and container lifecycles.
- If a task needs a running container (database, PowerSync service), give the user the exact command to run instead.

## 2. Safe Local Commands
Prefer read-only or local-only commands:
- Go: `go build ./...`, `go test ./...`, `go vet ./...`
- JS: `pnpm turbo run <task> --filter=<package>`
- Flutter: `flutter analyze`, `flutter test`
- Git: `git status`, `git diff`

## 3. Commands That Need the User
Ask first, or hand the command to the user, for anything that:
- Applies database migrations against a shared or remote database
- Builds or signs mobile releases (`flutter build ipa`, store uploads)
- Installs global tools or changes system configuration
- Pushes to a remote or publishes anything
