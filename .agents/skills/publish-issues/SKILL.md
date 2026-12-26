---
name: publish-issues
description: >-
  Publish an approved feature plan to GitHub with scripts/publish-issues.sh: write the plan as JSON,
  validate and dry-run, get the user's approval, then create the epic, task sub-issues, labels, and native
  "blocked by" dependencies in wave order without duplicates. Use when an approved plan from
  feature-breakdown is ready to become GitHub issues.
---

# Publish Issues

Last step of the `feature-breakdown` skill. Script: `scripts/publish-issues.sh` (bash, `jq`, `gh` with the `project` scope). Labels: `.github/labels.yml`. Board: `.github/project.json` (GitHub Project "Seduhan Jodi ERP"). Example plan: `example-plan.json` in this folder.

Publishing is outward-facing: **never run `--apply` or `--create-labels` without the user's explicit approval in this conversation.**

## 1. Write the Plan File
Write the approved plan to `.plans/<feature-id>.json` (gitignored). Format:

```jsonc
{
  "milestone": "Fase 1",                          // must exist on GitHub (or create with --create-labels)
  "iteration": "Sprint 1",                        // optional default board iteration for all items
  "project": true,                                // optional; false = do not add issues to the board
  "labels": ["system:warehouse", "area:inventory"], // added to the epic and every task
  "epic": {
    "title": "[Epic] WRH-INV-ITM Barang dan satuan",
    "labels": ["priority:must"],
    "feature": "...", "goal": "...", "references": "...", "design": "...", "plan": "...", "open_questions": "...",
    "number": null                                 // written back by the script
  },
  "tasks": [
    {
      "key": "uom-be",                             // local key, used by blocked_by
      "title": "[BE] WRH-INV-ITM: master satuan",  // prefix must match the layer
      "layer": "backend",                          // backend | web | flutter | integration | fullstack | design | chore | docs
      "labels": [],                                // optional extra labels; type and layer labels are added automatically
      "context": "...", "scope": "...", "out_of_scope": "...",
      "acceptance": "...",                         // required except chore and docs
      "technical": "...",
      "implementation": "...",                     // implementation plan (`feature-breakdown` section 7); required before handoff
      "dependency_notes": "...",                   // optional: open questions, owner reviews
      "blocked_by": ["design"],                    // task keys, not issue numbers
      "size": "M",                                 // board Size: S | M
      "priority": "Must",                          // optional; default from a priority:* label
      "iteration": "Sprint 2",                     // optional; overrides the plan default
      "number": null                               // written back by the script
    }
  ]
}
```

Layer rules (`feature-breakdown` section 6):

| `layer` | Title prefix | Labels added |
|---|---|---|
| `backend` | `[BE]` | `type:task`, `layer:backend` |
| `web` / `flutter` | `[FE]` | `type:task`, `layer:web` / `layer:flutter` |
| `integration` | `[INT]` | `type:task`, `layer:integration` |
| `fullstack` | `[FS]` | `type:task`, `layer:backend`, `layer:web` |
| `design` | `[DESIGN]` | `type:design` |
| `chore` / `docs` | none | `type:chore` / `type:docs` |

Board fields are derived automatically: **Status** = `Ready` for tasks with no `blocked_by` **and** an `implementation` plan (design tasks need no plan), otherwise `Backlog` (the epic starts in `Backlog`); **System** and **Area** from the `system:*` and `area:*` labels; **Layer** from `layer`; **Size**, **Priority**, and **Iteration** from the plan. Values must exist on the board; the dry run rejects unknown ones.

The script renders each issue body in the shape of the issue forms (`.github/ISSUE_TEMPLATE/`), including the Epic link, Layer, `Blocked by #N` lines, the `### Implementation plan` section (when the task has one), and the Definition of Done checklist.

## 2. Validate and Dry Run (no changes)
```bash
scripts/publish-issues.sh .plans/<feature-id>.json
```
It checks: required fields, unique keys, known layers, title prefixes, `blocked_by` keys, acceptance criteria, no level 1-3 headings inside `implementation`, labels against `.github/labels.yml`, and dependency cycles. It then prints the epic and the tasks grouped in **waves** (tasks in one wave can run in parallel), with labels, whether each task has an implementation plan, plus labels or the milestone missing on GitHub.

Fix the plan until the dry run is clean. Show the dry-run output to the user.

## 3. Missing Labels or Milestone (approval needed)
If the dry run reports them and the user approves:
```bash
scripts/publish-issues.sh .plans/<feature-id>.json --create-labels
```
Creates only the missing labels (colors and descriptions from `.github/labels.yml`) and the milestone.

## 4. Publish (approval needed)
After the user approves the dry-run list:
```bash
scripts/publish-issues.sh .plans/<feature-id>.json --apply
```
It creates the epic, then tasks wave by wave, adds each issue to the board with its fields (only when the issue is not on the board yet, so statuses moved later are never reset), attaches each task as a sub-issue of the epic, and records native `blocked by` dependencies. Issue numbers are written back into the plan file, so a re-run after an interruption skips what exists and only completes missing links.

Report the epic URL and the waves to the user.

## 5. Changing a Published Plan
- New task: add it to the plan file with `number: null` and re-run `--apply`; existing issues are untouched.
- Implementation plans added or changed later (for example after the design task merges): set `implementation` on the tasks in the plan file and run the command below. It replaces only the `### Implementation plan` section of each published issue (inserted before `### Dependencies` when missing), skips tasks without a plan, and reports `unchanged` when the body already matches. It is an edit of issues on GitHub, so it needs the user's approval like `--apply`.
  ```bash
  scripts/publish-issues.sh .plans/<feature-id>.json --update-plans
  scripts/project-status.sh --promote-ready
  ```
- Other edits to titles or bodies of existing issues: edit them on GitHub (`gh issue edit`); the script does not update other sections.
- Removed task: close the issue on GitHub with a comment; remove it from the plan file.

## 6. Safety
- `--apply`, `--create-labels`, and `--update-plans` only after explicit approval; the default run changes nothing.
- No AI attribution and no client-sensitive data (prices, contracts, personal data) in titles or bodies.
- Plan files stay in `.plans/` and are never committed.
