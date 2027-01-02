---
name: parallel-worktree
description: >-
  Start a task in a git worktree or on a new branch in the main folder: always ask the user
  which one first, then create it from origin/main with the branch convention, copy gitignored
  local files, set board status, run servers side by side, rebase, and clean up after merge.
  Use whenever a task or issue that changes files starts, before creating its branch, and when
  the user wants parallel work or takes more than one issue at once.
  An agent executing a task issue follows `execute-task` instead.
---

# Starting a Task: Worktree or Branch

One task, one branch. The branch lives in its own worktree or in the main folder; the user decides (section 1). Worktrees share the repository's `.git` (history, branches, objects), so a branch committed in one is visible in all, without cloning again or stashing. Works the same for every agent (Claude Code, Antigravity, Gemini CLI) and for developers by hand.

## 1. Ask First: Worktree or Branch
Before creating a branch for any task that changes files, **ask the user** which one to use, then wait for the answer. Always ask, even when the issue, its plan, or an older prompt says to create a worktree: this rule wins over that text. The only exception is when the user already chose in this conversation for this task; follow that choice.

Check the state first, so the question carries a recommendation:
```bash
git branch --show-current; git status --porcelain; git worktree list
```

| State | Recommend |
|---|---|
| Main folder clean on `main`, no other worktree | New branch in the main folder |
| Main folder clean on `main`, another worktree exists | Worktree (other work is probably running) |
| Main folder on another branch, or has uncommitted changes | Worktree |
| The user wants parallel work or assigns more than one issue | Worktree per task |

**Ask with selectable options, not in plain text.** Use the agent's question tool (Claude Code: `AskUserQuestion`; other agents: their equivalent). Only an agent without such a tool asks in text, as a numbered list the user can answer with `1` or `2`.

- **Question:** name the task and the branch to be created. It must be clear on its own, because the user may see only the dialog.
- **Options:** exactly two, `Worktree` and `New branch`, in the user's language. The recommended one comes first with "(Recommended)" in its label.
- **Descriptions:** one sentence each. The recommended option gives the reason from the table, with the branch or worktree that was found.

Example (Claude Code, user writes Indonesian):
```text
question: "Issue #161 mau dikerjakan di mana? Branch: fix/ui/search-field-clear-target."
header:   "Tempat kerja"
options:
  - "Worktree (Recommended)": "Folder terpisah. Worktree feat/warehouse/user-list-sample masih ada."
  - "Branch baru": "Langsung di folder utama, yang sekarang bersih di main."
```

Ask once per task. When the user starts several tasks together, put them in one dialog, one question per task.

If the user picks a branch while the main folder is on another branch or has uncommitted changes, say what is there and ask how to handle it. Never stash, reset, or discard it yourself: another session may own it.

No question is needed for a read-only lookup, or to continue a task whose branch already exists: work where that branch is checked out.

Claude Code subagents may instead run with `isolation: "worktree"`; that worktree is temporary and Claude-only, so use this skill for any task that becomes a PR.

## 2. Create

### Worktree
```bash
scripts/worktree.sh add <type>/<app-or-module>/<topic> --issue <N>
cd ../seduhan-jodi-worktrees/<type>-<app-or-module>-<topic>
```
- The script fetches, then branches from `origin/main` (or checks out the branch if it already exists locally or on `origin`), so the work starts from the newest `main` even when the main folder is behind.
- It copies `CLAUDE.local.md`, `.claude/settings.local.json`, and `.env*` files (not `*.example*`) from the main folder, because git does not carry gitignored files.
- `--issue N` moves the issue to **In progress** (`scripts/project-status.sh`). Without a `gh` token that has the `project` scope, move it through the `Board` workflow.
- Folder: `<repo>-worktrees/<branch with / replaced by ->` next to the main folder; override with `WORKTREE_ROOT`.
- `--dry-run` prints the commands without running them.

Then work only inside that folder for the whole task, with every path, build, and test command run from there. Start the agent session in the worktree folder, not the main folder.

### Branch in the main folder
```bash
git fetch origin
git switch --no-track -c <type>/<app-or-module>/<topic> origin/main
scripts/project-status.sh <N> "In progress"    # when the task has an issue
```
- Branch from `origin/main`, not the local `main`, which may be behind.
- The main folder now belongs to this task until its PR is merged: a second task that starts meanwhile goes in a worktree if the user agrees (section 1).

## 3. Rules While Working in Parallel
- **One branch per worktree.** Git refuses to check out a branch that another worktree holds; the script checks this first. Never force it.
- **Different areas per task.** Pick parallel tasks that touch different modules or apps (CODEOWNERS, ADR-0011). Two tasks in the same files will conflict at rebase; run them one after the other instead.
- **Dependencies stay in waves.** A task blocked by an open issue does not start in parallel with its blocker (`feature-breakdown` skill, section 5).
- **Migrations:** timestamps are taken when the file is created. Before the PR merges, if `main` has a newer migration in the same module, rename yours to a new timestamp: golang-migrate never applies a migration older than the current version.
- **Local dependencies:** `node_modules` and `.dart_tool` are per worktree. Run `pnpm install` (shared pnpm store, cheap) or `flutter pub get` in each worktree that needs them. Go needs nothing extra (shared module cache, `go.work` in the tree).
- **Git hook:** run `pnpm install` before the first commit in every worktree, even for a task with no JS code. It installs the husky `pre-commit` hook (Prettier, plus `gofmt` on Go files, for staged files only); without it git skips the hook silently. CI stays the gate for Prettier and for `gofmt` in `packages/go-core`; CI does not check `gofmt` in the app modules (`apps/*-api`). If a commit fails with `command not found` or `ENOENT` (a GUI git client that does not load the shell profile, so `node`, `pnpm`, or `gofmt` is missing from `PATH`), load them in `~/.config/husky/init.sh` on that machine.
- **Servers side by side:** two API or dev servers on one machine need different ports. Set the port per worktree through its `.env` or the command line (for example `PORT=8081`), never by editing committed config.
- **Database:** integration tests against one local database share it; each test already cleans up its own rows. Never run Docker yourself; ask the user for a database URL (`tooling.md`).
- **Local notes:** `CLAUDE.local.md` is a copy per worktree. Write session notes in the worktree you work in; the main folder's copy is the one future sessions read, so copy important notes back to it.

## 4. Before the PR
```bash
git fetch && git rebase origin/main
```
Another worktree's PR may have merged first. Rebase, rebuild, and rerun the tests, then follow the `pull-request` skill.

## 5. Cleanup After Merge
For a branch in the main folder, the `pull-request` skill (section 3, step 3) switches back to `main` and deletes the branch. The rest of this section is for worktrees.

Remove the worktree once its PR is merged, not before: review fixes and rebases happen in the same folder. Merging through the `pull-request` skill runs this step (section 3, step 3). A PR closed without merging: remove the worktree too; the branch is kept.

```bash
scripts/worktree.sh remove <branch>    # from any folder of this repo except the worktree being removed
scripts/worktree.sh list
```
- Refuses when the worktree has uncommitted changes or is no longer on that branch.
- Removes the folder (its gitignored copies go with it), prunes stale entries, and deletes the local branch only if it is merged into `origin/main`; otherwise the branch is kept and nothing is lost.
- Never remove a worktree another session is using. If unsure, ask the user.
