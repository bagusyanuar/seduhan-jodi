---
name: ux-audit
description: >-
  Audit a backoffice page or component against the four UI/UX skills (ux-heuristics-slicing,
  interaction-states, visual-hierarchy-scale, layout-composition) plus design-system.md, and report
  ranked, code-grounded findings without fixing anything automatically. Use when asked to review,
  audit, or critique the UI/UX of a slice.
---

# UX Audit

**Target:** the file or feature path given by the user. If none, use the page or component most recently discussed or edited. If neither applies, ask which one to audit before doing anything.

## Process

1. **Load the four skills first**, fresh every run: `ux-heuristics-slicing`, `interaction-states`, `visual-hierarchy-scale`, `layout-composition`. Their `## Check` sections, plus `design-system.md` and `svelte-tailwind.md`, are the audit criteria. Do not audit from memory.
2. **Read the target in full:** the page, its child components, and the hooks/stores providing its state (loading, error, success signals especially). A visual symptom and its code cause are often different things; audit the code, not just a screenshot.
3. **Walk every checklist item against the actual code.** Note passes briefly (do not list them as findings). For each failure record:
   - file and line or section
   - the principle it violates
   - the concrete failure a user experiences
   - a specific fix, or "not fixable here" with the reason (for example, a `packages/ui` internal that needs a library change)
4. **Recognize justified overrides** (for example, a centered form header breaking continuity on purpose for Jakob's Law). State the override explicitly instead of flagging it or silently passing it.
5. **Rank most severe first:** a real bug users will hit (broken state, misleading affordance, inaccessible target) > inconsistency with this project's tokens and patterns > purely aesthetic preference.
6. **Do not apply fixes.** Report, then ask which findings to act on. If asked to fix, rerun `check`, `lint`, and the server-project tests for `@seduhan/backoffice` afterward and report the results plainly.

## Output

A short ranked list, one finding per item: what, where (`file:line`), which principle, why it matters, suggested fix. No preamble, no restating the skills in general. End by asking which findings to act on.
