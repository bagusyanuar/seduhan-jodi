---
name: execute-task
description: >-
  Work one GitHub task issue that has an implementation plan, from blocker check to open PR. Use when
  asked to "work issue #N" or to execute a task issue. Replaces parallel-worktree, conventional-commit,
  and pull-request for that task.
---

# Execute a Task Issue

Follow the issue's `### Implementation plan`. Do not make decisions it does not cover: ask. Do not load `parallel-worktree`, `conventional-commit`, or `pull-request` unless a step below points to one. Older issues list longer "How to work on this task" steps that name those skills: this skill replaces those steps, but keep any reviewer note and verify command they add.

## 1. Check Before Starting
1. `gh issue view <n>`. No implementation plan: stop and say so.
2. Blockers: `gh api repos/{owner}/{repo}/issues/<n>/dependencies/blocked_by --jq '.[] | [.number, .state]'`, plus any `Blocked by #M` line in the body. Any open one: stop.
3. Read the rules and contract sections the issue names that are not already in your context.

## 2. Branch
**Ask the user with selectable options** (question tool, not plain text): git worktree, or new branch in the main folder? Ask even if the issue names one. Skip only if the user already chose for this task, or its branch already exists (work where it is checked out).

The branch name is in the plan's **PR** item.
```bash
# worktree
scripts/worktree.sh add <branch> --issue <n>   # also moves the issue to In progress; work only in that folder
# branch in the main folder
git fetch origin && git switch --no-track -c <branch> origin/main && scripts/project-status.sh <n> "In progress"
```
If the main folder has uncommitted changes or is on another branch, say so and ask. Never stash, reset, or discard. In a new worktree run `pnpm install` before the first commit (it installs the git hook).

## 3. Implement
- Change only the files in the plan's **Files** table, in the order of its **Steps**, with its signatures and tests.
- Never run Docker.

## 4. Scope Stop
If a check fails because of something outside the **Files** table (another package, design tokens, shared config, a contract gap), or the fix needs a file the plan does not list, **stop and report**: the failing command, the decisive error line, the suspected cause and file, and options. Do not investigate or fix it without the user's go-ahead.

## 5. Verify
- Run the plan's **Verify** commands; all must pass. Check every acceptance criterion and every plan line.
- `git fetch && git rebase origin/main`, then rerun if `main` moved. If your new migration is now older than one on `main` in the same module, rename yours to a new timestamp.

## 6. Commit and PR
1. Message: the plan's PR title as `<type>(<scope>): <summary>`, then a blank line and 1-5 bullets saying what changed and why (never a list of files).
2. Stage files by path (never `git add .`, never secrets or `.env`). Changes in another scope get their own commit.
3. Show the message and the staged files, and **ask before committing, pushing, and opening the PR**.
4. `git push -u origin <branch>`, then `gh pr create --base main` with that title and this body:
   ```markdown
   ## Summary
   ## Decisions to review
   ## Testing
   ## Open questions

   Closes #<n>
   ```
   Fill every section or write "None". In **Testing**, say which checks were not run.
5. `scripts/project-status.sh <n> "In review"` and report the PR URL.

**No AI attribution** in commits or PRs: no `Co-Authored-By`, no "Generated with" lines. Never push to `main`. Never merge.

## After Review
On `changes_requested`, follow the `pull-request` skill, section 2.1.
