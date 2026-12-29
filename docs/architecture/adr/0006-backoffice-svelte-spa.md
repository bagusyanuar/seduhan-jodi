# ADR-0006: Backoffice sebagai SvelteKit SPA dengan UI library sendiri dan client API hasil generate

| | |
|---|---|
| **Status** | Accepted, keputusan 3 digantikan oleh ADR-0015 |
| **Tanggal** | 2026-12-24 |
| **Pengambil keputusan** | Tech lead project |
| **Dikonsultasikan ke** | - |
| **Menggantikan** | - |
| **Terkait** | ADR-0001, ADR-0002, ADR-0003 |

---

## Konteks

Backoffice dipakai staf kantor untuk Office, Finance, Warehouse, dan admin HRIS. Aplikasinya berada di balik login, tidak butuh SEO, dan seluruh logika bisnis serta otorisasi ada di Go API (ADR-0002).

Tim sudah punya konvensi frontend yang matang dari project sebelumnya (flex-fe): SvelteKit SPA, Svelte 5 runes, Clean Architecture per feature, TanStack Query/Table, superforms + Zod, dan Tailwind v4. Di project itu, DTO dan schema Zod untuk response ditulis manual dan sempat tidak sinkron dengan backend (nama field dan bentuk `meta` berbeda dari dokumentasi).

Di monorepo ini, kontrak API sudah satu sumber berupa OpenAPI di `api-spec/` (ADR-0001). Ada tiga keputusan yang perlu diambil: mode rendering, sumber komponen UI, dan cara mendapatkan tipe API.

## Faktor Pertimbangan

1. Arsitektur sederhana: satu server saja (Go API)
2. Memakai ulang konvensi yang sudah dikuasai tim
3. Kontrak FE dan BE tidak bisa tidak sinkron
4. Kontrol penuh atas komponen UI dan brand client
5. Token desain bisa dibagi dengan aplikasi Flutter

## Opsi yang Dipertimbangkan

### Rendering

- **SSR (SvelteKit dengan server Node):** butuh server kedua, lapisan auth ganda, dan tidak ada manfaat SEO untuk aplikasi internal.
- **SPA (`adapter-static`, `ssr = false`):** deploy statis ke CDN, Go API satu-satunya server, dan semua rules flex-fe langsung berlaku.

### Komponen UI

- **`dystopia-linear-lib`** (library komponen dari project sebelumnya): siap pakai, tapi siklus rilisnya di repo terpisah dan gaya visualnya terikat ke project lain.
- **UI library sendiri di `packages/ui`:** kontrol penuh, berkembang bersama kebutuhan ERP (tabel padat, input mata uang, pemilih outlet), dan token bisa diambil dari sumber yang sama dengan Flutter.

### Tipe API

- **DTO dan schema Zod ditulis manual (pola flex-fe):** rawan tidak sinkron dengan backend.
- **Di-generate dari OpenAPI:** tipe TypeScript dan schema Zod response dihasilkan dari `api-spec/` ke `packages/api-client`.

## Keputusan

1. **Backoffice adalah SvelteKit SPA** (`adapter-static`, `ssr = false`).
2. **Komponen UI dibangun sendiri di `packages/ui` (`@seduhan/ui`)**, tidak memakai `dystopia-linear-lib`. Prinsip visual (anti AI slop, role warna, density token) diadaptasi dari project sebelumnya. Palet brand menunggu identitas client.
3. **Tipe DTO dan schema Zod response di-generate** dari `api-spec/` ke `packages/api-client` (misalnya dengan orval atau hey-api plus output Zod). Yang tetap ditulis manual: entity domain, mapper DTO ke entity, schema form, dan mock repository.

Konvensi detail ada di `.agents/rules/svelte-*.md`, `design-system.md`, `backoffice-layout.md`, dan skill `feature-architecture` serta `api-integration`.

## Konsekuensi

### Positif

- Satu server untuk di-deploy dan diamankan. Backoffice cukup di-hosting statis.
- Perubahan kontrak API langsung terlihat sebagai error compile atau validasi di frontend.
- Komponen UI bisa dirancang khusus untuk kebutuhan ERP.

### Negatif / Trade-off

- `packages/ui` harus dibangun dari awal: button, field, dialog, combobox, data table, toast, dan lainnya. Ini menambah pekerjaan di awal proyek.
- Butuh pipeline codegen dan pemilihan generator yang mendukung output Zod.
- Tidak ada rendering di server, sehingga load awal bergantung pada bundle JS (bukan masalah untuk aplikasi internal).

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Pembangunan `packages/ui` memperlambat fitur awal | Mulai dari primitif yang paling sering dipakai, dan pakai pola serta struktur dari project sebelumnya sebagai referensi |
| Generator Zod tidak mendukung pola spec tertentu | Uji generator terhadap spec awal (envelope, pagination, enum, decimal string) sebelum dikunci |
| Mock repository tidak sinkron dengan API | Mock wajib mengikuti kontrak perilaku yang sama, dan diaudit sebelum rilis |

## Tindak Lanjut

- [ ] Pilih generator OpenAPI untuk TypeScript dan Zod, lalu uji dengan spec awal
- [ ] Scaffold `apps/backoffice` dan `packages/ui` beserta `theme.css` dan density token
- [ ] Siapkan sumber design token bersama untuk Svelte dan Flutter
- [ ] Minta identitas brand dari client (logo, warna utama)

## Kapan Ditinjau Ulang

- Jika backoffice butuh halaman publik yang memerlukan SEO atau rendering server.
- Jika pemeliharaan `packages/ui` terlalu berat dibanding memakai library pihak ketiga.

## Referensi

- [SvelteKit: single-page apps](https://svelte.dev/docs/kit/single-page-apps)
- [sveltekit-superforms](https://superforms.rocks)
