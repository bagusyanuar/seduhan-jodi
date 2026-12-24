---
name: new-adr
description: >-
  Create a new Architecture Decision Record in docs/architecture/adr/ from the template, with the
  next number, and register it in the ADR index; or supersede an existing ADR. Use when a significant
  technical decision is made or changed.
---

# New ADR

Rules: `docs.md`. Template: `docs/templates/adr-template.md`. Write the ADR in **Indonesian**.

## 1. Is an ADR Needed?
Yes, if the decision is hard to reverse or affects several apps/modules: technology choice, architecture pattern, data ownership, sync strategy, security model, cross-cutting convention. No, for local implementation details.

## 2. Create
1. Next number: highest `NNNN` in `docs/architecture/adr/` on the latest `main` + 1, zero-padded to 4 digits. If another ADR with the same number merges first, renumber this one (file name, title, index row, references) before merging.
2. File: `docs/architecture/adr/NNNN-<kebab-case-title>.md`, copied from the template.
3. Fill every section:
   - **Konteks:** neutral description of the problem and constraints.
   - **Opsi:** at least two real options, each with pros and cons.
   - **Keputusan:** chosen option and why, tied to the decision drivers.
   - **Konsekuensi:** positive, negative, risks with mitigations.
   - **Kapan Ditinjau Ulang:** concrete triggers.
   - Status `Proposed` unless the user confirms the decision is made (`Accepted`). Date = today.
4. Remove template guidance (`> ...` blocks, `<!-- -->`).
5. Add a row to the table in `docs/architecture/adr/README.md`.

## 3. Supersede
When a decision changes:
1. Create a new ADR as above, with `Menggantikan: ADR-XXXX` and context explaining what changed.
2. In the old ADR, change **only** the status to `Superseded oleh ADR-YYYY`. Do not edit its content.
3. Update both rows in the ADR index.
4. Update `AGENTS.md`, rules, and docs that cite the old decision.

## 4. Confirm
Show the user the drafted ADR and ask before marking it `Accepted`.
