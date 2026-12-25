---
name: new-user-story
description: >-
  Write user stories with Given/When/Then acceptance criteria into
  docs/prd/<system>/<area>/features/<feature>/user-stories.md, numbered per feature and linked to FR/BR IDs in the feature PRD.
  Use when breaking a PRD or feature into implementable stories.
---

# New User Story

Rules: `docs.md`. Template: `docs/templates/user-story-template.md`. Write in **Indonesian**; Given/When/Then keywords as **Diberikan / Ketika / Maka / Dan**.

## 1. Source
- Stories derive from FR/BR IDs in the feature PRD `docs/prd/<system>/<area>/features/<feature>/prd.md` (and area-level rules in `docs/prd/<system>/<area>/prd.md`, shared rules in `docs/architecture/modules/<module>.md`). If the PRD lacks the requirement, propose adding it to the PRD first.
- Personas from `docs/prd/personas.md`.

## 2. Create or Append
1. File: `docs/prd/<system>/<area>/features/<feature>/user-stories.md` (create from the template if missing).
2. Group stories under **Epic** headings (sub-parts of the feature) when the feature is large.
3. ID: `US-<SYSTEM>-<AREA>-<FEATURE>-NNN` (e.g. `US-CAF-POS-PAY-007`, `US-WRH-INV-PRC-002`), continuing from the highest existing number in that feature.
4. Each story:
   - "Sebagai [persona], saya ingin [aksi], agar [manfaat]"
   - Linked FR/BR IDs, priority (MoSCoW), phase, status `Draft`
   - **Acceptance criteria:** one scenario per behavior, at least one happy path and one failure/edge case
   - For outlet features, include an **offline scenario** (internet down; bill owned by another device) and a **permission scenario**
   - UI/UX notes, out-of-scope items, dependencies
5. Add the story to the **Daftar Story** table at the top.

## 3. Good Stories
- Small enough to finish in a few days; split otherwise.
- Acceptance criteria are testable by QA without reading code.
- No implementation details (tables, endpoints) unless they are a business constraint.
