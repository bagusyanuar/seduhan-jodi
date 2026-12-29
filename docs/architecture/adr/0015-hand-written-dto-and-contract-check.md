# ADR-0015: DTO dan schema Zod tulis tangan dengan contract check terhadap OpenAPI spec, serta nama package `@seduhan/web-core`

| | |
|---|---|
| **Status** | Accepted |
| **Tanggal** | 2026-12-29 |
| **Pengambil keputusan** | Tech lead project (developer sistem warehouse) |
| **Dikonsultasikan ke** | - (developer cafe diberi tahu setelah merge) |
| **Menggantikan** | Keputusan 3 pada ADR-0006; penamaan package `backoffice-core` pada ADR-0011 |
| **Terkait** | ADR-0001, ADR-0006, ADR-0007, ADR-0010, ADR-0011, `docs/architecture/web-foundation.md` |

---

## Konteks

Pada 2026-12-28 saat merencanakan fondasi web (`WEB-FOUNDATION`, epic #79), tim meninjau ulang Keputusan 3 pada ADR-0006 yang menetapkan bahwa tipe DTO dan schema Zod response di-generate dari `api-spec/` ke `@seduhan/api-client` (dengan generator seperti `orval` atau `hey-api`), serta pipeline codegen yang juga menghasilkan tipe server Go.

Dalam praktiknya:

1. Generator OpenAPI ke TypeScript + Zod kerap menghasilkan output yang rapuh atau tidak mendukung seluruh pola spec proyek ini (envelope `Response`/`Meta`, enum tertentu, string desimal, dan aturan Zod v4) tanpa konfigurasi atau patch tambahan.
2. Pada sisi backend (keputusan epic #64), handler Go sudah memakai DTO tulisan tangan agar punya kontrol penuh atas tag validasi dan struktur internal.
3. Proyek tetap membutuhkan jaminan otomatis bahwa tipe dan schema di frontend maupun backend tidak menyimpang dari `api-spec/` sebagai kontrak tunggal.
4. Package logika web bersama yang sebelumnya dinamai `packages/backoffice-core` pada ADR-0011 akan dipakai oleh semua aplikasi web (`apps/warehouse`, `apps/backoffice`, dan potensi aplikasi web lain seperti finance atau HRIS), sehingga nama `backoffice-core` terlalu sempit.

## Faktor Pertimbangan

1. Kontrak `api-spec/` tetap menjadi sumber kebenaran tunggal.
2. Tidak ada ketergantungan pada generator pihak ketiga yang rapuh terhadap versi Zod atau pola OpenAPI tertentu.
3. Kode DTO tetap sederhana, terbaca, dan mudah di-debug di TypeScript maupun Go.
4. Mock repository di frontend memakai validasi schema yang sama dengan data nyata agar tidak menyimpang dari kontrak.
5. Penamaan package bersama mencerminkan cakupan pemakaiannya di seluruh aplikasi web.

## Opsi yang Dipertimbangkan

### Opsi 1: Generator penuh (`hey-api` / `orval`) dengan output TypeScript dan Zod

Menggunakan generator OpenAPI untuk menghasilkan client TypeScript, tipe DTO, dan schema Zod response ke `packages/api-client`.

- **Kelebihan:** Tidak perlu menulis DTO dan schema response secara manual.
- **Kekurangan:** Dukungan generator terhadap Zod v4, envelope generik, dan pola spec khusus sering bermasalah; hasil generate menyulitkan debugging saat ada ketidakcocokan spec.

### Opsi 2: Generator tipe TypeScript saja (tanpa Zod)

Menggunakan generator ringan untuk menghasilkan tipe TypeScript saja, lalu schema Zod ditulis tangan atau validasi runtime dilewati.

- **Kelebihan:** Output tipe lebih sederhana daripada generator Zod.
- **Kekurangan:** Validasi runtime (`parseApiResponse`) tetap membutuhkan schema Zod tulisan tangan atau berisiko tidak tervalidasi saat runtime, sehingga tidak menghilangkan kebutuhan sinkronisasi manual.

### Opsi 3: DTO dan schema Zod ditulis tangan + contract check di FE terhadap `api-spec/`

Menghapus OpenAPI codegen untuk TypeScript dan Go. DTO dan schema Zod ditulis tangan di masing-masing sisi: FE diverifikasi otomatis terhadap `api-spec/` melalui contract check di CI (`z.toJSONSchema()`), sedangkan DTO Go dicocokkan dengan spec secara manual saat review PR (`pr-review` checklist).

- **Kelebihan:** Kontrol penuh atas tipe dan schema Zod v4; tidak ada kode generate yang rapuh; penyimpangan antara DTO FE dan `api-spec/` tertangkap otomatis di CI; mock seed dapat divalidasi dengan schema Zod yang sama; Go tidak perlu dependency OpenAPI runtime/test tambahan.
- **Kekurangan:** Developer perlu menulis DTO dan schema Zod per fitur secara manual, mendaftarkan schema FE ke contract check, dan memeriksa kesesuaian DTO Go saat review PR.

## Keputusan

Kami memilih **Opsi 3: DTO dan schema Zod ditulis tangan + contract check di FE terhadap `api-spec/`**, serta mengganti nama `backoffice-core` menjadi `@seduhan/web-core`:

1. **`api-spec/` tetap menjadi sumber kebenaran tunggal.** Setiap perubahan endpoint tetap dimulai dari pembaruan OpenAPI spec di `api-spec/`.
2. **Frontend (TypeScript / Svelte):**
   - `@seduhan/api-client` (`packages/api-client`) dihapus dan tidak menggunakan `pnpm turbo run generate`.
   - DTO dan schema Zod response per fitur ditulis tangan di `infrastructure/<feature>.dto.ts` (di aplikasi atau `packages/domain/<module>`).
   - Mock seeds di `<feature>.repository.mock.ts` divalidasi menggunakan schema Zod yang sama agar bentuk datanya selalu identik dengan kontrak API.
3. **Contract check Frontend:**
   - Script/test contract check mengubah setiap schema Zod response menjadi JSON Schema memakai `z.toJSONSchema()` dan membandingkannya dengan komponen skema di `api-spec/`.
   - Dijalankan di CI melalui `pnpm turbo run contract`.
4. **Backend (Go):**
   - DTO Go di `modules/<module>/delivery/` ditulis tangan.
   - Kesesuaian DTO Go dengan `api-spec/` (nama field JSON, tipe, required, nullable, enum, dan status code response) diperiksa secara manual saat review PR melalui checklist `pr-review`. Contract check otomatis hanya dijalankan di frontend.
5. **Flutter / Dart:**
   - Client Dart pada ADR-0007 tetap tidak diubah oleh keputusan ini sampai developer cafe meninjau ulang saat pengembangan Flutter dimulai.
6. **Penamaan `@seduhan/web-core`:**
   - Package bersama yang disebut `packages/backoffice-core` pada ADR-0011 resmi bernama **`@seduhan/web-core`** (`packages/web-core`), karena dipakai bersama oleh seluruh aplikasi web.

## Konsekuensi

### Positif

- Tidak ada pipeline codegen TypeScript/Go yang rapuh atau perlu dipelihara di `turbo.json`.
- Schema Zod v4 ditulis langsung sesuai kebutuhan runtime (`parseApiResponse`) dan mudah dibaca.
- Ketidakcocokan antara DTO frontend dan `api-spec/` tertangkap otomatis oleh contract check di CI.
- Mock repository terjamin selaras dengan bentuk response spec karena memakai schema Zod yang sama.

### Negatif / Trade-off

- Setiap endpoint/fitur baru membutuhkan penulisan DTO dan schema Zod secara manual serta pendaftaran ke peta contract check.
- Penyimpangan DTO Go dari `api-spec/` hanya tertangkap saat review PR, bukan oleh check otomatis di CI.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| DTO Go menyimpang dari spec tanpa terdeteksi | Terapkan item checklist Go DTO vs spec pada `pr-review` untuk setiap handler yang berubah |
| Fitur baru lupa mendaftarkan DTO ke contract check | Jadikan pemeriksaan daftar DTO bagian dari checklist review PR (`api-integration` dan `pr-review`) |
| Perbedaan representasi minor antara `z.toJSONSchema()` dan OpenAPI 3.0 | Normalisasi skema di runner contract check (`docs/architecture/web-foundation.md` bagian 8) |
| Mock data tidak sengaja menyimpang dari spec | Jalankan validasi schema Zod pada seed/output mock repository |

## Tindak Lanjut

- [x] Perbarui `AGENTS.md`, rules (`.agents/rules/`), skills (`.agents/skills/`), app notes, `api-spec/README.md`, dan dokumen terkait agar merujuk ke DTO tulis tangan dan `@seduhan/web-core`
- [ ] Implementasikan runner contract check FE (`pnpm turbo run contract`) pada task #84

## Kapan Ditinjau Ulang

- Bila ada bug integrasi karena DTO Go menyimpang dari spec, pertimbangkan validasi response otomatis di Go.
- Jika jumlah endpoint tumbuh sangat besar sehingga penulisan DTO manual menjadi bottleneck, dan tersedia generator OpenAPI yang mendukung Zod v4 serta konvensi spec proyek ini dengan stabil.
- Saat developer cafe memulai aplikasi Flutter dan mengevaluasi apakah pendekatan yang sama atau codegen yang lebih cocok untuk Dart (`ADR-0007`).

## Referensi

- [ADR-0006: Backoffice sebagai SvelteKit SPA](./0006-backoffice-svelte-spa.md)
- [ADR-0011: Pembagian tim per sistem, fondasi bersama lebih dulu, dan kepemilikan modul](./0011-team-split-and-module-ownership.md)
- [Kontrak Fondasi Web (`docs/architecture/web-foundation.md`)](../web-foundation.md)
