---
description: Rules for writing and updating product and architecture documentation under docs/.
trigger: glob
globs: docs/**
paths:
  - "docs/**"
---

# Documentation Rules

Full conventions: `docs/README.md` and `docs/templates/README.md`.

- **Language:** documents in `docs/` are written in **Indonesian**. Technical terms, code, and identifiers stay as-is.
- **Start from a template** in `docs/templates/` (use the `new-prd`, `new-adr`, `new-user-story` skills).
- **Header block required:** status, version, owner, last updated date.
- **PRD levels:** product (`docs/prd/overview.md`), area (`docs/prd/<area>/prd.md`, with the feature map), feature (`docs/prd/<area>/features/<feature>/prd.md` + `user-stories.md`). Feature PRDs reference the area PRD instead of copying it.
- **IDs:** feature level `<TYPE>-<AREA>-<FEATURE>-NNN` (e.g. `FR-POS-PAY-004`), area level `<TYPE>-<AREA>-NNN` (e.g. `NFR-POS-003`). Area codes `POS`, `WH`, `DST`, `FIN`, `HR`, `OFC`, `SYS`; 3-letter feature codes are registered in the area PRD's feature map. Numbers are never reused; removed items are struck through with a reason.
- **ADRs:** an `Accepted` ADR is never edited (typo and link fixes only). Changed decisions get a new ADR, and the old one becomes `Superseded oleh ADR-XXXX`. Update `docs/architecture/adr/README.md` for every new ADR.
- **ADR number collisions:** take the next free number when opening the PR. If another ADR with the same number merges first, the later PR renumbers (file name, title, index row, references) before merging.
- **Progress is not tracked in docs.** Day-to-day status lives in the team's issue tracker; docs hold requirements and decisions only.
- **Diagrams:** Mermaid only. No binary diagrams.
- **No sensitive data:** no contracts, prices agreed with the client, credentials, or personal data.
- **Keep the map current:** when a folder gets its first document or a roadmap item is done, update the status table and roadmap in `docs/README.md`.
- File names: `kebab-case.md`.
