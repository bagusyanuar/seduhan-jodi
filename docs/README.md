# Dokumentasi Seduhan Jodi

Pusat dokumentasi untuk **Seduhan Jodi**, sistem ERP untuk bisnis F&B: POS, Office, Finance, HRIS, Inventory, dan Distribution. Owner menjalankan dua bisnis dengan dua sistem terpisah dari satu kode (ADR-0010): Yuli (distributor B2B, dikerjakan lebih dulu) dan Seduhan Jodi (kafe).

Dokumentasi ini tinggal di repo yang sama dengan kode (*docs-as-code*). Setiap perubahan requirement atau keputusan teknis ditulis di sini dan direview lewat pull request, sehingga riwayatnya selalu bisa dilacak.

---

## Peta Dokumentasi

| Folder | Isi | Pembaca utama | Status |
|---|---|---|---|
| [`prd/`](./prd/) | Requirement produk: overview, glossary, persona, integrasi, PRD dan user story per sistem (`prd/warehouse/`, `prd/cafe/`), spek modul bersama di `architecture/modules/` | Product, client, semua tim | Draft (index tersedia) |
| [`architecture/`](./architecture/) | Gambaran sistem, spek modul bersama (`modules/`), batas modul dan event, data model, Architecture Decision Records (ADR) | Engineer | Draft (ADR tersedia) |
| [`api/`](./api/) | Panduan dan konvensi API (spec OpenAPI ada di `api-spec/` di root repo) | Engineer BE, FE, dan mobile | Direncanakan |
| [`guides/`](./guides/) | Onboarding developer, setup lokal, konvensi kode, alur kerja git | Engineer baru | Draft (setup lokal tersedia) |
| [`operations/`](./operations/) | Runbook deploy, setup hardware outlet (tablet, printer, edge server), troubleshooting | DevOps, tim support | Direncanakan |
| [`templates/`](./templates/) | Template PRD, ADR, dan user story | Semua penulis dokumen | Aktif |

Status: **Direncanakan**, lalu **Draft**, lalu **Aktif**. Perbarui kolom ini setiap kali sebuah folder mulai diisi.

---

## Mulai dari Mana?

- **Baru bergabung di project?** Baca `prd/overview.md`, lalu `architecture/overview.md`, lalu `guides/`.
- **Mau mengerjakan fitur?** Cari PRD area-nya di `prd/<sistem>/<area>/` (sistem `warehouse` atau `cafe`; ADR-0013), spek modul bersama di `architecture/modules/`, katalog event di `architecture/modules-and-events.md`, kontrak fondasi backend di `architecture/platform.md`, kontrak fondasi web di `architecture/web-foundation.md`, kontrak komponen input form di `architecture/ui-form-inputs.md`, kontrak teknis modul `org` di `architecture/modules/org-contract.md`, rancangan layar Office warehouse di `architecture/web-office.md`, kontrak teknis modul `inventory` di `architecture/modules/inventory-contract.md`, rancangan layar barang warehouse di `architecture/web-inventory.md`, rancangan SSO (belum dibangun) di `architecture/sso.md`, lalu cek ADR terkait di `architecture/adr/`.
- **Mau mengambil keputusan teknis besar?** Tulis ADR baru memakai template di `templates/`.
- **Bingung istilah F&B atau akuntansi?** Lihat `prd/glossary.md`.

---

## Ringkasan Sistem

Gambaran singkat sebagai konteks. Detailnya ada di `architecture/`.

| Bagian | Stack | Keterangan |
|---|---|---|
| Backend cloud | Go (Fiber, GORM, PostgreSQL) | Modular monolith: aplikasi backend per sistem (`apps/warehouse-api` untuk Yuli, `apps/cafe-api` untuk Seduhan Jodi) dengan modul dan fondasi bersama di `packages/go-core`, dihubungkan `go.work`. Lihat ADR-0002, ADR-0010, dan ADR-0012 |
| Database | PostgreSQL | Satu database per sistem (Yuli dan Seduhan Jodi), schema dan migration per modul. Lihat ADR-0008 dan ADR-0010 |
| POS, KDS, ESS | Flutter | Aplikasi tablet Android dan iPad. Lihat ADR-0003 |
| Offline-first POS | PowerSync | Sync Postgres ke SQLite di setiap tablet, upload lewat Go API. Lihat ADR-0004 |
| Aplikasi web | SvelteKit | `warehouse` untuk sistem Yuli (Inventory, Distribution, Finance, Office) dan `cafe` untuk sistem Seduhan Jodi (POS, Inventory, Finance, HRIS, Office). Lihat ADR-0006 dan ADR-0010 |
| Monorepo | pnpm workspace + Turborepo | Ditambah `go.mod`/`go.work` untuk Go dan pub workspace untuk Dart. Lihat ADR-0001 |
| Kontrak API | OpenAPI | Satu spec, di-generate ke server Go, client TypeScript, dan client Dart |

---

## Aturan Menulis Dokumentasi

1. **Format Markdown.** Diagram memakai [Mermaid](https://mermaid.js.org/) supaya bisa di-diff dan direview. Hindari `.docx` atau gambar diagram yang tidak bisa diedit.
2. **Header status di setiap dokumen.** Cantumkan status (`Draft` / `Review` / `Approved` / `Deprecated`), versi, pemilik dokumen, dan tanggal update terakhir.
3. **Perubahan lewat pull request.** Perubahan requirement yang berdampak ke kode masuk ke PR yang sama dengan kodenya, atau di-link dari PR tersebut.
4. **Keputusan teknis dicatat sebagai ADR.** ADR tidak diedit setelah diterima. Kalau keputusan berubah, buat ADR baru yang menggantikan (*supersede*) ADR lama.
5. **Tidak ada data sensitif.** Kontrak, harga, kredensial, dan data pribadi client atau karyawan tidak disimpan di repo.
6. **Satu topik per file.** Lebih baik beberapa file kecil yang saling me-link daripada satu file raksasa.
7. **Penamaan file** memakai `kebab-case.md`. ADR diberi nomor urut: `0001-judul-keputusan.md`.

---

## Roadmap Dokumentasi

> Checklist ini hanya untuk fase penyusunan dokumentasi awal. Begitu pengembangan dimulai, progres pekerjaan dilacak di issue tracker tim, bukan di file repo, supaya tidak terjadi konflik antar developer.

- [x] `docs/README.md`: peta dokumentasi (dokumen ini)
- [x] `templates/`: template PRD, ADR, dan user story
- [x] `prd/`: overview, glossary, persona, integrasi antar area (draft)
- [x] `architecture/adr/`: ADR awal (monorepo, Go modular monolith, Flutter, PowerSync, konfigurasi AI agent)
- [ ] `architecture/`: overview sistem (belum), spek modul bersama, katalog modul dan event, kontrak platform `platform.md` (draft), kontrak fondasi web `web-foundation.md` (draft), dan kontrak komponen input form `ui-form-inputs.md` (draft)
- [ ] `prd/warehouse/`: PRD sistem warehouse/Yuli (fase 1; area Office, Inventory, Distribution, dan Finance dalam draft; PRD fitur Distribution dan Finance menyusul)
- [ ] `prd/cafe/`: PRD sistem cafe/Seduhan Jodi
- [ ] `guides/`: setup lokal ([`setup-lokal.md`](./guides/setup-lokal.md), draft) dan konvensi
- [ ] `api/`: konvensi API
- [ ] `operations/`: setup hardware outlet
