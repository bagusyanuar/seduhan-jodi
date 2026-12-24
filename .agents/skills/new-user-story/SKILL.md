---
name: new-user-story
description: >-
  Write user stories with Given/When/Then acceptance criteria into
  docs/product/modules/<module>/user-stories.md, numbered and linked to FR/BR IDs in the PRD.
  Use when breaking a PRD or feature into implementable stories.
---

# New User Story

Rules: `docs.md`. Template: `docs/templates/user-story-template.md`. Write in **Indonesian**; Given/When/Then keywords as **Diberikan / Ketika / Maka / Dan**.

## 1. Source
- Stories derive from FR/BR IDs in `docs/product/modules/<module>/prd.md`. If the PRD lacks the requirement, propose adding it to the PRD first.
- Personas from `docs/product/personas.md`.

## 2. Create or Append
1. File: `docs/product/modules/<module-folder>/user-stories.md` (create from the template if missing).
2. Group stories under an **Epic** heading.
3. ID: `US-<CODE>-NNN`, continuing from the highest existing number.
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
