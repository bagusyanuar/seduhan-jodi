# Product Requirements (PRD)

Requirement produk Seduhan Jodi, dibagi per **area produk** sesuai cara client melihat sistemnya: POS, Warehouse, Finance, HRIS, dan Office.

Satu area bisa mencakup beberapa aplikasi teknis. Contohnya, HRIS mencakup layar admin di backoffice **dan** aplikasi ESS di ponsel karyawan. PRD sebuah area mencakup semua permukaan (surface) untuk area itu.

Template: [`../templates/prd-template.md`](../templates/prd-template.md) dan [`../templates/user-story-template.md`](../templates/user-story-template.md). Gunakan skill `new-prd` dan `new-user-story`.

---

## Dokumen Lintas Area

| Dokumen | Isi | Status |
|---|---|---|
| [`overview.md`](./overview.md) | Gambaran produk, scope, stakeholder, struktur organisasi client (company, outlet), fase rilis | Direncanakan |
| [`glossary.md`](./glossary.md) | Istilah F&B, gudang, akuntansi, dan HR yang dipakai di semua area | Direncanakan |
| [`personas.md`](./personas.md) | Persona pengguna lintas area (kasir, waiter, supervisor, dapur, staf gudang, finance, HR, owner) | Direncanakan |
| [`integrations.md`](./integrations.md) | Alur antar area: penjualan → stok → jurnal, penerimaan barang → hutang, payroll → jurnal | Direncanakan |

## Area Produk

| Area | Folder | Kode ID | Permukaan (app) | Modul backend | Status |
|---|---|---|---|---|---|
| POS | [`pos/`](./pos/) | `POS`, `CAT` | `pos` (tablet), `kds`, laporan penjualan di `backoffice` | `sales`, `catalog` | Direncanakan |
| Warehouse | [`warehouse/`](./warehouse/) | `INV`, `PRC` | `backoffice` | `inventory`, `procurement` | Direncanakan |
| Finance | [`finance/`](./finance/) | `FIN` | `backoffice` | `finance` | Direncanakan |
| HRIS | [`hris/`](./hris/) | `HR` | `backoffice` (admin), `ess` (ponsel karyawan) | `hr` | Direncanakan |
| Office | [`office/`](./office/) | `ORG` | `backoffice` (outlet, perangkat, user, role, pengaturan) | `org` | Direncanakan |
| Lintas area | dokumen di root `prd/` | `SYS` | semua | sync, audit, notifikasi, integrasi | - |

**Pembagian catalog:** menu, kategori, harga, modifier, dan promo masuk **POS** (`CAT`). Resep, bahan baku, dan konversi satuan masuk **Warehouse** (`INV`). Keduanya berhubungan lewat resep: menu POS merujuk resep yang dikelola Warehouse.

Status: **Direncanakan**, **Draft**, **Review**, **Approved**. Status rinci ada di header setiap PRD.

## Struktur per Area

```
prd/<area>/
├── prd.md            # PRD area
└── user-stories.md   # user story area
```

Jika `prd.md` sebuah area menjadi terlalu besar, pecah per fitur (misalnya `pos/ordering.md`, `pos/payment.md`) dan jadikan `pos/README.md` sebagai index-nya.

## Aturan

- Nomor ID requirement (`FR-`, `NFR-`, `BR-`, `US-`) dihitung per kode, dan diberikan oleh pemilik area.
- Perubahan requirement lewat PR yang direview pemilik area. Perubahan yang berdampak ke area lain juga direview pemilik area tersebut.
- Status pekerjaan tidak dicatat di sini, melainkan di GitHub Issues dan Projects.
