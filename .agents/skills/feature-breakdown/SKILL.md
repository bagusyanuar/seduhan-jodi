---
name: feature-breakdown
description: >-
  Turn a feature PRD into implementable work: user stories, a technical design task, a plan discussed
  outside the repo, then small vertical tasks published as a GitHub epic with sub-issues, labels, and a
  milestone. Use when the user asks to plan a feature, break a PRD into tasks, or create issues for it.
---

# Feature Breakdown

Flow: **PRD → user stories → technical design → plan (discussed) → tasks → GitHub issues → implementation plans → PRs**. Team rules: `AGENTS.md` ("Working in a Team") and `.agents/team-workflow.md`. Issue forms: `.github/ISSUE_TEMPLATE/`. Labels: `.github/labels.yml`. PRs: `pull-request` skill.

Progress lives in GitHub Issues and Projects, never in repo files. The plan is discussed in a document **outside the repo** before anything is published.

## 1. Check the Inputs
- The feature PRD exists (`docs/prd/<system>/<area>/features/<feature>/prd.md`) and is at least `Draft` with its open questions listed. Read the area PRD, the shared module spec (`docs/architecture/modules/<module>.md`), and the event catalog (`docs/architecture/modules-and-events.md`).
- List the open questions that block parts of the feature. Those parts become tasks labelled `blocked:client`, or are built with the PRD's proposed default when it is a configuration.
- Check dependencies on unfinished foundation work (phase 0: `packages/go-core/platform`, the system's backend app skeleton, module `org`). Missing foundation goes first in the plan.

## 2. User Stories
- If `user-stories.md` does not exist for the feature, write it with the `new-user-story` skill (Indonesian, Diberikan / Ketika / Maka). Every Must FR maps to at least one story.
- Stories are the source of each task's acceptance criteria; tasks link story IDs instead of rewriting them.

## 3. Technical Design (first task of every epic)
Design before splitting, so parallel tasks agree on contracts:
- **API**: endpoints and schemas in `api-spec/` (spec first, `api-contract.md`).
- **Data**: tables, columns, indexes, and seeds per module schema (`go-data-modeling.md`, `db-migration` skill), with scope columns (`multi-outlet.md`) and money/quantity types (`money-precision.md`).
- **Events**: payload fields for every event the feature publishes or consumes; update the catalog.
- **Permissions**: codes and built-in role grants from the PRD's "Role dan Permission" section (`rbac-lookup.md`).
- **Screens**: list of pages and their main states (web: `feature-architecture`, `interaction-states`).

Label the design task `type:design`. Its output is a PR (OpenAPI changes, catalog updates, and a short design note in the epic). Implementation tasks start after it merges.

## 4. Plan (discussed, not published)
Draft the plan for the user to review:
- Epic: feature code and name, goal (one sentence), PRD and story links, milestone.
- Slices, each with its `[BE]`, `[FE]`, `[INT]` tasks or one `[FS]` task (section 6).
- Ordered task list with size (S ≤ 1 day, M ≤ 2 days; split anything larger), labels, and blocked items.
- **Dependency graph**: for every task, the tasks it is blocked by, drawn as a Mermaid graph and grouped into **waves**. A wave holds tasks with no dependency on each other, so they can be built in parallel; wave N+1 starts only after its blockers in earlier waves are merged.
- Risks and open questions.

Where the plan lives while discussed:
- Claude Code with the Claude Docs connector: a private Claude Doc titled `Plan <FEATURE-ID>: <name>`; give the user the link.
- Other agents or no connector: a gitignored local file `.plans/<feature-id>.md`, or the plan in chat.

Revise until the user approves. Do not create issues before that.

## 5. Dependencies (prevent merge-order breakage)
A task is **blocked by** another when it needs that task's code on `main` to build, run, or pass its tests: a table, an endpoint, a shared component, a permission, an event. Decide this in the plan, not while coding.
- **Contract first reduces dependencies**: the design task merges the OpenAPI spec and event payloads before implementation, so `[BE]` and `[FE]` of one slice run in parallel against the agreed contract, and `[INT]` waits for both (section 6).
- **Typical chains**: foundation (platform, app skeleton, `org`) → design task → master data (for example `ITM` before `PRC`) → documents that use it → reports. Migrations of the same module are ordered by their timestamps; a task that alters a table is blocked by the task that creates it.
- **Record every dependency in GitHub, not only in text**: native issue dependencies (step 6) plus a `Blocked by #N` line in the task body for readers and agents without API access.
- **Start rule**: a task is started only when all its blockers are **closed with their PR merged to `main`**. An agent picking up an issue checks `gh api repos/{owner}/{repo}/issues/<n>/dependencies/blocked_by` first and stops if any blocker is open.
- **Exception, stacked work**: if the user explicitly wants to start early, branch from the blocker's branch, open the PR against `main` as a draft, and mark it "do not merge before #N". Rebase on `main` after the blocker merges.
- **Merge rule**: the `pull-request` skill refuses to merge a PR whose issue still has an open blocker.

## 6. Task Rules
Plan the feature as **slices**: one slice = one usable piece end to end (for example "master satuan"), not one layer across the whole feature. Each slice is then split by layer so backend and frontend can be built in parallel without breaking merge order:

| Task | Title prefix | Labels | Content | Blocked by |
|---|---|---|---|---|
| Design (one per epic) | `[DESIGN]` | `type:design` | API spec, event payloads, tables, permissions, screens (section 3) | Foundation, if missing |
| Backend | `[BE]` | `layer:backend` | Migration, domain, usecase, handler, permission seed, events, tests | Design |
| Frontend | `[FE]` | `layer:web` or `layer:flutter` | Screens and states against the **mock repository** aligned with the spec (`feature-architecture`, `api-integration`, validated against `infrastructure/<feature>.dto.ts` for Web); merges with its `MOCK_FLAGS` entry on | Design |
| Integration | `[INT]` | `layer:integration` | Flip the `MOCK_FLAGS` entry to the real API, fix contract gaps, end-to-end check of the slice's acceptance criteria | Backend and Frontend of the slice |

- **Fullstack exception**: a slice small enough for one person in about one day (S size; for example a simple settings page or a small master list) may be one task with prefix `[FS]` and labels `layer:backend` + `layer:web`. It is blocked by the design task and needs no mock or `[INT]` task. Use it only when splitting adds more coordination than it saves.
- Shared foundation, spec-only, and docs tasks are single tasks (`type:chore` or `type:docs`).
- Title format: `[PREFIX] <FEATURE-ID>: <what it delivers>`, for example `[BE] WRH-INV-ITM: master satuan`.
- Every task has exactly one **Layer** in the task form, matching its `layer:*` label (Fullstack = both labels).
- One task = one branch = one PR (`Closes #N`), finishable in 1–2 days.
- Every task states: context with PRD and story IDs, scope, out of scope, acceptance criteria (story IDs or Given/When/Then), technical notes (endpoints, tables, events), dependencies (`Blocked by #N`), and the Definition of Done from the task form.
- Every task except design tasks gets an **implementation plan** before it is handed off (section 7).
- Respect ownership (ADR-0011, CODEOWNERS): tasks touching another owner's module, migration folder, or shared package name that owner as reviewer.

## 7. Implementation Plans (planner plans, executor types)
Tasks may be executed by a cheaper agent (for example Antigravity) that should make no design decisions. The planning agent (Claude Code with a strong model, or a human) therefore writes an implementation plan into each task, and the executor only follows it.

**When**
- At publish time for every task whose design inputs are final: no unmerged design task among its blockers, and the contract it builds on is on `main`.
- Right after a design task merges, for the tasks that waited on it. Never write a plan against a contract that is not merged; it goes stale.

**Content** (markdown in the plan's `implementation` field; bold labels, no level 1-3 headings, no full code). Write it to the point: no explanatory prose, and never copy contract text; refer to the section instead ("contract 7.3"). Keep in full what stops the executor from deciding: the Files table, exact signatures, steps, tests, and verify commands. A plan longer than about 120 lines is a signal, not a limit: first check whether the task should be split (section 6); if not, say in one line why it stays whole.
1. **Current state**: what was checked in the repo just before writing (existing files, config, passing commands), so the executor does not rediscover it.
2. **Files**: table of paths to create or change, and paths that must not change.
3. **Public API**: exact type and function signatures, copied from the contract.
4. **Steps**: ordered, each small enough to verify.
5. **Tests**: required test names and scenarios, including failure and concurrency cases.
6. **Verify**: local commands and the expected result; these must pass before the PR. A manual check against a running API goes on its own line marked "optional, does not block the PR or the merge", because the user has to start the database and the API. If it was not run, the PR's Testing section says so.
7. **Pitfalls**: traps specific to the task, and what to stop and ask about. Name the likely out-of-scope failures for this task (for example a Storybook a11y contrast failure caused by design tokens, a bug in a package the task only consumes), so the executor recognizes them and stops (scope stop rule below).
8. **PR**: branch name and Conventional Commit title.

**How to work on this task**: every task's technical notes end with these steps, filled in per task (the branch name comes from the plan's **PR** item):
```text
1. Read `AGENTS.md` and every rule listed above before writing code. Paths like `platform/` are relative to `packages/go-core/`.
2. Check blockers: `gh api repos/<owner>/<repo>/issues/<this issue>/dependencies/blocked_by --jq '.[] | [.number, .state]'`. Stop if any blocker is open.
3. Ask the user with selectable options (question tool, not plain text): git worktree, or new branch in the main folder? Wait for the answer, then create `<branch>` from `origin/main` and move issue <this issue> to "In progress", following the `parallel-worktree` skill (sections 1 and 2).
4. Verify locally: <commands>.
5. Never run Docker or Docker Compose. Ask the user before committing (`conventional-commit` skill). No AI attribution in commits or PRs.
6. Scope stop: if a check fails because of something outside this task's Files table (another package, design tokens, shared config, a contract gap), or the fix would change a file the plan does not list, stop and report: the failing command, the shortest decisive error line, the suspected cause and file, and options (for example a follow-up task, or excluding the case with a note). Do not investigate or fix it yourself without the user's go-ahead.
7. Open the PR with the `pull-request` skill, body `Closes #<this issue>`, then `scripts/project-status.sh <this issue> "In review"`. <reviewer note>
```

**Publishing**: plans go in with `--apply`, or later with `--update-plans` (`publish-issues` skill, section 5). A task reaches **Ready** only with no open blockers and a plan; `scripts/project-status.sh --promote-ready` and `scripts/project-status.sh <n> Ready` enforce it (`--force` only when the user says so).

**Handoff prompt** for the executing agent, one issue per new conversation:
```text
Work GitHub issue #<n> in this repo. Read it with `gh issue view <n>` and follow its
"Implementation plan" and "How to work on this task". Follow AGENTS.md and the rules it names.
Check blockers first and stop if any is open. Before creating the branch, ask me
with selectable options (your question tool, not plain text) whether to use a git worktree or a new
branch in the main folder (parallel-worktree skill). Do not commit before I approve, never push to
main, never run Docker. If something is not covered by the plan or the contract, ask me
instead of guessing. If a check fails because of code outside the plan's Files table
(another package, design tokens, shared config) or the fix needs a file the plan does not
list, stop and report the failing command, the decisive error line, the suspected cause,
and options; do not investigate or fix it without my go-ahead.
```

**Scope stop rule.** An executor that debugs outside its task burns the most time and tokens and lands unreviewed design decisions in the wrong PR. The planner lists out-of-scope traps in **Pitfalls**; the executor stops at the first failure outside the Files table and reports (How to work on this task, step 6). The planner or user then decides: a follow-up task (like #113 for tone text roles during #85), a fix in the same PR with an updated plan, or excluding the case with a note.

## 8. Publish to GitHub (outward-facing: confirm first)
Use the `publish-issues` skill: write the approved plan to `.plans/<feature-id>.json`, run `scripts/publish-issues.sh` as a dry run, show the result, and run `--apply` (and `--create-labels` if needed) only after the user approves. The script creates the epic and tasks in wave order, attaches sub-issues, records native `blocked by` dependencies, and is safe to re-run.

## 9. During Implementation
- **Board status** (GitHub Project, `.github/project.json`): pick tasks only from **Ready**. Move them with `scripts/project-status.sh <issue> "<status>"`: `In progress` when work starts (branch created), `In review` when the PR opens, back to `In progress` when a `pr-review` verdict is `changes_requested`, and `In review` again when the fixes are pushed to the same PR; the board's workflows move merged or closed items to `Done` (if they are disabled, set `Done` with the script after the merge). A started task never goes back to `Ready`. After a merge, run `scripts/project-status.sh --promote-ready` so tasks whose blockers are now all closed move from `Backlog` to `Ready`.
- Before starting a task, check its blockers (section 5, start rule) and that it has an implementation plan (section 7).
- When a design task merges, write the implementation plans of the tasks it unblocks and run `--update-plans` before promoting them.
- A new dependency found while coding is added natively and in the body, and the dependent task waits.
- A PR that changes behavior updates the PRD, stories, or event catalog in the same PR (`docs.md`).
- Before merge, every PR that requires one (`pr-review` skill, section 8) gets a `pr-review` (stack-routed review with a robustness hunt) by an agent that did not write it; the author fixes the findings and the review is repeated for the new head.
- New requirements found while coding become new tasks under the same epic, after the user agrees.
- Close the epic when all sub-issues are closed and the feature's acceptance criteria hold.

## 10. Safety
- Never publish issues, labels, milestones, or implementation plan updates without explicit approval in this conversation.
- No AI attribution in issue titles or bodies.
- Keep client-sensitive data (prices, contracts, personal data) out of issues; refer to the PRD instead.
