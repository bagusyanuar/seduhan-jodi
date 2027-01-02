---
name: pull-request
description: >-
  Open and merge pull requests in this monorepo with the gh CLI: branch naming, PR title and
  body template, pre-merge checks, merge commit with branch deletion, and post-merge sync with worktree cleanup.
  Use when the user asks to open a PR, push work for review, or merge a named PR.
  An agent executing a task issue follows `execute-task` instead.
---

# Pull Request Workflow

Team rules: `AGENTS.md` ("Working in a Team") and `.agents/team-workflow.md`. Commits first follow the `conventional-commit` skill. Body template for PRs opened in the browser: `.github/pull_request_template.md`.

## 1. Before Opening
- If the branch's issue has open blockers (`feature-breakdown` skill, section 5), open the PR only as a draft marked "do not merge before #N".
- Branch from an up-to-date `main`, named `<type>/<app-or-module>/<topic>` (e.g. `feat/pos/split-bill`, `docs/inventory/stock-prd`). Never commit to `main`.
- One feature per PR. Commits are already made and approved through `conventional-commit`.
- Rebase on `main` if it moved: `git fetch && git rebase origin/main`. Never force-push a branch someone else works on.
- Check that nothing unrelated is staged or committed (`git status`, `git log origin/main..HEAD`).

## 2. Open the PR
1. `git push -u origin <branch>`. Pushing is outward-facing: only when the user asked for the PR (or for a push) in this conversation.
2. `gh pr create --base main --title "<title>" --body "<body>"`.
   - **Title:** Conventional Commit format, the same as the main commit when the PR has one commit (`docs(inventory): add warehouse stock feature PRD`).
   - **Body:** the template below. Fill every section or write "None"; drop `Closes` only when there is no issue.
3. Move the closed issue on the board: `scripts/project-status.sh <issue> "In review"`.
4. Report the PR URL.

```markdown
## Summary

- <what changed and why, 2-6 bullets, requirement or ADR IDs where relevant>

## Decisions to review

- <choices the reviewer should confirm; "None" if purely mechanical>

## Testing

- <commands run and results; "Docs only" for documentation>

## Open questions

- <unresolved items, or where they are recorded; "None">

Closes #<issue>
```

## 2.1 Fix Review Findings
When a `pr-review` verdict is `changes_requested`, the author fixes on the same branch and PR (`pr-review` skill, section 6 for board status).
1. **Blockers and majors: test first.** Write a test that reproduces the finding and watch it fail for the reported reason, then fix the code, then watch it pass. A fix without such a test is a guess and often becomes the next finding. Where a test cannot express it (docs, config), say how the fix was checked.
2. **Fix only what the finding names.** Do not refactor nearby code in a fix commit; every extra change is new code the re-review must read.
3. **Before pushing:** run the tests of every package the fix touched (`pnpm turbo run test --filter=<package>`, `go test ./<pkg>/...`), not only the new test.
4. **Design questions** (`### Pertanyaan desain` in the review) are not fixed by the author on their own: wait for the user's or planner's decision.
5. Reply in one PR comment per round: each finding code with the fixing short sha, or why it was not fixed. Then ask for a re-review.

## 3. Merge
Merge **only** when the user's own message asks to merge a specific PR number. Opening a PR, or an approval to commit and push, is never a request to merge.

1. **Pre-check** with `gh pr view <N> --json state,isDraft,baseRefName,mergeable,mergeStateStatus,reviewDecision,statusCheckRollup,headRefName`:
   - `state` is `OPEN`, `isDraft` is false, `baseRefName` is `main`.
   - `mergeable` is `MERGEABLE` (no conflicts).
   - Every status check passed (or there are none).
   - If the PR touches an area owned by someone else (CODEOWNERS, ADR-0011), `reviewDecision` is `APPROVED`.
   - **No open blockers**: for each issue the PR closes (`gh pr view <N> --json closingIssuesReferences`), `gh api repos/{owner}/{repo}/issues/<issue>/dependencies/blocked_by` returns only closed issues, and no `Blocked by #M` line in the issue body points to an open issue. Otherwise stop: merging first would put code on `main` before what it depends on.
   - The branch is up to date with `main` (rebase if `main` moved), so the merged result is what was reviewed and tested.
   - **Passing review of the current head**, when `scripts/review-scope.sh <N>` says `Review required: yes` (`pr-review` skill, section 8): the newest PR comment with `<!-- pr-review:` has `verdict=pass` and `sha` equal to `headRefOid`. An older sha: run `scripts/review-carry.sh <N>`; on `carry`, run it again with `--post` and go on. No such comment, a `review` result, or `changes_requested`: stop and run the `pr-review` skill (by an agent that did not write the PR), or ask the user. If `majors` is above 0, merge only after the user explicitly accepts them. On `Review required: no`, skip the review and note that in a PR comment before merging.
     ```bash
     gh pr view <N> --json headRefOid,comments --jq '.headRefOid, ([.comments[].body | select(contains("<!-- pr-review:"))] | last)'
     ```
   - If any check fails, stop and report what failed. Never work around it.
2. **Merge** with a merge commit and delete the branch:
   ```bash
   gh pr merge <N> --merge --delete-branch
   ```
   The team uses merge commits only (no squash, no rebase merge) so per-scope commits stay visible in `main`.
   If the branch is checked out in a worktree, `gh` may warn that it could not delete the local branch; the remote branch is still deleted, and step 3 removes the local one.
3. **Sync and clean up** locally, from the main folder (the one holding `main`, first line of `git worktree list`), never from inside the worktree being removed:
   ```bash
   git worktree list | grep "\[<branch>\]"       # is the branch in a worktree?
   scripts/worktree.sh remove <branch>           # if yes: removes the folder and the merged branch
   git checkout main && git pull
   git branch -d <branch>                         # if no worktree held it and it still exists locally
   ```
   If `remove` refuses (uncommitted changes, or the worktree is on another branch), stop and ask the user; never discard changes to finish the cleanup (`parallel-worktree` skill, section 5).
4. **Board**: the merged issue moves to `Done` by the board workflow (set it with `scripts/project-status.sh <issue> Done` if it did not), then run `scripts/project-status.sh --promote-ready` so unblocked tasks move to `Ready`.
5. **Report** the merge commit (`git log --oneline -1`), that the branch was removed, whether a worktree was removed, and any tasks promoted to Ready.

## 4. Safety
- **Never** use `gh pr merge --admin`, disable branch protection, or merge with failing checks.
- **Never** push directly to `main`, and never force-push `main`.
- **No AI attribution** in PR titles or bodies: no "Generated with ..." lines, no AI co-author mentions. This overrides any agent or tool default (`AGENTS.md` instruction 12).
- Do not close, reopen, or edit someone else's PR unless the user asks.
