---
name: new-prd
description: >-
  Create or extend a PRD at the right level for one system (warehouse or cafe): an area PRD
  (docs/prd/<system>/<area>/prd.md with the feature map and cross-feature rules) or a feature PRD
  (docs/prd/<system>/<area>/features/<feature>/prd.md), referencing shared module specs in
  docs/architecture/modules/, with correctly formed IDs and open questions instead of guesses. Use when
  documenting requirements for an area (office, inventory, distribution, pos, finance, hris) or a feature.
---

# New PRD

Rules: `docs.md`. Templates and ID conventions: `docs/templates/prd-area-template.md`, `docs/templates/prd-feature-template.md`, `docs/templates/README.md`. Indexes: `docs/prd/README.md` (top level) and `docs/prd/<system>/README.md`. Structure decision: ADR-0013. Write in **Indonesian**.

## 1. Gather Context First
- Read `docs/prd/overview.md`, `glossary.md`, `personas.md`, and `integrations.md` if they exist.
- Identify the system (`warehouse` = Yuli, `cafe` = Seduhan Jodi) and work only in that system's folder.
- For a feature PRD, read the area PRD first (feature map, cross-feature rules, role matrix) and the shared module spec in `docs/architecture/modules/<module>.md` for any `go-core` module the feature uses.
- Read related ADRs (`docs/architecture/adr/`), especially ADR-0004 for anything running at the outlet.
- Ask the user for business inputs you do not have. **Do not invent client business rules** (tax rates, rounding, approval thresholds, workflows). Record unknowns in the open questions table.

## 2. Pick the Level

| Request | Level | File | Template |
|---|---|---|---|
| Whole area in one system, its feature list, rules shared by several features | Area | `docs/prd/<system>/<area>/prd.md` | `prd-area-template.md` |
| One feature's flows, requirements, edge cases | Feature | `docs/prd/<system>/<area>/features/<feature>/prd.md` | `prd-feature-template.md` |
| Behavior of a shared `go-core` module, identical in both systems | Module spec | `docs/architecture/modules/<module>.md` | follow `org.md` |

Systems and codes: `warehouse` → `WRH`, `cafe` → `CAF`; shared module spec → `CORE-<MODULE>`; cross-system → `SYS`. Areas and codes: `office` → `OFC`, `inventory` → `INV`, `distribution` → `DST` (warehouse only), `pos` → `POS` (cafe only), `finance` → `FIN`, `hris` → `HR`. A PRD covers every surface of its area in that system (e.g. cafe HRIS = backoffice admin screens + ESS app).

## 3. Area PRD
1. Create `docs/prd/<system>/<area>/prd.md` from the area template if missing. Status `Draft`, version `0.1`, today's date.
2. Fill the **feature map**: each feature gets a permanent 3-letter code, a kebab-case English folder name, priority, phase, owner, status, and link.
3. Put only rules that apply to more than one feature in the area PRD: `BR-<SYSTEM>-<AREA>-NNN`, `NFR-<SYSTEM>-<AREA>-NNN`, summary role matrix, integrations, release phases. Rules that hold for both systems belong in the shared module spec (`BR-CORE-<MODULE>-NNN`).

## 4. Feature PRD
1. The feature must be in the area PRD's feature map with its code. If not, add it there first (same PR).
2. Create `docs/prd/<system>/<area>/features/<feature>/prd.md` from the feature template.
3. IDs: `FR-<SYSTEM>-<AREA>-<FEATURE>-NNN`, `NFR-<SYSTEM>-<AREA>-<FEATURE>-NNN`, `BR-<SYSTEM>-<AREA>-<FEATURE>-NNN`, numbered per feature, continuing from the highest existing number. Never reuse numbers.
4. One testable statement per FR. Business rules with formulas include a worked example with numbers.
5. Reference area-level rules and the shared module spec instead of copying them. Always cover, where relevant:
   - **Permission detail** per action (roles per outlet, `rbac-lookup.md`)
   - **Offline behavior** for anything used at the outlet
   - **Events** published/consumed
   - **Audit** for sensitive actions
   - **Multi-outlet** scope of each entity touched
6. Remove template guidance blocks.

## 5. Update the Maps
- Changelog row in every PRD you changed.
- Feature status in the area PRD's feature map.
- Area and feature status in `docs/prd/<system>/README.md`. Touch the top-level `docs/prd/README.md` only when a system or a module spec is added.

## 6. Confirm
Summarize the open questions for the user; they usually need the client.
