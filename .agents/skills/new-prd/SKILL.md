---
name: new-prd
description: >-
  Create or extend a PRD at the right level: an area PRD (docs/prd/<area>/prd.md with the feature map
  and cross-feature rules) or a feature PRD (docs/prd/<area>/features/<feature>/prd.md), with correctly
  formed IDs and open questions instead of guesses. Use when documenting requirements for a product
  area (pos, warehouse, distribution, finance, hris, office) or one of its features.
---

# New PRD

Rules: `docs.md`. Templates and ID conventions: `docs/templates/prd-area-template.md`, `docs/templates/prd-feature-template.md`, `docs/templates/README.md`. Index: `docs/prd/README.md`. Write in **Indonesian**.

## 1. Gather Context First
- Read `docs/prd/overview.md`, `glossary.md`, `personas.md`, and `integrations.md` if they exist.
- For a feature PRD, read the area PRD first (feature map, cross-feature rules, role matrix).
- Read related ADRs (`docs/architecture/adr/`), especially ADR-0004 for anything running at the outlet.
- Ask the user for business inputs you do not have. **Do not invent client business rules** (tax rates, rounding, approval thresholds, workflows). Record unknowns in the open questions table.

## 2. Pick the Level

| Request | Level | File | Template |
|---|---|---|---|
| Whole area, its feature list, rules shared by several features | Area | `docs/prd/<area>/prd.md` | `prd-area-template.md` |
| One feature's flows, requirements, edge cases | Feature | `docs/prd/<area>/features/<feature>/prd.md` | `prd-feature-template.md` |

Areas and codes: `pos` → `POS`, `warehouse` → `WH`, `distribution` → `DST`, `finance` → `FIN`, `hris` → `HR`, `office` → `OFC`, cross-area → `SYS`. A PRD covers every surface of its area (e.g. HRIS = backoffice admin screens + ESS app).

## 3. Area PRD
1. Create `docs/prd/<area>/prd.md` from the area template if missing. Status `Draft`, version `0.1`, today's date.
2. Fill the **feature map**: each feature gets a permanent 3-letter code, a kebab-case English folder name, priority, phase, owner, status, and link.
3. Put only rules that apply to more than one feature in the area PRD: `BR-<AREA>-NNN`, `NFR-<AREA>-NNN`, summary role matrix, integrations, release phases.

## 4. Feature PRD
1. The feature must be in the area PRD's feature map with its code. If not, add it there first (same PR).
2. Create `docs/prd/<area>/features/<feature>/prd.md` from the feature template.
3. IDs: `FR-<AREA>-<FEATURE>-NNN`, `NFR-<AREA>-<FEATURE>-NNN`, `BR-<AREA>-<FEATURE>-NNN`, numbered per feature, continuing from the highest existing number. Never reuse numbers.
4. One testable statement per FR. Business rules with formulas include a worked example with numbers.
5. Reference area-level rules instead of copying them. Always cover, where relevant:
   - **Permission detail** per action (roles per outlet, `rbac-lookup.md`)
   - **Offline behavior** for anything used at the outlet
   - **Events** published/consumed
   - **Audit** for sensitive actions
   - **Multi-outlet** scope of each entity touched
6. Remove template guidance blocks.

## 5. Update the Maps
- Changelog row in every PRD you changed.
- Feature status in the area PRD's feature map.
- Area status in `docs/prd/README.md` when an area PRD is created or changes status.

## 6. Confirm
Summarize the open questions for the user; they usually need the client.
