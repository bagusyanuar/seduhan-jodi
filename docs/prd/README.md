# Product Requirements (PRD)

Owner menjalankan dua bisnis dengan **dua sistem terpisah** dari satu kode (ADR-0010):

- **Sistem warehouse** (bisnis Yuli): distributor B2B yang memasok cafe Seduhan Jodi dan cafe lain. Dikerjakan lebih dulu.
- **Sistem cafe** (bisnis Seduhan Jodi): jaringan kafe dengan banyak outlet.

Dokumentasi produk disusun **per sistem**, sesuai pembagian tim, ditambah dokumen lintas sistem dan spek modul bersama (ADR-0013).

---

## Dokumen Lintas Sistem

Milik bersama. Perubahan direview pemilik kedua sistem.

| Dokumen | Isi | Status |
|---|---|---|
| [`overview.md`](./overview.md) | Gambaran produk, scope, stakeholder, struktur organisasi client, fase rilis | Draft |
| [`glossary.md`](./glossary.md) | Istilah F&B, gudang, akuntansi, dan HR | Draft |
| [`personas.md`](./personas.md) | Persona pengguna kedua sistem | Draft |
| [`integrations.md`](./integrations.md) | Alur antar area di dalam sistem dan hubungan kedua sistem (manual di fase awal, integrasi di fase 2) | Draft |

## Sistem

| Sistem | Folder | Prefiks ID | Aplikasi | Pemilik |
|---|---|---|---|---|
| Warehouse (Yuli) | [`warehouse/`](./warehouse/README.md) | `WRH` | `warehouse` (web) | Developer sistem warehouse |
| Cafe (Seduhan Jodi) | [`cafe/`](./cafe/README.md) | `CAF` | Backoffice cafe (web), `pos`, `kds`, `ess` | Developer sistem cafe |

## Spek Modul Bersama

Perilaku modul `packages/go-core` yang sama di kedua sistem ada di [`../architecture/modules/`](../architecture/modules/). PRD sistem merujuk spek ini, tidak menyalinnya.

| Spek | Modul | Status |
|---|---|---|
| [`org.md`](../architecture/modules/org.md) | Auth, user, role, permission, company, lokasi | Draft |
| [`inventory.md`](../architecture/modules/inventory.md) | Barang, satuan, stok | Draft (barang, satuan, stok, opname, penyesuaian) |
| [`procurement.md`](../architecture/modules/procurement.md) | Supplier, purchase order, penerimaan barang, tagihan supplier, retur pembelian | Draft |
| [`finance.md`](../architecture/modules/finance.md) | Akun, jurnal, periode, kas dan bank, hutang, piutang, saldo awal | Draft |

## Level Dokumen

| Level | Lokasi | Isi |
|---|---|---|
| Produk | `prd/overview.md` (+ glossary, persona, integrasi) | Gambaran seluruh produk dan hal lintas sistem |
| Area | `prd/<sistem>/<area>/prd.md` | PRD global area di satu sistem: tujuan, scope, **peta fitur**, aturan lintas fitur, matriks role ringkas, integrasi, fase rilis |
| Fitur | `prd/<sistem>/<area>/features/<fitur>/prd.md` + `user-stories.md` | PRD detail: user flow, FR, BR spesifik, edge case, permission, acceptance criteria, user story |
| Spek modul | `architecture/modules/<modul>.md` | Business rule, NFR, data, permission, dan event yang sama di kedua sistem |

Template: [`../templates/prd-area-template.md`](../templates/prd-area-template.md), [`../templates/prd-feature-template.md`](../templates/prd-feature-template.md), [`../templates/user-story-template.md`](../templates/user-story-template.md). Gunakan skill `new-prd` dan `new-user-story`. Konvensi ID: [`../templates/README.md`](../templates/README.md#konvensi-id).

## Aturan

- Kebutuhan khusus satu sistem hanya ditulis di PRD sistem itu (contoh: PIN staff hanya di sistem cafe).
- Perilaku modul bersama ditulis di spek modul, dan PRD sistem merujuknya.
- Setiap sistem mengelola index area dan fiturnya sendiri di `README.md` sistem.
- Nama folder fitur memakai kebab-case bahasa Inggris. Kode fitur 3 huruf didaftarkan di peta fitur PRD area sebelum PRD fiturnya ditulis.
- Status pekerjaan tidak dicatat di sini, melainkan di GitHub Issues dan Projects.

Status dokumen: **Direncanakan**, **Draft**, **Review**, **Approved**.
