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
- **Docs per system (ADR-0013):** cross-system docs at `docs/prd/` root (`overview`, `glossary`, `personas`, `integrations`; shared). System PRDs under `docs/prd/warehouse/` (Yuli, owned by the warehouse developer) and `docs/prd/cafe/` (Seduhan Jodi, owned by the cafe developer), each with its own `README.md` index. Behavior of shared `go-core` modules lives once in `docs/architecture/modules/<module>.md` (shared).
- **PRD levels:** product (`docs/prd/overview.md`), area (`docs/prd/<system>/<area>/prd.md`, with the feature map), feature (`docs/prd/<system>/<area>/features/<feature>/prd.md` + `user-stories.md`). Feature PRDs reference the area PRD and the shared module spec instead of copying them.
- **Stay in your system's folder:** a need of only one system is written only in that system's PRD (e.g. POS staff PIN only under `prd/cafe/`). Never add system-specific sections to the shared module spec; differences become configuration options there. Changes to cross-system docs and module specs are reviewed by both system owners.
- **IDs:** feature level `<TYPE>-<SYSTEM>-<AREA>-<FEATURE>-NNN` (e.g. `FR-WRH-INV-PRC-004`, `FR-CAF-POS-PIN-003`), area level `<TYPE>-<SYSTEM>-<AREA>-NNN`, shared module spec `<TYPE>-CORE-<MODULE>-NNN` (e.g. `BR-CORE-ORG-004`), cross-system `<TYPE>-SYS-NNN`. System codes `WRH`, `CAF`; area codes `OFC`, `INV`, `DST`, `POS`, `FIN`, `HR`; 3-letter feature codes are registered in the area PRD's feature map. Numbers are never reused; removed items are struck through with a reason. If two PRs add the same number to a shared document, the later PR renumbers before merging.
- **ADRs:** an `Accepted` ADR is never edited (typo and link fixes only). Changed decisions get a new ADR, and the old one becomes `Superseded oleh ADR-XXXX`. Update `docs/architecture/adr/README.md` for every new ADR.
- **ADR number collisions:** take the next free number when opening the PR. If another ADR with the same number merges first, the later PR renumbers (file name, title, index row, references) before merging.
- **Progress is not tracked in docs.** Day-to-day status lives in the team's issue tracker; docs hold requirements and decisions only.
- **Diagrams:** Mermaid only. No binary diagrams.
- **No sensitive data:** no contracts, prices agreed with the client, credentials, or personal data.
- **Keep the map current:** when a folder gets its first document or a roadmap item is done, update the status table and roadmap in `docs/README.md`.
- File names: `kebab-case.md`.
