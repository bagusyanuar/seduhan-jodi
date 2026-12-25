# Sistem Cafe (Seduhan Jodi)

Sistem untuk jaringan kafe Seduhan Jodi dengan banyak outlet: POS offline-first, dapur (KDS), stok dan pembelian per outlet, keuangan, dan HRIS.

| | |
|---|---|
| **Prefiks ID** | `CAF` |
| **Aplikasi** | Backoffice cafe (web, nama final menyusul), `apps/pos`, `apps/kds`, `apps/ess` (Flutter), `apps/cafe-api` (backend) |
| **Modul backend** | `org`, `catalog`, `sales`, `inventory`, `procurement`, `hr`, nanti `finance` |
| **Pemilik** | Developer sistem cafe (ADR-0011) |
| **Fase** | Menyusul setelah sistem warehouse (ADR-0010) |

## Area (direncanakan)

| Area | Folder | Kode area | Modul backend | Spek modul bersama | Catatan |
|---|---|---|---|---|---|
| Office | `office/` | `OFC` | `org` | [`org.md`](../../architecture/modules/org.md) | Ditambah outlet, perangkat, penugasan role per outlet |
| POS | `pos/` | `POS` | `sales`, `catalog` | Tidak ada (khusus sistem ini) | Termasuk PIN staff dan approval supervisor |
| Inventory | `inventory/` | `INV` | `inventory`, `procurement` | `inventory.md`, `procurement.md` | Stok per outlet, PO outlet, resep (`RCP`), transfer antar outlet (`TRF`) |
| Finance | `finance/` | `FIN` | `finance` | `finance.md` | |
| HRIS | `hris/` | `HR` | `hr` | Tidak ada | Termasuk aplikasi ESS |

Belum ada PRD di folder ini. Dokumen lintas sistem yang sudah relevan: [overview](../overview.md), [glossary](../glossary.md), [personas](../personas.md), [integrations](../integrations.md).
