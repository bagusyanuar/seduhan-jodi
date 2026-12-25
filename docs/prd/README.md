# Product Requirements (PRD)

Requirement produk Seduhan Jodi, dibagi per **area produk** sesuai cara client melihat sistemnya: POS, Warehouse, Distribution, Finance, HRIS, dan Office.

Owner menjalankan dua bisnis dengan **dua sistem terpisah** dari satu kode (ADR-0010): **sistem Yuli** (distributor B2B yang juga memasok cafe lain, dikerjakan lebih dulu) dan **sistem Seduhan Jodi** (cafe, banyak outlet). PRD tetap dibagi per area. Area yang dipakai kedua sistem (Warehouse, Finance, Office) menulis perbedaan per sistem di PRD area-nya, dan setiap fitur di peta fitur mencantumkan sistem yang memakainya.

Satu area bisa mencakup beberapa aplikasi teknis. Contohnya, HRIS mencakup layar admin di backoffice Seduhan Jodi **dan** aplikasi ESS di ponsel karyawan. PRD sebuah area mencakup semua permukaan (surface) untuk area itu.

Template: [`../templates/prd-area-template.md`](../templates/prd-area-template.md) (PRD global area), [`../templates/prd-feature-template.md`](../templates/prd-feature-template.md) (PRD fitur), dan [`../templates/user-story-template.md`](../templates/user-story-template.md). Gunakan skill `new-prd` dan `new-user-story`.

---

## Dokumen Lintas Area

| Dokumen | Isi | Status |
|---|---|---|
| [`overview.md`](./overview.md) | Gambaran produk, scope, stakeholder, struktur organisasi client (Seduhan Jodi, Yuli, outlet), fase rilis | Draft |
| [`glossary.md`](./glossary.md) | Istilah F&B, gudang, akuntansi, dan HR yang dipakai di semua area | Draft |
| [`personas.md`](./personas.md) | Persona pengguna lintas area (kasir, waiter, supervisor, dapur, outlet manager, staf gudang dan admin penjualan Yuli, purchasing, finance, HR, owner) | Draft |
| [`integrations.md`](./integrations.md) | Alur antar area: penjualan → stok → jurnal, penerimaan barang → hutang, payroll → jurnal, dan hubungan sistem Seduhan Jodi dengan sistem Yuli (manual di fase awal, integrasi di fase 2) | Draft |

## Area Produk

| Area | Folder | Kode area | Sistem | Permukaan (app) | Modul backend | Status |
|---|---|---|---|---|---|---|
| POS | [`pos/`](./pos/) | `POS` | Seduhan Jodi | `pos` (tablet), `kds`, laporan dan menu di backoffice Seduhan Jodi | `sales`, `catalog` | Direncanakan |
| Warehouse | [`warehouse/`](./warehouse/) | `WH` | Keduanya | `warehouse` (Yuli), backoffice Seduhan Jodi | `inventory`, `procurement` | Direncanakan |
| Distribution | [`distribution/`](./distribution/) | `DST` | Yuli | `warehouse` | `distribution` | Direncanakan |
| Finance | [`finance/`](./finance/) | `FIN` | Keduanya | `warehouse` (Yuli), backoffice Seduhan Jodi | `finance` | Direncanakan |
| HRIS | [`hris/`](./hris/) | `HR` | Seduhan Jodi (Yuli diputuskan nanti) | backoffice Seduhan Jodi (admin), `ess` (ponsel karyawan) | `hr` | Direncanakan |
| Office | [`office/`](./office/) | `OFC` | Keduanya | `warehouse` (Yuli), backoffice Seduhan Jodi | `org` | Direncanakan |
| Lintas area | dokumen di root `prd/` | `SYS` | Keduanya | semua | sync, audit, notifikasi, integrasi | - |

**Pembagian catalog:** menu, kategori, harga, modifier, dan promo masuk **POS** (fitur `CAT`). Resep, bahan baku, dan konversi satuan masuk **Warehouse** (fitur `RCP`). Keduanya berhubungan lewat resep: menu POS merujuk resep yang dikelola Warehouse.

**Pembagian Warehouse dan Distribution:** Warehouse mencakup stok, resep, dan pembelian ke supplier, dipakai **kedua** sistem (gudang Yuli dan outlet Seduhan Jodi). Distribution mencakup penjualan B2B Yuli ke customer-nya, termasuk ke Seduhan Jodi, dan hanya ada di sistem Yuli.

**Nama aplikasi vs area:** aplikasi web sistem Yuli bernama `warehouse`, tapi area Warehouse (stok dan pembelian) juga muncul di backoffice Seduhan Jodi.

Status: **Direncanakan**, **Draft**, **Review**, **Approved**. Status rinci ada di header setiap PRD.

## Tiga Level Dokumen

| Level | Lokasi | Isi |
|---|---|---|
| 1. Produk | `prd/overview.md` (+ glossary, persona, integrasi) | Gambaran seluruh produk dan hal lintas area |
| 2. Area | `prd/<area>/prd.md` | PRD global area: tujuan, scope, **peta fitur** (dengan kode fitur), aturan lintas fitur (NFR, business rule umum, matriks role ringkas), integrasi, fase rilis |
| 3. Fitur | `prd/<area>/features/<fitur>/prd.md` + `user-stories.md` | PRD detail: user flow, FR, BR spesifik, edge case, permission detail, acceptance criteria, user story |

PRD fitur mewarisi aturan dari PRD global area dan cukup merujuknya, tanpa menyalin isinya.

## Struktur per Area

```
prd/pos/
├── prd.md                    # PRD global POS (template: prd-area-template.md)
└── features/
    ├── ordering/             # kode fitur ORD
    │   ├── prd.md            # PRD fitur (template: prd-feature-template.md)
    │   └── user-stories.md
    ├── payment/              # kode fitur PAY
    └── ...
```

Nama folder fitur memakai kebab-case bahasa Inggris. Kode fitur 3 huruf didaftarkan di peta fitur PRD global area sebelum PRD fiturnya ditulis.

## Aturan

- Format ID: `<JENIS>-<AREA>-<FITUR>-NNN` untuk requirement fitur dan `<JENIS>-<AREA>-NNN` untuk aturan lintas fitur (lihat [konvensi ID](../templates/README.md#konvensi-id)). Penomoran per fitur, sehingga penulis fitur berbeda tidak bentrok.
- Satu fitur dipegang satu pemilik, yang tercatat di peta fitur PRD global area.
- Perubahan requirement lewat PR yang direview pemilik area. Perubahan yang berdampak ke area lain juga direview pemilik area tersebut.
- Status pekerjaan tidak dicatat di sini, melainkan di GitHub Issues dan Projects.
