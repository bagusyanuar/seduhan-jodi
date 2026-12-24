---
name: new-prd
description: >-
  Create or extend a Product Requirement Document for a product area under docs/prd/<area>/
  from the template, with correctly numbered FR/NFR/BR IDs and open questions instead of guesses.
  Use when documenting requirements for a product area (pos, warehouse, finance, hris, office) or a large feature.
---

# New PRD

Rules: `docs.md`. Template and ID conventions: `docs/templates/prd-template.md`, `docs/templates/README.md`. Write in **Indonesian**.

## 1. Gather Context First
- Read `docs/prd/overview.md`, `glossary.md`, and `personas.md` if they exist.
- Read related ADRs (`docs/architecture/adr/`), especially ADR-0004 for anything running on the POS.
- Ask the user for business inputs you do not have. **Do not invent client business rules** (tax rates, rounding, approval thresholds, workflows). Record unknowns in **Pertanyaan Terbuka**.

## 2. Create
1. Area folder and code(s), per `docs/prd/README.md`: `pos` → `POS`, `CAT`; `warehouse` → `INV`, `PRC`; `finance` → `FIN`; `hris` → `HR`; `office` → `ORG`; cross-area → `SYS`. A PRD covers every surface of its area (e.g. HRIS = backoffice admin screens + ESS app).
2. File: `docs/prd/<area>/prd.md` from the template. Status `Draft`, version `0.1`, today's date.
3. Fill sections in order; for sections that do not apply write "Tidak berlaku" with a reason.
4. Numbering: `FR-<CODE>-001`, `NFR-<CODE>-001`, `BR-<CODE>-001`, continuing from the highest existing number if the PRD already exists. Never reuse numbers.
5. One testable statement per FR. Business rules with formulas include a worked example with numbers.
6. Always cover, for this project:
   - **Role/permission matrix** (per-outlet roles from `rbac-lookup.md`)
   - **Offline behavior** for anything used at the outlet
   - **Events** published/consumed with other modules
   - **Audit** requirements for sensitive actions
   - **Multi-outlet** scope of each entity
7. Remove template guidance blocks.

## 3. Update the Map
- Add a changelog row in the PRD.
- Update the status table and roadmap in `docs/README.md` if this is the first document in `prd/`.

## 4. Confirm
Summarize the open questions for the user; they usually need the client.
