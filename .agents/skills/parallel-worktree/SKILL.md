---
name: parallel-worktree
description: >-
  Work on several tasks in parallel with one git worktree per task through scripts/worktree.sh:
  when to open a worktree, creating it from origin/main with the branch convention, copying
  gitignored local files, board status, running servers side by side, rebasing, and cleanup
  after merge. Use when the user wants parallel work, takes more than one issue at once, or a
  new task starts while the main folder is on another branch or has uncommitted changes.
---

# Parallel Work with Worktrees

One task, one branch, one folder. Worktrees share the repository's `.git` (history, branches, objects), so a branch committed in one is visible in all, without cloning again or stashing. Works the same for every agent (Claude Code, Antigravity, Gemini CLI) and for developers by hand.

## 1. When to Open a Worktree
Open one, instead of switching branches in the current folder, when any of these holds:
- The user asks for parallel work, or assigns more than one issue to run at the same time.
- A new task starts while the current folder is on another task's branch (`git branch --show-current` is not `main`) or has uncommitted changes (`git status --porcelain` not empty). Another session may own that folder: never switch its branch, stash, or reset it.
- A PR must be reviewed or tested while other work is in progress in the current folder.

Do not open one for a quick question, a read-only lookup, or when the current folder is clean on `main` and nothing else runs.

Claude Code subagents may instead run with `isolation: "worktree"`; that worktree is temporary and Claude-only, so use this skill for any task that becomes a PR.

## 2. Create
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

## 3. Rules While Working in Parallel
- **One branch per worktree.** Git refuses to check out a branch that another worktree holds; the script checks this first. Never force it.
- **Different areas per task.** Pick parallel tasks that touch different modules or apps (CODEOWNERS, ADR-0011). Two tasks in the same files will conflict at rebase; run them one after the other instead.
- **Dependencies stay in waves.** A task blocked by an open issue does not start in parallel with its blocker (`feature-breakdown` skill, section 5).
- **Migrations:** timestamps are taken when the file is created. Before the PR merges, if `main` has a newer migration in the same module, rename yours to a new timestamp: golang-migrate never applies a migration older than the current version.
- **Local dependencies:** `node_modules` and `.dart_tool` are per worktree. Run `pnpm install` (shared pnpm store, cheap) or `flutter pub get` in each worktree that needs them. Go needs nothing extra (shared module cache, `go.work` in the tree).
- **Servers side by side:** two API or dev servers on one machine need different ports. Set the port per worktree through its `.env` or the command line (for example `PORT=8081`), never by editing committed config.
- **Database:** integration tests against one local database share it; each test already cleans up its own rows. Never run Docker yourself; ask the user for a database URL (`tooling.md`).
- **Local notes:** `CLAUDE.local.md` is a copy per worktree. Write session notes in the worktree you work in; the main folder's copy is the one future sessions read, so copy important notes back to it.

## 4. Before the PR
```bash
git fetch && git rebase origin/main
```
Another worktree's PR may have merged first. Rebase, rebuild, and rerun the tests, then follow the `pull-request` skill.

## 5. Cleanup After Merge
Remove the worktree once its PR is merged, not before: review fixes and rebases happen in the same folder. Merging through the `pull-request` skill runs this step (section 3, step 3). A PR closed without merging: remove the worktree too; the branch is kept.

```bash
scripts/worktree.sh remove <branch>    # from any folder of this repo except the worktree being removed
scripts/worktree.sh list
```
- Refuses when the worktree has uncommitted changes or is no longer on that branch.
- Removes the folder (its gitignored copies go with it), prunes stale entries, and deletes the local branch only if it is merged into `origin/main`; otherwise the branch is kept and nothing is lost.
- Never remove a worktree another session is using. If unsure, ask the user.
