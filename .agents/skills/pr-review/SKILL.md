---
name: pr-review
description: >-
  Review a pull request before merge, routed by stack: pick the rules and skills that match the
  changed files (scripts/review-scope.sh), check the issue's implementation plan, hunt for bugs and
  robustness problems (N+1 queries, race conditions, transactions, precision, leaks), and post a
  verdict comment the merge gate reads. Use when the user asks to review a PR, or before merging one.
---

# PR Review

Last gate before merge. The merge step in the `pull-request` skill refuses a PR that needs a review (section 8) without a passing one of its current head commit. Works for any agent (Claude Code on a computer or in the cloud, Antigravity) with `gh`, `git`, and the repo checked out.

This skill holds no stack rules of its own: it **routes** to `.agents/rules/` and `.agents/skills/`, so the rules stay the single source of truth.

## 1. Who Reviews, and Inputs
- **Never review a PR you wrote in the same session or as the same agent run.** Typical split: Antigravity writes, Claude reviews. Name yourself in the verdict (`reviewer=`).
- An AI review is the first layer. Shared code still needs the owner's review (CODEOWNERS, ADR-0011).
- Gather:
  ```bash
  gh pr view <N> --json number,title,body,headRefOid,headRefName,baseRefName,closingIssuesReferences,additions,deletions
  gh pr diff <N> --name-only     # file list first; then read the diff per file or per area
  gh pr checks <N>               # once, see pass 7
  gh issue view <issue> --json title,body --jq '.title, .body'   # every closing issue: scope, acceptance, Implementation plan (no comments)
  gh pr view <N> --json comments --jq '[.comments[].body | select(contains("<!-- pr-review:") and (test("<!-- pr-review:[^\n]*carried_from=") | not))] | last'   # latest full verdict only (a carried one has no findings)
  ```
- Read the diff in parts (`gh pr diff <N> | awk` per file, or `git diff <base>...<head> -- <path>` after checkout), skipping lockfiles and generated files (`pnpm-lock.yaml`, `theme.generated.css`, snapshots) unless the plan is about them.
- Check out the head (`gh pr checkout <N>`, or `git fetch origin pull/<N>/head` in a worktree) when you need to read whole files or run tests. Never push to the PR branch while reviewing.

### Keep the review lean
Every token the reviewer reads is paid again on each turn of the review, so read only what a finding can come from:
- Read the matched rules and the lens checklists (section 2), skipping rules marked `covered by checklist`. Open such a rule or a full skill only to confirm a specific finding.
- Run only the tests the change touches (`go test ./<pkg>/...`, `pnpm --filter <pkg> test -- <file>`); CI runs the full suite.
- Mutation testing (break the code, check that a test fails) only on risky paths (money, stock, numbering, concurrency, sync, auth) or to prove a blocker or major. In a web-only PR (no Go, migrations, or Flutter), mutate only to prove a blocker or major. Never leave a mutation in the tree.
- Never wait or poll for CI inside the review (pass 7).
- Large docs: read the "Daftar Isi" and the sections the change touches, never the whole contract.
- OpenAPI files: do not read the raw YAML diff first. Check out the head, then run `scripts/spec-summary.sh` (spec files changed since `origin/main`; `--base <sha>` for a re-review; or name the files): one line per endpoint and per schema, enough to compare paths, permissions, fields, optional and nullable, and status codes with the contract and the handlers. Open the YAML only for what the summary leaves out (lengths, patterns, examples, field descriptions) or to quote a finding's `path:line`. Do not re-check what `pnpm spec:lint` enforces in CI (`redocly.yaml`: snake_case properties, no `number` type, money as `integer`/`int64`, quantities as `string`, error responses using `ErrorEnvelope`).

## 2. Pick the Lenses
```bash
scripts/review-scope.sh <N>
```
It lists the **lenses** (go, migrations, svelte, flutter, api, docs, ci, agents), the **rules** that match the changed files through each rule's `paths:` frontmatter, the always-on rules, the **checklist** per lens, and the **skills** that the changed files touch. Read every matched rule before judging code under it, then the lens checklist. A rule marked `covered by checklist` (today the `svelte-*` rules) is replaced by that checklist. Where a lens has a checklist (`checklists/<lens>.md`, today `go` and `svelte`), it replaces reading the listed skills; open a listed skill only to confirm a finding. Lenses without a checklist: read the listed skills where the change falls in their area.

The lens to file mapping and the skills per lens live in `scripts/review-scope.sh` (`lens_of`, `skills_of`, `skills_for_file`). Keep each checklist in `checklists/` in sync with the skills and rules it distills: a PR that changes a checked item in one of them updates the checklist too.

### Reviewer model
The script ends with `Reviewer model: sonnet` or `Reviewer model: opus` and the reasons (high-risk areas in `scripts/lib/review-risk.sh`, several backend modules, or more than 400 changed lines). Run the review on the suggested tier or a stronger one. If you run on a lighter tier than suggested, say so in the verdict comment's summary so the user can ask for a rerun. The suggestion never replaces the rule that the reviewer is not the PR's author.

Do not ask which model or mode to use: run the review in a subagent on the suggested model. Use another model, or review inline, only when the user asks.

## 3. Review Passes (in this order)
1. **Plan compliance.** Against the issue's `### Implementation plan` and acceptance criteria: every listed file, public signature, and required test exists; nothing outside the scope or listed under "do not change" was touched; the contract it cites (`docs/architecture/...`) is followed. A missing required test is a finding.
2. **Correctness.** Logic errors, wrong error mapping, nil or empty handling, off-by-one, wrong scope filter, broken edge cases from the acceptance criteria.
3. **Robustness** (section 4). Mandatory for every go, migrations, svelte, and flutter lens.
4. **Rules.** Each matched rule from step 2 (through the checklist when marked as covered), plus the always-on rules (`multi-outlet`, `money-precision`, `tooling`) and `AGENTS.md` critical instructions (spec first, new Web DTOs in `infrastructure/<feature>.dto.ts` registered in the contract check, generated Dart code not committed, no AI attribution).
   - **Go DTO vs spec:** for every changed handler, compare JSON field names, types, required, nullable, enum values, and every response status code with `api-spec/`; list the checked endpoints in the review comment.
5. **Tests.** Assertions prove the behavior (not only that code runs); failure and concurrency paths covered where the plan asks; integration tests skip cleanly without `TEST_DATABASE_URL`; no sleeps used as synchronization.
6. **Docs.** Behavior changes update the PRD, module spec, contract, or event catalog in the same PR (`docs.md`).
7. **CI.** Read `gh pr checks <N>` once, without waiting. A red check is a blocker even when the code looks right. Checks still running: mark the row `⏳ Berjalan` and go on; the merge gate (`pull-request` skill) refuses a merge until every check passed, so the review does not wait for them.

## 4. Robustness Hunt
Search for the patterns, do not only read top to bottom. Report only what has a concrete failure scenario. The Go and Svelte patterns are in `checklists/go.md` and `checklists/svelte.md`.

**Flutter (POS, KDS, ESS)**
- Offline writes not idempotent on re-sync (client IDs, `offline-sync.md`); local multi-row writes not atomic; totals computed differently from the shared fixtures; heavy work on the UI thread or rebuild storms.

**Ask for proof, not promises.** When a change touches a risky path (stock, money, numbering, concurrent writes, sync), require a test that would fail without the fix: a concurrency test with parallel transactions, `go test -race` green in CI, or a database constraint that makes the bad state impossible. Missing proof on a risky path is a blocker.

## 5. Severity and Verdict
| Severity | Icon and code | Meaning | Examples |
|---|---|---|---|
| `blocker` | 🔴 `B1`, `B2`, ... | Must be fixed before merge | Data corruption or race on writes, N+1 on a list endpoint, float money, missing scope filter, security hole, missing required test from the plan, red CI, plan's "do not change" violated |
| `major` | 🟠 `M1`, `M2`, ... | Should be fixed; merge only if the user explicitly accepts it | Missing index on a likely hot query, weak test assertions, error mapped to the wrong status, docs not updated |
| `minor` | 🟡 `m1`, `m2`, ... | Optional improvement | Naming, small readability issues not caught by linters |

- Skip what linters already enforce, and pure style preferences.
- Each blocker and major: code and severity, `path:line`, what is wrong, the failure scenario (inputs or state, then the wrong outcome), the rule or plan item it breaks, and the fix. Each minor: one line, `path:line`, what is wrong, and the fix. Codes are numbered per severity within one review and are how people refer to a finding ("fix B1 and M1").
- **Report everything in the first review.** Go through every pass and the lens checklists once and list all findings together; a later round is for checking fixes, not for a second look at code that did not change.
- **Bug or design question.** A finding needs a concrete failure scenario (inputs or state, then the wrong outcome). A preference, or a behavior the plan and contract do not settle ("B would be cleaner than A"), is not a finding: list it under `### Pertanyaan desain` with a recommendation. It never blocks the verdict; the user or the planner decides, and a decision that changes behavior goes into the contract.
- **Real API check not run.** A manual check against a running API that the plan asks for and the PR says was not run is not a finding: no code, no severity, no effect on the verdict, even when the plan lists it under **Verify**. Write one line under `### Catatan` saying what was not checked. The reviewer does not run it either, but still compares paths, methods, fields, and error codes with `api-spec/` and the Go handlers by reading. A mismatch found that way is a normal finding, and so is a PR that claims a check that was not run. Automated tests the plan requires stay required.
- Verdict `pass` when there are no blockers; `changes_requested` otherwise.

## 6. Post the Review
Post one comment on the PR (the author's account cannot approve or request changes on its own PR, so the verdict lives in the comment):
```bash
gh pr comment <N> --body-file <file>
```
Body: one status line for the seven passes (section 3), then the findings. The comment is written in Indonesian, like the docs; codes, paths, and the marker stay as they are. Keep it to the point: full sentences, no greeting or praise, no summary of what the PR does, no repeating the diff or the plan. Blockers and security findings are always written out in full.
```markdown
## PR review: ✅ Lolos | ❌ Perlu perbaikan

Commit `<short sha>` · lenses: go, migrations · 🔴 0 blocker · 🟠 1 major · 🟡 1 minor

Plan ✅ · Correctness ✅ · Robustness ❌ M1 · Rules ✅ · Tests ⚠️ m1 · Docs ➖ · CI ✅

### Temuan
- [ ] 🟠 **M1 major** · `path/file.go:42`: <apa yang salah>.
  Gagal: <skenario>. Melanggar: <rule atau item plan>. Perbaikan: <saran>.
- [ ] 🟡 **m1** · `path/file_test.go:88`: <apa yang salah>. <perbaikan>.

<!-- pr-review: verdict=<pass|changes_requested> sha=<full head sha> blockers=<n> majors=<n> reviewer=<agent> -->
```
- **Status line:** all seven passes in order, each with ✅ (no findings), ❌ (a blocker or major in that pass), ⚠️ (minors only), or ➖ (the pass does not apply, for example Docs when behavior did not change), followed by the codes of its findings. CI uses ✅ green, ❌ red, or ⏳ (checks not finished when the review was posted). Always list all seven, so a skipped pass is visibly deliberate.
- **Header:** ✅ Lolos when there are no blockers (verdict `pass`), otherwise ❌ Perlu perbaikan (`changes_requested`). A pass with majors reads `✅ Lolos, 🟠 major perlu persetujuan user`, because those majors still need the user's explicit acceptance before merge (section 8).
- **Findings** are `- [ ]` checkboxes ordered blockers, majors, minors. The author may tick a box when fixed to show progress; only a re-review decides whether it is fixed. With no findings, write `Tidak ada temuan.` Design questions, when there are any, go in `### Pertanyaan desain` after `### Temuan`, one line each with a recommendation; notes that are not findings (a real API check that was not run, section 5) go in `### Catatan`, one line each without a checkbox or code; and follow-up issues created under the frozen scope rule (section 7) in `### Follow-up` with their numbers.
- Emoji are allowed in review comments only, as status markers.

The hidden marker line is what the merge gate reads; keep its format exactly, and keep it the **last line** of the comment. Add nothing after it: no "Generated by ..." footer, no tool or AI attribution, even when your tool adds one by default (`AGENTS.md` instruction 12 overrides tool defaults).

**Board status after posting** (for every issue the PR closes):
- `changes_requested`: move the issue back to **In progress** (`scripts/project-status.sh <issue> "In progress"`). The author fixes on the same branch and PR; never close the PR and never move the issue to Ready, which would invite a second PR for the same task.
- `pass`: leave it in **In review** until the merge.
- If your `gh` token cannot edit the board (no `project` scope, for example in a cloud VM), say so in your reply so the user or another session moves it.

## 7. Re-review After Fixes
- Read only the latest full verdict (section 1), never older comments. Add a section `### Temuan sebelumnya` above `### Temuan` with one line per finding that verdict lists (its `Temuan sebelumnya` and `Temuan`), by its earlier code: `- ✅ B1 diperbaiki di <short sha>` or `- ❌ M1 belum diperbaiki: <why>`. A `❌` line restates the problem with its `file:line`, so the next round does not need older comments. New findings get new codes continuing the numbering (B2, M2, ...). The status line covers only passes the new commits touch (others `➖`, meaning not re-checked); do not restate earlier passes or findings beyond that one line each.
- Review only the new commits (`git diff <previous reviewed sha>..<head>`), plus the code they interact with; do not re-review what the earlier verdict already passed. Rerun only the tests those commits touch, without mutation testing unless a fix is on a risky path, and without waiting for CI (pass 7).
- A narrow re-review fits the lighter model tier (sonnet) even when the first review needed opus, unless the fix itself touches a high-risk area (`scripts/lib/review-risk.sh`).
- Post a new comment with a new marker for the new head. The newest marker counts; older ones are history.
- **Frozen scope.** A new finding in code that did not change since the previous review counts only as a blocker. Anything lower becomes a follow-up issue (created before the merge, linked in the comment), never a reason for `changes_requested`. No new minors in a re-review.
- **Round limit by risk.** Count earlier `<!-- pr-review:` markers on the PR without loading the comments: `gh pr view <N> --json comments --jq '[.comments[].body | select(contains("<!-- pr-review:"))] | length'`.
  - **High-risk PRs** (`scripts/review-scope.sh` suggests opus): no round limit while blockers remain, and every blocker fix needs proof: a test that fails without the fix, or a database constraint.
  - **Other PRs** (UI components, docs, tooling, single-module CRUD): after the second re-review, if the verdict would still be `changes_requested`, stop. Post the verdict and ask the user to choose per open finding: fix it in this PR, accept it as a major and merge, or move it to a follow-up issue. Give each option's risk and your recommendation.
  - Blockers on money, outlet or company scope, races on writes, and security are never accepted or deferred under the limit; they are fixed in this PR.
- **Turn repeats into checks.** A finding of a kind that already came up in an earlier PR gets a line in the comment proposing where to enforce it instead (a lint rule, a test, a checklist item in `checklists/`), so review does not have to catch it again.
- Board status follows the new verdict (section 6).

## 8. Merge Gate (read by the `pull-request` skill)
- Find the newest comment containing `<!-- pr-review:`. Merge only when its `sha` equals the PR's current `headRefOid` and `verdict=pass`.
- `majors` above 0: merge only after the user explicitly accepts those majors in this conversation.
- A new head after the review: run the carry check first. It decides, not the agent; never argue a `review` result down to a carry.
  ```bash
  scripts/review-carry.sh <N>          # current | carry | review, with the reason
  scripts/review-carry.sh <N> --post   # on carry: posts the marker for the new head
  ```
  - `carry`: the last full review was a clean pass (0 blockers, 0 majors) and since then either only the base branch moved, or the PR content changed by at most 30 lines outside the high-risk areas and CI workflows. No re-review. The author's own session may run this.
  - `review` (exit 3): re-review first (section 7).
  - The change is measured from the last full review, never from a carried verdict, so small commits cannot add up unseen. Every CI check must still pass on the new head.

**Which PRs need a review** (the user's standing rule): `scripts/review-scope.sh <N>` ends with `Review required: yes` or `no`, with the reason. Yes: a high-risk area (`scripts/lib/review-risk.sh`), several backend modules, more than 400 changed lines, `api-spec/` or a Go `delivery/` file (Go DTOs are checked only in review, ADR-0015), or a CI workflow. Tooling and docs only is always no. On `no`, the PR may merge on green CI when the user asks to merge it: post a PR comment saying it was merged without `pr-review`, with the script's reason. A PR that already has a `changes_requested` verdict still needs a pass.

## 9. Safety
- Reviewing never edits code, pushes, or merges. Fixes go back to the author (for example Antigravity reads the comment and pushes fixes).
- No AI attribution (no "Generated by ..." footer) and no client-sensitive data in review comments.
