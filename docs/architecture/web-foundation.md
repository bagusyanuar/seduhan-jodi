# Kontrak Fondasi Web: tooling, `@seduhan/ui`, `@seduhan/web-core`, dan `apps/warehouse`

| | |
|---|---|
| **Paket** | `packages/config`, `packages/design-tokens`, `packages/ui`, `packages/web-core`, `apps/warehouse` |
| **Kode ID** | `WEB-FOUNDATION` |
| **Dipakai oleh** | `apps/warehouse` (sistem Yuli), nanti `apps/cafe` (sistem Seduhan Jodi) dan aplikasi web lain |
| **Status** | Draft |
| **Versi** | 0.41 |
| **Pemilik** | Bersama (ADR-0011): dibangun developer sistem warehouse di fase 0, direview developer sistem cafe |
| **Terakhir diperbarui** | 2027-01-02 |
| **Dokumen terkait** | [ADR-0001](./adr/0001-monorepo-pnpm-turborepo.md), [ADR-0006](./adr/0006-backoffice-svelte-spa.md), [ADR-0010](./adr/0010-separate-systems-per-management.md), [ADR-0011](./adr/0011-team-split-and-module-ownership.md), ADR-0015 (DTO tulis tangan dan contract check, issue #80), [kontrak `org`](./modules/org-contract.md) bagian 7 dan 13, [`api-spec/`](../../api-spec/), rule `svelte-*.md`, `design-system.md`, `backoffice-layout.md`, `api-contract.md`, `money-precision.md`, epic #79 |

## Daftar Isi

Dokumen ini panjang. Baca per bagian: `grep -n '^##' <file>` untuk nomor baris, lalu baca rentang baris bagian yang dibutuhkan saja.

- [1. Tujuan Dokumen](#1-tujuan-dokumen)
- [2. Keputusan Ringkas](#2-keputusan-ringkas)
- [3. Struktur Package](#3-struktur-package)
- [4. Toolchain dan Versi Library](#4-toolchain-dan-versi-library)
- [5. Design Token](#5-design-token): 5.1 Sumber dan hasil; 5.2 Primitive; 5.3 Role warna; 5.4 Token non-warna; 5.5 Tema di runtime; 5.6 Seed brand dan ramp; 5.7 Pemeriksaan saat build; 5.8 ThemeProvider runtime
- [6. `@seduhan/ui`](#6-seduhanui): 6.1 Konvensi; 6.2 Komponen dasar; 6.3 Komponen overlay; 6.4 Tabel; 6.5 Shell; 6.6 Storybook
- [7. `@seduhan/web-core`](#7-seduhanweb-core): 7.1 Result dan error; 7.2 Envelope dan parser; 7.3 createApiClient dan alur refresh; 7.4 Sesi; 7.5 Guard; 7.6 Permission dan navigasi; 7.7 Mock; 7.8 List dan format
- [8. DTO dan Contract Check (#84)](#8-dto-dan-contract-check-84): 8.1 Konvensi DTO; 8.2 API contract; 8.3 Bundle spec; 8.4 Aturan perbandingan; 8.5 Hasil spike
- [9. `apps/warehouse` (#90, #91)](#9-appswarehouse-90-91): 9.1 Struktur; 9.2 Navigasi fase 0; 9.3 Login sementara; 9.4 Fitur contoh daftar user; 9.5 Halaman error dan akses ditolak
- [10. Test](#10-test)
- [11. CI](#11-ci)
- [12. Pemetaan ke Task](#12-pemetaan-ke-task)
- [13. Pertanyaan Terbuka](#13-pertanyaan-terbuka)

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-28 | Developer warehouse | Draft awal (issue #81): package, versi library, token, API komponen, API `web-core`, alur refresh, DTO dan contract check, hasil spike, `apps/warehouse`, test, CI, pemetaan task #82 sampai #91 |
| 0.2 | 2026-12-28 | Developer warehouse | Perbaikan review PR #92: DTO tanpa transform (tanggal tetap string, diubah di mapper), `safeRedirectTarget` berbasis `URL` dan same-origin, satu jalur refresh (`TokenRefresher`) dengan Web Locks lintas tab, perilaku `init()` saat error, project `contract`, urutan CI dan path filter, input Turborepo `api-spec/**`, `cn` dengan `extendTailwindMerge`, token oklch ter-resolve dan palet bawaan Tailwind dimatikan, syarat cookie dan CORS |
| 0.3 | 2026-12-28 | Developer warehouse | Perbaikan review ulang PR #92: `safeRedirectTarget` juga memeriksa path setelah normalisasi `URL`, `onSessionEnded` hanya dari interceptor dan hanya saat sesi `authenticated`, token `null` gagal tanpa refresh, `init()` menyimpan token dari refresher, `playwright` di root, diagram cabang 409 |
| 0.4 | 2026-12-28 | Developer warehouse | Perbaikan review ketiga PR #92: `setAccessToken` hanya mengganti token (status tidak berubah), test `onSessionEnded` dan token `null` dipindah ke #87, test handler di #90 |
| 0.5 | 2026-12-29 | Developer warehouse | Tema brand dari seed (K3, K4, K12): file seed per brand di `tokens/brands/` diturunkan jadi ramp dan role `brand-*`, `accent-*`, dan neutral; neutral placeholder `neutral` Tailwind menggantikan `zinc`; atribut `data-brand` untuk beberapa brand dalam satu build; pemeriksaan kontras dan hue saat build; `warning-fg` memakai amber.950 supaya status lepas dari brand; `culori` 4.0.2; catatan ThemeProvider runtime di luar fase 0 (bagian 5.6 sampai 5.8) |
| 0.6 | 2026-12-29 | Developer warehouse | Node 22 LTS menggantikan Node 26 (keputusan user: versi yang ada di mesin developer), `engines.node` `>=22.18 <23`, pertanyaan terbuka WF-Q4 untuk upgrade sebelum Node 22 EOL |
| 0.7 | 2026-12-29 | Developer warehouse | Temuan #83: Storybook 11 sudah memuat Svelte CSF di framework (`defineMeta` dari `@storybook/sveltekit`), jadi `@storybook/addon-svelte-csf` dihapus; `@sveltejs/kit` menjadi devDependency `ui` sebagai peer `@storybook/sveltekit`; build script `esbuild` diizinkan lewat `allowBuilds` di `pnpm-workspace.yaml`; blok pertama `theme.generated.css` memakai `@theme static` (review PR #99: `@theme` biasa membuang variabel mode terang yang tidak dipakai utility) |
| 0.8 | 2026-12-29 | Developer warehouse | Web app sistem Seduhan Jodi memakai folder `apps/cafe` (sebelumnya `apps/backoffice`, nama sementara) |
| 0.9 | 2026-12-29 | Developer warehouse | Warna brand `warehouse` dipilih (keputusan user, WF-Q1 bagian warna): primary petrol `#155e75` dengan neutral setara `zinc` (hue 286, chroma 0.016), tanpa accent; seed placeholder netral tetap menjadi fixture test dan titik awal brand baru (K4, bagian 5.3, 5.6, 13) |
| 0.10 | 2026-12-29 | Developer warehouse | Batas aplikasi dan `@seduhan/ui` (keputusan user): aplikasi memakai komponen styled dengan tampilan tetap, `class` hanya untuk layout luar, `bits-ui` dan TanStack Table tidak di-import langsung oleh aplikasi, `@seduhan/ui` me-re-export tipe dan helper TanStack (bagian 3, 6.1, 6.4) |
| 0.11 | 2026-12-29 | Developer warehouse | Seed `warehouse`: `primaryDark` `oklch(70% 0.12 224)` karena primary.400 (chroma 0.066) terlihat pucat di mode gelap, dan accent plum `oklch(50% 0.14 325)` untuk sorotan non-interaktif (keputusan user; K4, bagian 5.6) |
| 0.12 | 2026-12-29 | Developer warehouse | Role `<tone>-text` (danger, success, warning, info) untuk teks berwarna di atas `<tone>-surface`, `surface`, atau `canvas`: `<tone>-solid` di atas `<tone>-surface` tidak mencapai 4.5:1 (temuan test a11y Badge di #85; keputusan user); `<tone>-solid` tidak pernah menjadi warna teks, termasuk error `FormField` (`text-danger-text`) |
| 0.13 | 2026-12-29 | Developer warehouse | Error handling (keputusan user): pemetaan kode dulu lalu status, `UnprocessableError` untuk 422 aturan bisnis, `ServerError` dengan `requestId`, pesan hybrid (backend berbahasa Indonesia, teks lokal hanya jaringan, bentuk respons, 5xx, 429), `isErrorCode` generik, `toFieldErrors` dengan `knownKeys` dan format path (`items.0.unit_price`), kode lokal `CANCELED` dan `UNKNOWN_ERROR`, `applyServerErrors` milik aplikasi (#90), dan tabel siapa yang menampilkan error (bagian 7.1) |
| 0.14 | 2026-12-29 | Developer warehouse | Temuan #85 dan review PR #116: `@source` di `theme.css` juga men-scan `*.ts` (kelas di `*.variants.ts`); `FormField` meneruskan id, `aria-describedby`, `aria-invalid`, dan `aria-required` ke kontrol di dalamnya lewat context; `Checkbox` meneruskan semua prop bits-ui (`aria-label` untuk checkbox tanpa label) dan punya tampilan invalid; `Typography` punya elemen bawaan per variant dan `heading` memakai `tracking-tight`; `@seduhan/ui` mengekspor `FOCUS_RING`, `INSET_FOCUS_RING`, `FIELD_FOCUS_RING`, dan `DISABLED_STATE`; hover hanya saat kontrol aktif (bagian 5.1, 6.1, 6.2) |
| 0.15 | 2026-12-30 | Developer warehouse | Daftar isi di awal dokumen dan petunjuk membaca per bagian (hemat konteks agent); isi kontrak tidak berubah |
| 0.16 | 2026-12-30 | Developer warehouse | Temuan #86: snippet pemicu `DropdownMenu` (`trigger`) dan `Tooltip` (`children`) menerima `{ props }` yang di-spread ke elemen fokus milik pemanggil (biasanya `Button`), supaya tidak ada tombol di dalam tombol; `Combobox` membuka daftar saat ada input (paste, autofill), bukan hanya saat tombol ditekan; `ConfirmDialog` memakai role `dialog` karena dibangun di atas `Dialog`, menahan tombol tutup, Escape, dan klik luar selama `onConfirm` berjalan, dan tetap terbuka bila `onConfirm` ditolak; `Dialog` punya `closeDisabled` dan tidak tertutup oleh klik di toast; teks `Combobox` mengikuti `value` (kembali ke label terpilih saat daftar ditutup, ikut `value` dari luar, `allowDeselect` mati, teks kosong langsung mengosongkan field yang tidak `required`) dan status memuat atau kosong diumumkan lewat live region; toast punya tombol tutup, `toast.dismiss` dan `toast.clear`, region `Notifikasi` yang juga live region, dan berhenti menghitung saat pointer atau fokus ada di toast; `ConfirmDialog`, `DropdownMenu`, dan `Tooltip` meneruskan `class` dan atribut lain ke panelnya; teks bawaan baru lewat `labels` (bagian 6.3) |
| 0.17 | 2026-12-30 | Developer warehouse | Kontras fill status (temuan test a11y #86): `<tone>-fg` putih di atas `<tone>-solid` di bawah 4.5:1 untuk success terang (3.27:1) dan danger, success, info gelap (3.82, 2.25, 3.71). `danger-solid` gelap red.600, `success-solid` green.700 di kedua mode, `info-solid` gelap blue.600; build sekarang memeriksa `<tone>-fg` terhadap `<tone>-solid` (bagian 5.3, 5.7) |
| 0.18 | 2026-12-30 | Developer warehouse | Temuan #89: `createDataTable` menerima `data`, `rowCount`, dan slice `state` sebagai getter beserta updater `on*Change`; clamp halaman dilewati selama tabel manual belum punya `rowCount`; meta kolom `align` dan `numeric` (`DataTableColumnMeta`) dibaca `DataTable` untuk head dan sel; `DataTableColumnHeader` memasang tombol urut dan `aria-sort` dipasang `DataTable` di `<th>`; saat `isFetching` hanya body yang redup (header muted di bawah `opacity-60` gagal kontras); `DataTablePageSize` kembali ke halaman 1 lewat updater pemanggil; tipe `ColumnDef<TData, TValue>` sudah terikat ke feature set; `@tanstack/svelte-store` (state tabel dalam runes) ikut `optimizeDeps.exclude` (bagian 6.4, 9.1) |
| 0.19 | 2026-12-30 | Developer warehouse | Perbaikan review PR #126: tambah `scripts/bundle-spec.mjs` ke path filter CI (bagian 11), dan lengkapi daftar pola tidak didukung di contract check (kunci JSON Schema tidak dikenal, properti `allOf` bentrok, `$ref` rekursif, `type` array, tuple Zod, `nullable` di samping `$ref`, `.default()`/`.prefault()`/`.catch()` di DTO; bagian 8.4) |
| 0.20 | 2027-01-01 | Developer warehouse | Temuan #90: SvelteKit 3.7 menolak `svelte.config.js`, jadi konfigurasi (adapter, `alias`, preprocess) ada di `sveltekit({...})` pada `vite.config.ts`, dan `tsconfig.json` memperluas `$app/tsconfig` (bagian 9.1). `$lib` dihapus dan `alias` deprecated di SvelteKit 3; `$lib` dan `$features` tetap dipakai lewat `alias` sampai ada perubahan terpisah ke subpath imports (`#lib`, `#features`). `DropdownMenu` menerima `header?: Snippet` untuk isi baca-saja di atas item (menu profil, bagian 6.3). Bagian 6.5: `AppShell` membuka sidebar sebagai sheet lewat context yang dibaca `Header`, `Sidebar` memakai item berisi `children` sebagai grup, dan `ThemeToggle` berdiri sendiri di sebelah menu profil |
| 0.21 | 2027-01-01 | Developer warehouse | Menyusulkan perubahan dari perbaikan review PR #149: `Card` punya `interactive` dan `disabled` (bagian 6.2); `labels` `AppShell` punya `sidebarTitle` dan semuanya opsional, dan sheet menutup sendiri saat layar mencapai `lg` (bagian 6.5); tombol "Coba lagi" memakai `retrySession` yang mengarahkan hasil `anonymous` ke `/login` (bagian 7.4, 9.1) |
| 0.22 | 2027-01-01 | Developer warehouse | Fokus field form memakai satu garis border dan glow (`FIELD_FOCUS_RING`, `FIELD_INVALID`, `CONTROL_FIELD_FOCUS_RING`, `CONTROL_FIELD_INVALID`) tanpa offset ring ganda (bagian 6.1) |
| 0.23 | 2027-01-01 | Developer warehouse | `Combobox` mendapat prop `clearable` dan `labels.clear` untuk tombol hapus pilihan (bagian 6.3) |
| 0.24 | 2027-01-01 | Developer warehouse | Nama yang tampil di aplikasi `warehouse` adalah "Warehouse App", bukan nama owner (keputusan user); selama logo dari client belum ada, sidebar dan halaman login memakai kotak berhuruf "W" (WF-Q1, bagian 13) |
| 0.25 | 2027-01-01 | Developer warehouse | Splash screen awal di `app.html` sebelum JS aplikasi siap, logo sementara `static/logo.svg`, dan pembaruan status saat memeriksa sesi (#188) |
| 0.26 | 2027-01-01 | Developer warehouse | `Combobox` mendapat `serverSearch`, `hasMore`, `isLoadingMore`, `onLoadMore`, `errorMessage`, `onRetry`, `onOpenChange`, serta `labels.loadingMore` dan `labels.retry` (bagian 6.3); `apps/warehouse` menambah `createLookup` untuk endpoint `/lookup` berpaginasi |
| 0.27 | 2027-01-01 | Developer warehouse | `DataTableView` di `@seduhan/ui` membungkus empat state daftar (error, loading, empty, table + footer page size & pagination) untuk dipakai halaman daftar seperti `UserListPage` (bagian 6.4, #182) |
| 0.28 | 2027-01-01 | Developer warehouse | `Toast` mendapat `toast.warning`, opsi `description`, `action`, `persistent`, serta prop `position` (default `bottom-right`, `apps/warehouse` memakai `top-center`) dan `max` pada `Toaster` (bagian 6.3) |
| 0.29 | 2027-01-02 | Developer warehouse | `createListState` dan `listViewState` di `@seduhan/web-core` menyimpan search, filter, sort, dan halaman di URL serta `pageSize` di `localStorage` (`seduhan.list.page-size`), dengan adapter SvelteKit di `apps/warehouse` dan `UserListPage` memakainya (bagian 7.8, #183) |
| 0.30 | 2027-01-02 | Developer warehouse | `Dialog` dengan `closeDisabled` juga menahan tombol Escape dan klik di luar panel seperti `Sheet`, sehingga `ConfirmDialog` tidak perlu meneruskan kedua prop perilaku secara terpisah (bagian 6.3, #199) |
| 0.31 | 2027-01-02 | Developer warehouse | `AppShell` memakai frame inset dari `lg` dengan panel berborder dan scroll di dalam panel serta prop `scrollKey` (reset scroll dan memindahkan fokus ke `<main>` setelah mount), warna token `sidebar` terang menjadi `neutral.100`, dan `SidebarLink` memakai `bg-sidebar-active` saat hover serta ikon `text-brand-solid` dan `font-semibold` pada item aktif (bagian 6.5, #194) |
| 0.32 | 2027-01-02 | Developer warehouse | Halaman error rute (`+error.svelte`, `RouteError`) dan state tidak punya akses (`PermissionGate`, `ForbiddenState`, cabang `FORBIDDEN`/`OWNER_ONLY` di `UserListPage`, `canViewPage` di `nav.ts`) (bagian 9.5, #212) |
| 0.33 | 2027-01-02 | Developer warehouse | Mode rail sidebar di `AppShell` (`16rem`/`4rem`, penyimpanan `seduhan.sidebar`, pintasan `[`, sheet selalu lebar), `Sidebar` (`collapsed`, tooltip, pembatas grup), dan `Header` (tombol ciutkan/lebarkan sidebar) (bagian 6.5, #195) |
| 0.34 | 2027-01-02 | Developer warehouse | `Tooltip` menerima prop `disabled` untuk mematikan tooltip tanpa memasang ulang pemicunya, dipakai `SidebarLink` saat sidebar lebar (bagian 6.3, #195) |
| 0.35 | 2027-01-02 | Developer warehouse | CI web dipecah menjadi job `web` dan `ui-test` supaya test browser `@seduhan/ui` tidak berebut CPU dengan task lain; `playwright install-deps` tidak lagi dijalankan saat cache browser kena (bagian 11, #203) |
| 0.36 | 2027-01-02 | Developer warehouse | WF-Q2 ditutup oleh ADR-0016 (issue #134): aplikasi dan API satu origin di VPS, `VITE_API_BASE_URL=/api/v1` di staging dan production, Storybook di Cloudflare Pages |
| 0.37 | 2027-01-02 | Developer warehouse | Package `@seduhan/web-kit` menampung glue bersama antar aplikasi web (`createQueryClient`, `createSessionHandlers`, `createAppSession`, `createListUrl`, `applyServerErrors`, `createLookup`); `ForbiddenState` dan `RouteError` pindah ke `@seduhan/ui` dengan prop `homeHref` (bagian 3, 7.1, 7.4, 9.1, 9.5, 10, #220) |
| 0.38 | 2027-01-02 | Developer warehouse | `Header` mendapat prop opsional `onOpenProfile?: () => void` dengan label bawaan "Akun saya" (bagian 6.5, #171) |
| 0.39 | 2027-01-02 | Developer warehouse | Pembaruan bagian 9.4 dan 7.7 (#172): `UserRepository.create`, lookup role (`MOCK_FLAGS.role`), filter role di `UserListPage`, tombol `"Tambah user"`, dialog form tambah user, dan `TemporaryPasswordDialog` |
| 0.40 | 2027-01-02 | Developer warehouse | Pembaruan bagian 9.2 (#174): kartu hub "Company dan lokasi" aktif dan mengarah ke `/settings/company` |
| 0.41 | 2027-01-02 | Developer warehouse | Contoh `MOCK_FLAGS` di bagian 7.7 disamakan dengan kode (`company`, #174) |

---

## 1. Tujuan Dokumen

Dokumen ini adalah **kontrak teknis** fondasi semua aplikasi web. Task #82 sampai #91 epic WEB-FOUNDATION dibangun dari dokumen ini tanpa keputusan desain baru. Hal yang tidak tercakup ditanyakan ke tech lead, bukan diputuskan saat coding.

Aturan umum (Svelte 5, SPA, layer fitur, token, state) tetap di rule `.agents/rules/svelte-*.md`, `design-system.md`, dan `backoffice-layout.md`. Dokumen ini menetapkan nama, signature, versi, dan file yang konkret.

## 2. Keputusan Ringkas

| # | Keputusan |
|---|---|
| K1 | Tidak ada generator OpenAPI. DTO dan schema Zod response ditulis tangan per fitur, lalu dicek terhadap `api-spec/` di CI (ADR-0015, bagian 8). |
| K2 | Package logika web bersama bernama `@seduhan/web-core` (`packages/web-core`), menggantikan nama `backoffice-core` di ADR-0011. |
| K3 | Token desain bersumber dari `packages/design-tokens`: seed per brand (bagian 5.6) diturunkan jadi ramp dan role, ditambah primitive tetap dan scale dalam format DTCG. Style Dictionary menghasilkan `packages/ui/src/theme.generated.css`, yang di-import `theme.css` tulisan tangan. |
| K4 | Brand `warehouse` memakai petrol `#155e75` (cyan-800) dengan neutral setara `zinc` (hue 286, chroma 0.016), `primaryDark` `oklch(70% 0.12 224)` supaya mode gelap tidak pucat, dan accent plum `oklch(50% 0.14 325)`, dipilih user 2026-12-29 (WF-Q1 bagian warna; logo masih menunggu client, overview Q8, Q19). Seed placeholder netral (primary hitam, neutral abu murni setara palet `neutral` Tailwind) dipakai sebagai fixture test (bagian 5.7) dan sebagai titik awal brand yang identitasnya belum ada. Mengganti brand berarti mengganti file seed, tanpa menyentuh role atau komponen. |
| K5 | Komponen overlay membungkus `bits-ui`; tampilan dan API milik `@seduhan/ui`. |
| K6 | Mode gelap lewat atribut `data-theme` di `<html>`; nilai gelap menimpa variabel CSS role, jadi komponen tidak memakai pasangan `dark:`. |
| K7 | Access token hanya disimpan di memori. Saat aplikasi dibuka, sesi dipulihkan lewat `POST /auth/refresh` (cookie), lalu `GET /auth/me`. |
| K8 | Refresh token single-flight per tab dan serial lintas tab dengan Web Locks API; `REFRESH_SUPERSEDED` diulang sekali; `SESSION_INVALID` atau `REFRESH_SUPERSEDED` kedua mengakhiri sesi (ORG-T-08). |
| K9 | Contract check berjalan sebagai test Vitest di project `contract` (Node, hanya `*.contract.spec.ts`), memakai spec yang sudah di-bundle per file oleh `@redocly/cli`. |
| K10 | TypeScript dikunci di 6.0.3, karena `typescript-eslint` 8.77 belum mendukung TypeScript 7. |
| K11 | Storybook adalah playground komponen `@seduhan/ui`: controls, toggle tema, panel a11y, autodocs, dan `storybook build` di CI. Publish ke URL publik menunggu ADR hosting. |
| K12 | Tema brand dipasang saat build (seed ke role). Satu build bisa memuat beberapa brand lewat atribut `data-brand` di `<html>`, sejajar dengan `data-theme`. ThemeProvider runtime (warna dari API) di luar fase 0 (bagian 5.8). |

## 3. Struktur Package

```
package.json, pnpm-workspace.yaml, turbo.json, .nvmrc, .npmrc     # #82
packages/
  config/          @seduhan/config        tsconfig, ESLint, Prettier            # #82
  design-tokens/   @seduhan/design-tokens  sumber token DTCG + build            # #83
  ui/              @seduhan/ui             komponen tampilan + theme.css       # #83, #85, #86, #89, #90, #220
  web-core/        @seduhan/web-core       HTTP, error, sesi, guard, util      # #84, #87, #88
  web-kit/         @seduhan/web-kit        glue SvelteKit, Query, superforms   # #220
apps/
  warehouse/       @seduhan/warehouse      SvelteKit SPA sistem Yuli          # #90, #91
api-spec/.bundled/                         hasil bundle spec (gitignored)     # #84
```

```mermaid
graph LR
  warehouse["apps/warehouse"] --> ui["@seduhan/ui"]
  warehouse --> core["@seduhan/web-core"]
  warehouse --> kit["@seduhan/web-kit"]
  kit --> core
  kit --> ui
  ui --> tokens["@seduhan/design-tokens"]
  warehouse --> config["@seduhan/config"]
  kit --> config
  ui --> config
  core --> config
  tokens --> config
```

| Package | Boleh import | Tidak boleh import |
|---|---|---|
| `@seduhan/config` | - | package lain |
| `@seduhan/design-tokens` | `@seduhan/config` (dev) | package lain |
| `@seduhan/ui` | `@seduhan/design-tokens` (build), `bits-ui`, `@tanstack/svelte-table` | `@seduhan/web-core`, `@seduhan/web-kit`, aplikasi, API, state aplikasi |
| `@seduhan/web-core` | `axios`, `zod`, `@tanstack/svelte-query` (hanya tipe) | `@seduhan/ui`, `@seduhan/web-kit`, aplikasi, file `.svelte` |
| `@seduhan/web-kit` | `@seduhan/web-core`, `@seduhan/ui`, `@tanstack/svelte-query`, `sveltekit-superforms` | aplikasi, `$app/*` di source |
| `apps/*` | semua package di atas | aplikasi lain, `bits-ui`, `@tanstack/svelte-table`, `@tanstack/table-core` (lewat `@seduhan/ui`) |

Semua package `private: true`, `type: module`, memakai `workspace:*` antar package, dan dikonsumsi sebagai source (export `.ts` dan `.svelte` langsung, tanpa langkah build) kecuali `@seduhan/design-tokens` yang menghasilkan CSS. `@seduhan/ui`, `@seduhan/web-core`, dan `@seduhan/web-kit` didaftarkan di `optimizeDeps.exclude` aplikasi (`svelte-best-practices.md` bagian 7).

Export:

| Package | Export |
|---|---|
| `@seduhan/ui` | `.` (semua komponen dan tipe), `./theme.css`, `./utils` (`cn`) |
| `@seduhan/web-core` | `.` (semua API bagian 7), `./testing` (fake repository dan helper test), `./contract` (pemeriksa contract, bagian 8) |
| `@seduhan/web-kit` | `.` (`createQueryClient`, `shouldRetryQuery`, `createSessionHandlers`, `createAppSession`, `createListUrl`, `applyServerErrors`, `createLookup`) |
| `@seduhan/design-tokens` | `./tokens.json` (hasil gabungan, untuk Dart nanti) |
| `@seduhan/config` | `./tsconfig.base.json`, `./eslint`, `./prettier` |

## 4. Toolchain dan Versi Library

Node 22 LTS (`.nvmrc`: `22`, `engines.node`: `>=22.18 <23`), `packageManager: pnpm@12.16.1`. Node 22 dipakai karena versi itu yang terpasang di mesin developer (v22.22.2); 22.18 adalah 22.x pertama dengan type stripping TypeScript aktif bawaan, yang dibutuhkan `node build.ts` (bagian 5.1). Node 22 EOL 2027-04-30 (WF-Q4). Versi dikunci persis (`.npmrc` `save-exact=true`); naik versi lewat PR sendiri. pnpm 12 hanya menjalankan build script dependency yang diizinkan di `allowBuilds` (`pnpm-workspace.yaml`); saat ini hanya `esbuild` (dipakai Storybook), dan dependency baru dengan build script ditambahkan lewat PR yang memerlukannya.

| Library | Versi | Dipakai di |
|---|---|---|
| `typescript` | 6.0.3 | semua (K10) |
| `svelte` | 5.63.0 | ui, warehouse |
| `@sveltejs/kit` | 3.7.0 | warehouse; ui (devDependency, peer `@storybook/sveltekit`) |
| `@sveltejs/adapter-static` | 4.0.2 | warehouse |
| `@sveltejs/vite-plugin-svelte` | 7.4.0 | ui, warehouse |
| `@sveltejs/package` | 4.0.1 | ui (`svelte-package` untuk cek export) |
| `vite` | 8.4.6 | ui, warehouse |
| `svelte-check` | 4.8.2 | ui, warehouse |
| `tailwindcss`, `@tailwindcss/vite` | 4.3.5 | ui, warehouse |
| `bits-ui` | 2.24.4 | ui |
| `@internationalized/date` | 3.12.4 | ui (peer `bits-ui`) |
| `class-variance-authority` | 0.7.1 | ui |
| `tailwind-merge` | 3.7.3 | ui |
| `clsx` | 2.1.1 | ui |
| `unplugin-icons`, `@iconify-json/lucide` | 24.0.1, 1.2.170 | ui, warehouse (koleksi ikon: Lucide) |
| `@fontsource-variable/inter` | 6.0.1 | ui |
| `@tanstack/svelte-table` | 9.3.8 | ui |
| `@tanstack/svelte-query` | 6.4.15 | warehouse |
| `sveltekit-superforms` | 3.1.0 | warehouse |
| `zod` | 4.6.7 | web-core, warehouse |
| `axios` | 1.23.0 | web-core |
| `style-dictionary` | 5.8.1 | design-tokens |
| `culori` | 4.0.2 | design-tokens (ramp, gamut, kontras) |
| `@redocly/cli` | 2.99.0 | root (bundle spec) |
| `storybook`, `@storybook/sveltekit`, `@storybook/addon-themes`, `@storybook/addon-a11y`, `@storybook/addon-docs`, `@storybook/addon-vitest` | 11.1.1 | ui |
| `vitest`, `@vitest/browser`, `@vitest/browser-playwright` | 5.1.2 | semua package |
| `playwright` | 1.66.1 | root devDependency (CLI `playwright install` di CI) dan ui, warehouse (browser untuk project `client` dan `storybook`) |
| `vitest-browser-svelte` | 3.1.0 | ui, warehouse |
| `@playwright/test` | 1.66.1 | warehouse (e2e) |
| `turbo` | 2.11.17 | root |
| `eslint`, `typescript-eslint`, `eslint-plugin-svelte` | 10.17.0, 8.77.0, 3.24.1 | config |
| `prettier`, `prettier-plugin-svelte`, `prettier-plugin-tailwindcss` | 3.10.3, 4.2.0, 0.8.1 | config |

Task Turborepo (#82): `build`, `check` (svelte-check atau `tsc --noEmit`), `lint`, `test` (Vitest semua project kecuali `contract`), `contract` (bagian 8), `storybook:build`, `e2e` (Playwright), `dev`. Root task `//#spec:bundle` menjalankan bundle spec (bagian 8.3), dengan `inputs` `api-spec/**` dan `!api-spec/.bundled/**`, `outputs` `api-spec/.bundled/**`. Task `contract` memakai `dependsOn: ['//#spec:bundle']` dan `inputs` `$TURBO_DEFAULT$`, `$TURBO_ROOT$/api-spec/**`, `!$TURBO_ROOT$/api-spec/.bundled/**`, sehingga perubahan spec saja membatalkan cache.

## 5. Design Token

### 5.1 Sumber dan hasil

```
packages/design-tokens/
  tokens/brands/warehouse.json    # seed brand sistem Yuli (bagian 5.6), bukan format DTCG
  tokens/primitive/color.json     # hue tetap (oklch): status, focus, chart; white, black
  tokens/semantic/light.json      # role -> primitive tetap atau ramp brand
  tokens/semantic/dark.json       # role -> primitive tetap atau ramp brand (mode gelap)
  tokens/scale.json               # spacing density, radius, shadow, motion, font
  src/derive.ts                   # seed -> ramp dan role brand, pemeriksaan bagian 5.7
  src/derive.spec.ts
  build.ts                        # derive per brand, lalu Style Dictionary (`node build.ts`)
```

- Build (`pnpm --filter @seduhan/design-tokens build`) menjalankan `derive.ts` untuk setiap file di `tokens/brands/`, menyerahkan ramp hasilnya sebagai token DTCG ke Style Dictionary, lalu menulis `packages/ui/src/theme.generated.css` dan `dist/tokens.json`. File hasil diawali komentar `/* Generated by @seduhan/design-tokens. Do not edit. */` dan **di-commit** (supaya `@seduhan/ui` bisa dipakai tanpa build), lalu CI mengecek file itu sama dengan hasil build ulang (`git diff --exit-code`).
- `theme.generated.css` berisi blok dengan urutan wajib berikut:
  1. `@theme static { ... }` (bukan `@theme inline`, supaya utility membaca variabel dan bisa ditimpa; `static` supaya Tailwind menulis semua variabel ke `:root`, bukan hanya yang dipakai utility, karena chart, inline style, dan story token membaca `var(--color-*)` langsung): semua token non-warna dan semua role warna terang brand default.
  2. `[data-theme='dark'] { ... }`: semua role warna gelap brand default.
  3. Untuk setiap brand lain: `[data-brand='<nama>'] { ... }` (nilai terang), lalu `[data-brand='<nama>'][data-theme='dark'] { ... }` (nilai gelap).

  **Role brand** adalah setiap role yang nilai terang atau gelapnya di tabel bagian 5.3 merujuk `neutral.*`, `primary.*`, ramp accent, atau field seed: `canvas`, semua `surface*`, semua `ink*`, semua `line*`, `brand-*`, `accent-*`, `sidebar`, dan `sidebar-active`. Role lain (status, `overlay`, `focus-ring`, `chart-*`) hanya merujuk primitive tetap. Blok nomor 3 berisi tepat semua role brand, dengan kumpulan yang sama di blok terang dan gelapnya; role lain hanya ada di blok 1 dan 2. Role baru yang merujuk ramp brand otomatis menjadi role brand.

  Urutan ini benar untuk setiap kombinasi brand dan mode. Tailwind menaruh variabel `@theme` di `@layer theme`, sedangkan blok 2 dan 3 ditulis tanpa layer, jadi keduanya selalu menang atas blok 1. Di antara blok tanpa layer, blok terang brand lain (spesifisitas 0,1,0) datang setelah blok 2, dan blok gelapnya (0,2,0) menang atas keduanya. Blok 2 dan 3 tidak boleh dipindah ke dalam `@layer`.
- Nilai warna ditulis sebagai oklch yang sudah di-resolve (`outputReferences: false`), jadi primitive dan ramp tidak ikut menjadi variabel.
- Blok `@theme` diawali `--color-*: initial;`, sehingga palet bawaan Tailwind (`bg-white`, `text-slate-900`, dan sejenisnya) tidak menghasilkan utility. Kelas warna mentah gagal di build, bukan hanya dilarang di review (`svelte-tailwind.md` bagian 2).
- `dist/tokens.json` berisi role ter-resolve per brand dan mode (`{ brands: { warehouse: { light, dark } }, scale }`), untuk Dart nanti.
- Brand default ditetapkan di `build.ts` (`DEFAULT_BRAND = 'warehouse'`). Fase 0 hanya punya brand `warehouse`; `apps/cafe` nanti menambah `tokens/brands/cafe.json` dan memasang `data-brand="cafe"`.
- `packages/ui/src/theme.css` (tulisan tangan): `@import 'tailwindcss';`, `@import './theme.generated.css';`, `@custom-variant dark (&:where([data-theme='dark'], [data-theme='dark'] *));` (hanya untuk kasus pihak ketiga), `@source` ke `src/**/*.{svelte,ts}` (kelas di `*.variants.ts` juga harus di-generate), font Inter, dan gaya dasar (`body` memakai `bg-canvas text-ink`, `color-scheme` per tema).

### 5.2 Primitive

Primitive tetap (sama untuk semua brand) mengambil nilai oklch dari palet bawaan Tailwind v4 dengan nama yang sama: `blue`, `green`, `amber`, `red`, dan untuk grafik `sky`, `violet`, `teal`, `orange`, `pink`, `lime` (masing-masing 50 sampai 950). `white` dan `black` ditambahkan.

Neutral **bukan** primitive tetap: `neutral.*` di tabel bagian 5.3 adalah ramp neutral milik brand, dan `primary.*` adalah ramp primary milik brand, keduanya dari seed (bagian 5.6).

### 5.3 Role warna

Semua role dari `svelte-tailwind.md` bagian 2. Nama variabel `--color-<role>`, sehingga utility-nya `bg-<role>`, `text-<role>`, `border-<role>`. `neutral.*` dan `primary.*` merujuk ramp brand (bagian 5.6); `primary`, `primaryDark`, `accent`, dan `accentDark` merujuk field seed.

| Role | Terang | Gelap |
|---|---|---|
| `canvas` | neutral.50 | neutral.950 |
| `surface` | white | neutral.900 |
| `surface-subtle` | neutral.50 | neutral.900 |
| `surface-muted` | neutral.100 | neutral.800 |
| `surface-raised` | white | neutral.800 |
| `surface-overlay` | white | neutral.800 |
| `ink` | neutral.900 | neutral.50 |
| `ink-muted` | neutral.600 | neutral.400 |
| `ink-subtle` | neutral.500 | neutral.500 |
| `ink-disabled` | neutral.400 | neutral.600 |
| `ink-inverse` | white | neutral.900 |
| `line` | neutral.200 | neutral.800 |
| `line-subtle` | neutral.100 | neutral.900 |
| `line-strong` | neutral.300 | neutral.700 |
| `brand-solid` | `primary` apa adanya | `primaryDark` apa adanya, atau primary.400 bila kosong |
| `brand-solid-hover` | `brand-solid` dengan aturan hover (bagian 5.6) | sama |
| `brand-fg` | white atau neutral.950, yang kontrasnya lebih tinggi terhadap `brand-solid` | sama |
| `brand-surface` | primary.100 | primary.800 |
| `brand-line` | primary.300 | primary.600 |
| `accent-solid`, `accent-fg`, `accent-surface`, `accent-line` | aturan yang sama dengan pasangan `brand-*`, dari `accent` dan ramp accent | aturan yang sama, dari `accentDark` |
| `danger-solid`, `danger-fg`, `danger-surface`, `danger-line` | red.600, white, red.50, red.200 | red.600, white, red.950, red.900 |
| `success-*` (urutan sama) | green.700, white, green.50, green.200 | green.700, white, green.950, green.900 |
| `warning-*` | amber.500, amber.950, amber.50, amber.200 | amber.400, amber.950, amber.950, amber.900 |
| `info-*` | blue.600, white, blue.50, blue.200 | blue.600, white, blue.950, blue.900 |
| `danger-text`, `success-text`, `warning-text`, `info-text` | red.700, green.700, amber.700, blue.700 | red.300, green.300, amber.300, blue.300 |
| `sidebar` | neutral.50 | neutral.950 |
| `sidebar-active` | neutral.200 | neutral.800 |
| `overlay` | black, alpha 0.4 | black, alpha 0.6 |
| `focus-ring` | blue.500 | blue.400 |
| `chart-1` sampai `chart-6` | blue.600, teal.600, amber.500, violet.600, pink.600, lime.600 | blue.400, teal.400, amber.400, violet.400, pink.400, lime.400 |

Tabel ini memakai nama step, jadi berlaku untuk seed apa pun; dengan seed placeholder netral (K4) role `brand-*` sama dengan neutral. Warna status tidak bergantung pada brand (`warning-fg` memakai amber.950, bukan neutral). `<tone>-solid` adalah isi (tombol, titik, ikon besar) dan tidak pernah dipakai sebagai warna teks; semua teks berwarna memakai `<tone>-text`, yang dijaga test minimal 4.5:1 di atas `<tone>-surface`, `surface`, dan `canvas` untuk setiap brand dan mode. Bila seed tidak punya `accent`, semua role `accent-*` bernilai sama dengan pasangan `brand-*`-nya. `accent-*` tidak punya varian hover karena tidak dipakai untuk elemen interaktif; pemakaiannya dibatasi (`design-system.md` bagian 1). Saat identitas client ada, hanya `tokens/brands/<brand>.json` yang berubah.

### 5.4 Token non-warna

| Variabel | Nilai | Utility |
|---|---|---|
| `--spacing-tight` | 6px | `gap-tight` |
| `--spacing-cozy` | 8px | `gap-cozy` |
| `--spacing-loose` | 12px | `gap-loose` |
| `--spacing-control-x` | 16px | `px-control-x` |
| `--spacing-control-y` | 8px | `py-control-y` |
| `--spacing-compact` | 12px | `p-compact` |
| `--spacing-surface` | 24px | `p-surface` |
| `--font-sans` | `'Inter Variable', ui-sans-serif, system-ui, sans-serif` | `font-sans` |
| `--default-transition-duration` | 150ms | `transition-*` |
| `--default-transition-timing-function` | `cubic-bezier(0, 0, 0.2, 1)` (ease-out) | |

Radius dan shadow memakai skala bawaan Tailwind v4 (`rounded-md` kontrol, `rounded-lg` wadah, `shadow-lg` hanya untuk permukaan mengambang).

### 5.5 Tema di runtime

- `<html data-theme="light|dark">`. Preferensi user (`light`, `dark`, `system`) disimpan di `localStorage` kunci `seduhan.theme`; `system` mengikuti `prefers-color-scheme`.
- `data-brand` bukan preferensi user: setiap aplikasi menulisnya statis di `<html>` pada `app.html` (`apps/warehouse`: `data-brand="warehouse"`, walau sudah brand default).
- Script kecil inline di `app.html` menetapkan atribut `data-theme` sebelum render pertama (tanpa kedip), sekaligus mewarnai splash screen awal `#splash` dengan token canvas terang/gelap sebelum CSS aplikasi termuat. `@seduhan/ui` menyediakan `ThemeToggle` (bagian 6.5) dan `theme.svelte.ts` (`getThemePreference`, `setThemePreference`).

### 5.6 Seed brand dan ramp

Satu file per brand di `tokens/brands/<nama>.json`. Seed `warehouse` (K4):

```json
{
  "$description": "Petrol untuk sistem Yuli (WF-Q1, warna dipilih 2026-12-29; logo masih menunggu client). primaryDark lebih pekat dari primary.400 supaya mode gelap tidak pucat; accent plum untuk sorotan non-interaktif",
  "primary": "#155e75",
  "primaryDark": "oklch(70% 0.12 224)",
  "accent": "oklch(50% 0.14 325)",
  "neutral": { "hue": 286, "chroma": 0.016 }
}
```

Hasilnya: `brand-solid` terang `oklch(45.003% 0.0771 224.283)` dengan `brand-fg` putih (7.27:1) dan hover lebih terang `oklch(53.003% 0.0771 224.283)` (5.16:1); `brand-solid` gelap `primaryDark` `oklch(70% 0.12 224)` dengan `brand-fg` neutral.950 (7.65:1) dan hover `oklch(62% 0.1164 224)` (5.62:1; chroma di-clamp ke gamut). Primary.400 (`oklch(70.8% 0.0655 224.283)`) tidak dipakai karena chroma-nya terlalu rendah untuk warna seterang itu dan terlihat pucat. `accent-solid` terang plum `oklch(50% 0.14 325)` dengan `accent-fg` putih (6.47:1); gelap accent.400 `oklch(70.8% 0.119 325)` dengan `accent-fg` neutral.950 (7.24:1). Tidak ada error atau peringatan hue (primary: 39° dari info, 40° dari chart-2 teal; accent: 32° dari chart-4 violet, 36° dari chart-5 pink, 62° dari danger dan info).

Seed placeholder netral (fixture test bagian 5.7, dan titik awal brand baru):

```json
{
  "$description": "Placeholder netral sampai identitas client ada",
  "primary": "oklch(20.5% 0 0)",
  "primaryDark": "oklch(98.5% 0 0)",
  "neutral": { "hue": 0, "chroma": 0 }
}
```

| Field | Wajib | Arti |
|---|---|---|
| `primary` | ya | Warna utama brand (warna CSS: oklch atau hex). Dipakai apa adanya sebagai `brand-solid` terang, dan menjadi sumber hue serta chroma ramp primary |
| `primaryDark` | tidak | `brand-solid` gelap apa adanya. Bila kosong: primary.400 |
| `neutral.hue`, `neutral.chroma` | ya | Hue dan chroma puncak ramp neutral. `chroma: 0` berarti abu murni |
| `accent`, `accentDark` | tidak | Warna kedua untuk role `accent-*`, dengan aturan yang sama dengan `primary` dan `primaryDark`. `accentDark` hanya boleh diisi bila `accent` diisi |
| `semanticHueWaiver` | tidak | Alasan tertulis bila hue `primary` atau `accent` sengaja dekat dengan hue status (bagian 5.7) |

**Ramp.** `ramp(hue, chroma)` di `derive.ts` menghasilkan 11 step oklch:

| Step | 50 | 100 | 200 | 300 | 400 | 500 | 600 | 700 | 800 | 900 | 950 |
|---|---|---|---|---|---|---|---|---|---|---|---|
| Lightness | 98.5% | 97% | 92.2% | 87% | 70.8% | 55.6% | 43.9% | 37.1% | 26.9% | 20.5% | 14.5% |
| Faktor chroma | 0.1 | 0.2 | 0.4 | 0.6 | 0.85 | 1 | 1 | 0.95 | 0.85 | 0.7 | 0.5 |

- Lightness disamakan dengan palet `neutral` Tailwind 4.3.5, sehingga seed `chroma: 0` menghasilkan palet itu persis. Saat #83, executor mencocokkan tabel ini dengan `node_modules/tailwindcss/theme.css`; bila berbeda, tabel diperbaiki lewat PR ke dokumen ini.
- Chroma step = chroma seed × faktor, lalu di-clamp ke gamut sRGB dengan `clampChroma(warna, 'oklch')` dari `culori`. Mode `'oklch'` wajib ditulis, karena default-nya `'lch'` menggeser hue oklch. Hue tetap.
- Ramp neutral memakai `neutral.hue` dan `neutral.chroma`. Ramp primary memakai hue dan chroma dari `primary` (dikonversi ke oklch), ramp accent dari `accent`.

**Aturan hover.** `brand-solid-hover` = `brand-solid` dengan lightness digeser 0.08 ke arah lightness `brand-fg`. Bila kontras `brand-fg` terhadap hasilnya di bawah 4.5:1, geser 0.08 menjauhi `brand-fg`. Lightness hasil di-clamp ke rentang 0 sampai 1, lalu warnanya di-clamp ke gamut dengan `clampChroma(warna, 'oklch')`; hal yang sama berlaku untuk fallback primary.400. Bila kedua arah tetap di bawah 4.5:1, build gagal lewat pemeriksaan nomor 1 bagian 5.7. Seed placeholder menghasilkan hover terang `oklch(28.5% 0 0)` dan gelap `oklch(90.5% 0 0)`.

### 5.7 Pemeriksaan saat build

Build gagal dengan pesan yang menyebut brand, mode, dan role bila:

1. Kontras WCAG 2 (`wcagContrast` dari `culori`) di bawah 4.5:1 untuk `brand-fg` terhadap `brand-solid` atau `brand-solid-hover`, atau untuk `accent-fg` terhadap `accent-solid`, terang dan gelap.
2. Chroma `primary` atau `accent` minimal 0.03 dan selisih hue-nya kurang dari 20° terhadap hue status (nilai terang `danger-solid`, `warning-solid`, `success-solid`, `info-solid`: red.600, amber.500, green.700, blue.600), kecuali `semanticHueWaiver` diisi. Warna status dipakai untuk status, jadi brand yang mirip status harus disengaja.
3. Kontras `<tone>-fg` terhadap `<tone>-solid` (danger, success, warning, info) di bawah 4.5:1 untuk setiap brand, terang dan gelap (`checkStatusContrast` di `src/tokens.ts`). Label tombol `danger` dan isi lain di atas fill status harus terbaca.
4. Field seed bukan warna CSS yang valid, field wajib tidak ada, atau `accentDark` diisi tanpa `accent`.

Selisih hue dihitung melingkar: `min(|a − b|, 360 − |a − b|)`, dengan hue oklch dalam derajat. Warna dengan chroma di bawah 0.03 (termasuk abu murni, yang hue-nya tidak terdefinisi di `culori`) tidak dibandingkan sama sekali.

Chroma `primary` atau `accent` minimal 0.03 dan selisih hue kurang dari 20° terhadap nilai terang salah satu `chart-*` hanya menghasilkan peringatan di output build, karena ramp chart boleh disesuaikan nanti.

Test `src/derive.spec.ts` (project `server`) wajib:
- seed placeholder menghasilkan role persis seperti tabel bagian 5.3 dan hover pada aturan hover;
- seed tanpa `primaryDark` memakai primary.400 untuk `brand-solid` gelap;
- seed tanpa `accent` menghasilkan `accent-*` sama dengan `brand-*`;
- fungsi pemeriksa kontras gagal untuk pasangan warna di bawah 4.5:1;
- seed dengan hue dekat danger gagal tanpa `semanticHueWaiver` dan lolos dengannya;
- selisih hue melingkar: hue 359 dianggap dekat dengan hue sekitar 1 (pink.600), dan seed placeholder tidak menghasilkan peringatan apa pun;
- `accentDark` tanpa `accent` gagal;
- fixture dua brand menghasilkan urutan blok dan kumpulan role per blok sesuai bagian 5.1 (snapshot).

### 5.8 ThemeProvider runtime (di luar fase 0)

Fase 0 hanya memasang tema saat build (K12). Bila nanti warna brand diatur dari aplikasi (misalnya halaman pengaturan company), ThemeProvider di `@seduhan/ui` **tidak boleh** memasang role lewat inline style `<html>` (`style.setProperty`), karena inline style mengalahkan `[data-theme='dark']` dan mode gelap rusak. Pilihan yang benar: menyisipkan elemen `<style>` berisi blok terang dan gelap hasil `derive.ts`, atau hanya memasang variabel seed dan membiarkan CSS menurunkan role per mode. Fitur itu butuh ADR, endpoint di `api-spec/`, validasi kontras di server, dan cache untuk Flutter offline.

## 6. `@seduhan/ui`

### 6.1 Konvensi

- Satu folder per komponen: `src/components/<name>/` berisi `PascalCase.svelte`, `<name>.variants.ts` (cva), `<name>.types.ts` bila perlu, `index.ts`, `<Name>.stories.svelte`, dan test (`*.svelte.spec.ts` atau `*.spec.ts`). Logika murni di file `.ts` biasa (`svelte-testing.md` bagian 2).
- `cn` (`src/utils/cn.ts`) = `clsx` + `extendTailwindMerge({ extend: { theme: { spacing: ['tight', 'cozy', 'loose', 'control-x', 'control-y', 'compact', 'surface'] } } })`. Tanpa ini `cn('p-surface', 'p-4')` mempertahankan keduanya dan override dari pemanggil kalah. Test `cn.spec.ts` wajib: `p-surface` + `p-4` = `p-4`, `px-control-x` + `px-2` = `px-2`, `gap-tight` + `gap-2` = `gap-2`, `text-sm` + `text-ink` tetap keduanya, `bg-canvas` + `bg-surface` = `bg-surface` (diverifikasi dengan tailwind-merge 3.7.3). Token spacing baru wajib ditambahkan ke daftar ini.
- Komponen punya tampilan tetap; aplikasi hanya memilih lewat prop dan variant cva, mengisi konten lewat snippet, dan memakai `class` untuk layout luar (lebar, margin, posisi di grid atau flex). `class` dari aplikasi tidak mengubah warna, padding dalam, border, radius, atau tipografi komponen. Tampilan yang belum ada ditambahkan sebagai variant atau komponen di `@seduhan/ui`, bukan ditimpa di aplikasi (`svelte-architecture.md` bagian 6).
- Semua komponen menerima `class` (digabung lewat `cn`) dan meneruskan atribut HTML lain (`...rest`). Event berupa prop (`onclick`), konten berupa snippet (`children`), sesuai `svelte-best-practices.md`.
- Kelas hanya dari token (bagian 5). Kelas focus ring dan disabled diambil dari konstanta `FOCUS_RING`, `INSET_FOCUS_RING` (kontrol kecil di dalam field, tanpa offset), `FIELD_FOCUS_RING` / `FIELD_INVALID` (wrapper field saat `<input>` fokus dan saat invalid: border berubah warna dengan glow 3px tanpa offset, sehingga tombol di dalam field tidak menghasilkan ring kedua), `CONTROL_FIELD_FOCUS_RING` / `CONTROL_FIELD_INVALID` (kontrol field tunggal seperti `Textarea` dan `Select`: border dan glow 3px tanpa offset pada `focus-visible`), dan `DISABLED_STATE` (`src/utils/interactive.ts`), supaya tidak bergeser antar komponen. Hover dan active hanya berlaku saat kontrol aktif (`not-disabled:hover:`). Setiap elemen interaktif: hover, active, `disabled:opacity-50 disabled:cursor-not-allowed`, dan indikator fokus yang terlihat (`FOCUS_RING` untuk tombol/link/kontrol non-field, atau border + glow untuk field form).
- Teks bawaan komponen (label tombol tutup, "Tidak ada data", dan sejenisnya) dalam bahasa Indonesia dan bisa ditimpa lewat prop `labels`.

### 6.2 Komponen dasar (#85)

| Komponen | Props utama | Catatan |
|---|---|---|
| `Button` | `variant: 'primary' \| 'secondary' \| 'ghost' \| 'danger'` (default `secondary`), `size: 'sm' \| 'md' \| 'icon'` (default `md`), `isLoading?: boolean`, `type` (default `button`), `href?` (render `<a>`), `children`, `loading?: Snippet` | `isLoading` memasang `disabled` dan `aria-busy="true"` dan menampilkan `Spinner` di kiri label. `primary` = `bg-brand-solid text-brand-fg`; `secondary` = border `line` tanpa isi; `ghost` tanpa border; `danger` = `bg-danger-solid`. Tinggi `md` 36px, `sm` 32px |
| `TextField` | `value` (bindable), `type`, `id`, `name`, `placeholder`, `invalid?: boolean`, `prefix?: Snippet`, `suffix?: Snippet`, `disabled`, `readonly` | `invalid` memasang `aria-invalid` dan border `danger-line` |
| `PasswordField` | props `TextField` kecuali `type`, `labels?: { show, hide }` | Tombol tampil/sembunyi dengan `aria-label` "Tampilkan password"/"Sembunyikan password" dan `aria-pressed` |
| `Checkbox` | `checked` (bindable), `indeterminate?`, `id`, `name`, `disabled`, `children` (label) | Dibangun di atas `bits-ui` Checkbox; prop lain `Checkbox.Root` diteruskan (checkbox tanpa label wajib `aria-label`); border `danger-line` saat `aria-invalid` atau error `FormField` |
| `FormField` | `label: string`, `for: string`, `required?`, `hint?: string`, `error?: string \| string[]`, `children` | Lewat context (`getFormFieldContext`), kontrol di dalamnya (`TextField`, `PasswordField`, `Checkbox`) memakai `for` sebagai id dan mendapat `aria-describedby` ke hint dan error, `aria-invalid` saat ada error, dan `aria-required`; error dirender `role="alert"` dengan `text-danger-text` |
| `Badge` | `tone: 'neutral' \| 'success' \| 'warning' \| 'danger' \| 'info'` (default `neutral`), `children` | `bg-<tone>-surface text-<tone>-text border-<tone>-line` (`neutral`: `bg-surface-muted text-ink border-line`), tanpa `font-mono` |
| `Card` | `children`, `header?: Snippet`, `footer?: Snippet`, `padding?: 'surface' \| 'compact' \| 'none'`, `interactive?: boolean`, `disabled?: boolean` (keduanya default `false`) | `bg-surface border border-line rounded-lg`, tanpa shadow. `interactive` hanya memberi efek hover, untuk kartu di dalam tautan: elemen `<a>` dan ring fokusnya milik pemanggil. `disabled` meredupkan kartu dan memasang `aria-disabled`. Aplikasi memakai prop ini, bukan `class` warna atau opacity |
| `Typography` | `as?: 'h1' \| 'h2' \| 'h3' \| 'p' \| 'span'`, `variant: 'title' \| 'heading' \| 'subheading' \| 'body' \| 'muted' \| 'label'`, `children` | `title` text-2xl semibold tracking-tight, `heading` text-xl semibold tracking-tight, `subheading` text-lg medium, `body` text-sm, `muted` text-sm `ink-muted`, `label` text-sm medium. Tidak ada ukuran di bawah `text-sm`. Tanpa `as`: `title` h1, `heading` h2, `subheading` h3, `body` dan `muted` p, `label` span |
| `Spinner` | `size?: 'sm' \| 'md'`, `label?: string` (default "Memuat") | `role="status"` dengan teks tersembunyi |
| `Skeleton` | `class` (ukuran dari pemanggil) | `animate-pulse bg-surface-muted rounded-md`, `aria-hidden="true"` |
| `EmptyState` | `title?: string`, `description?: Snippet`, `icon?: Snippet`, `action?: Snippet` | Untuk state kosong dan error; border solid `line`, tanpa garis putus-putus |

### 6.3 Komponen overlay (#86)

Semua membungkus komponen `bits-ui` dengan nama yang sama dan meneruskan prop aksesibilitasnya. Permukaan mengambang memakai `bg-surface-overlay border border-line shadow-lg rounded-lg`.

| Komponen | Props utama | Catatan |
|---|---|---|
| `Dialog` | `open` (bindable), `title: string`, `description?: string`, `size?: 'sm' \| 'md' \| 'lg'`, `children`, `footer?: Snippet`, `onOpenChange?`, `closeDisabled?`, `labels?: { close }` | Fokus terkunci, Escape menutup, fokus kembali ke pemicu; latar `bg-overlay`. Saat `closeDisabled` aktif, tombol tutup, Escape, dan klik di luar panel ditahan. Klik di region toast tidak dihitung sebagai klik di luar dialog, supaya menutup toast error tidak menutup dialognya |
| `ConfirmDialog` | `open` (bindable), `title`, `consequence: string`, `confirmLabel: string`, `tone?: 'default' \| 'danger'`, `isLoading?`, `onConfirm: () => void \| Promise<void>`, `labels?: { cancel, close }` | `consequence` wajib (`design-system.md` bagian 5) dan menjadi deskripsi dialog. Tombol konfirmasi memakai `Button isLoading`, juga selama `onConfirm` async berjalan (Batal, tombol tutup, Escape, dan klik luar ditahan). `class` dan atribut lain diteruskan ke panel dialog. Dialog tertutup setelah `onConfirm` selesai; bila ditolak, dialog tetap terbuka dan pemanggil yang menampilkan error |
| `Toast` | `Toaster` dipasang sekali di layout (`position?`, `max?`, `labels?: { region, close }`); API `toast.success(message, options?)`, `toast.error(message, options?)`, `toast.info(message, options?)`, `toast.warning(message, options?)`, `toast.dismiss(id)`, `toast.clear()` dari `toast.svelte.ts` (`ToastOptions`: `description?`, `action?`, `persistent?`) | Maksimal `max` toast bertimer tampil (default 3; toast baru menggeser yang terlama, persistent tidak ikut terhitung dan tidak tergeser), hilang setelah 5 detik (8 detik untuk `error`, `warning`, atau yang punya `action`; persistent tanpa timer), berhenti menghitung selama pointer atau fokus ada di toast, `role="status"` atau `role="alert"` untuk `error` dan `warning`, tombol tutup "Tutup", region `<section aria-label="Notifikasi" aria-live="polite">` dengan tinggi maksimal viewport dan scroll; posisi `top-*` memakai `flex-col-reverse` agar toast terbaru di atas (`apps/warehouse` memakai `top-center`). Aksi di toast tidak boleh menjadi satu-satunya cara melakukan sesuatu. Aturan antrean di `toast.queue.ts` |
| `Select` | `value` (bindable), `items: { value: string; label: string; disabled?: boolean }[]`, `placeholder?` (default "Pilih"), `invalid?`, `disabled?`, `required?`, `id`, `name`, `onValueChange?` | Untuk pilihan statis yang pendek. Seperti `TextField`, mengambil id, `aria-describedby`, `aria-invalid`, dan `aria-required` dari `FormField`; `name` mengisi input tersembunyi |
| `Combobox` | `value` (bindable), `items`, `inputValue` (bindable, untuk pencarian ke server), `isLoading?`, `serverSearch?: boolean` (default `false`), `hasMore?`, `isLoadingMore?`, `onLoadMore?`, `errorMessage?`, `onRetry?`, `onOpenChange?`, `placeholder?`, `clearable?: boolean` (default `false`), `labels?: { empty, loading, loadingMore, retry, toggle, clear }`, `invalid?`, `disabled?`, `id`, `name` | Untuk endpoint `/lookup`; pemanggil yang men-debounce `inputValue` (`createLookup` di `apps/warehouse`). Tanpa `serverSearch`, filter lokal `filterComboboxItems` (substring label, tanpa beda huruf besar kecil); dengan `serverSearch`, seluruh `items` dari pemanggil ditampilkan apa adanya. Daftar terbuka saat ada input; `inputValue` dikosongkan setelah memilih dan saat daftar ditutup. Saat daftar tertutup, input selalu menampilkan label `value` (juga setelah Escape tanpa memilih, dan saat `value` diubah dari luar); label pilihan terakhir disimpan untuk pencarian server yang mengganti `items`. Memilih item yang sama tidak mengosongkan `value`; mengosongkan teks langsung mengosongkan `value` bila field tidak `required` (memilih item yang sama sesudahnya menjadi pilihan baru). Di form edit dengan pencarian server, pemanggil memasukkan item terpilih (dari DTO detail) ke `items` saat form dibuka, supaya labelnya tampil. Memuat halaman berikutnya memakai `IntersectionObserver` pada sentinel di akhir daftar (mengamati ulang saat `items.length` berubah agar halaman pendek tetap memicu). Bila `errorMessage` terisi: tanpa item menggantikan daftar, bersama item tampil di bawah daftar dengan tombol "Coba lagi"; membuka daftar saat `errorMessage` terisi juga memanggil `onRetry`. "Memuat", "Memuat lagi", `errorMessage`, dan "Tidak ada hasil" diumumkan lewat live region di luar listbox. `clearable` menampilkan tombol "Hapus pilihan" selama ada nilai dan field tidak `disabled` atau `readonly` (juga pada field `required`, validasi form yang menangkap); klik mengosongkan nilai dan teks, menutup daftar, memanggil `onValueChange('')`, dan mengembalikan fokus ke input |
| `DropdownMenu` | `trigger: Snippet<[{ props }]>`, `items: { label: string; onSelect: () => void; tone?: 'default' \| 'danger'; disabled?: boolean; icon?: Snippet }[]`, `header?: Snippet` (isi baca-saja di atas item, bukan item menu), `align?` (default `end`) | `trigger` me-render elemen fokusnya sendiri dan men-spread `props` ke elemen itu (`<Button {...props}>`), sehingga ARIA dan keyboard menu terpasang tanpa tombol pembungkus. Item `danger` memakai `text-danger-text`. `class` dan prop lain diteruskan ke panel menu |
| `Tooltip` | `content: string`, `children: Snippet<[{ props }]>`, `side?: 'top' \| 'right' \| 'bottom' \| 'left'`, `disabled?: boolean` | Delay 300 ms (`TOOLTIP_DELAY_MS`); `children` men-spread `props` ke pemicunya seperti `DropdownMenu`; konten terhubung lewat `aria-describedby`; `disabled` mematikan tooltip tanpa memasang ulang pemicunya; `class` dan prop lain diteruskan ke panel; bukan satu-satunya tempat informasi penting |

### 6.4 Tabel (#89)

Mengikuti skill `tanstack-svelte`: `@tanstack/svelte-table` v9, feature set tetap, `autoResetAll: false`.

| Bagian | API |
|---|---|
| Primitif | `Table`, `TableHeader`, `TableBody`, `TableRow`, `TableHead`, `TableCell` (props `align?: 'left' \| 'right'`, `numeric?: boolean` memasang `text-right tabular-nums`) |
| `data-table.features.svelte.ts` | `dataTableFeatures`: sorting, column filtering, global filtering, pagination, row selection, column visibility |
| `createDataTable` | `createDataTable<TData>(options: { data; columns: ColumnDef<TData>[]; rowCount?; state?: { sorting?, pagination?, rowSelection? }; onSortingChange?, onPaginationChange?, onRowSelectionChange?; manualPagination?: boolean; manualSorting?: boolean; getRowId?: (row, index) => string })`. `data`, `rowCount`, dan setiap slice `state` diberikan sebagai getter (`get data() { return rows; }`), dan setiap slice yang dikendalikan punya updater `on*Change` (skill `tanstack-svelte` bagian 5). `autoResetAll: false` tetap; sebagai gantinya effect memindahkan halaman ke halaman terakhir yang masih ada saat data menyusut, kecuali selama tabel manual belum punya `rowCount` (biarkan `undefined` selama memuat). Hanya dipanggil saat inisialisasi komponen (`effect_orphan`) |
| `createDataTableColumnHelper` | `createDataTableColumnHelper<TData>()`; `meta` bertipe `DataTableColumnMeta`: `align?: 'left' \| 'right'`, `numeric?: boolean`, dibaca `DataTable` untuk `TableHead` dan `TableCell` kolom itu |
| Re-export TanStack | Tipe `ColumnDef`, `SortingState`, `PaginationState`, `RowSelectionState` dan helper `renderComponent`, `renderSnippet` diekspor dari `@seduhan/ui`, supaya aplikasi tidak meng-import `@tanstack/svelte-table` atau `@tanstack/table-core`. `ColumnDef<TData, TValue>` sudah terikat ke feature set aplikasi |
| `DataTable` | `table`, `isFetching?: boolean` (`aria-busy` di `<table>`, body redup `opacity-60`; header tidak ikut redup supaya teks muted tetap 4.5:1), `labels?: { empty }` (default "Tidak ada data", sel selebar semua kolom), `stickyHeader?: boolean` (default `true`, menempel di container scroll tabel; beri tinggi maksimum lewat `class` untuk daftar panjang). `aria-sort` dipasang di `<th>` kolom yang bisa diurutkan |
| `DataTableColumnHeader` | `column`, `title: string`: tombol urut dengan ikon arah; kolom yang tidak bisa diurutkan hanya teks. Urutan pertama mengikuti TanStack (teks naik dulu, angka turun dulu) |
| `DataTablePagination` | `table`, `labels?: { navigation, previous, next, page, status }` (teks Indonesia "Halaman x dari y", "Halaman x" selama total belum diketahui); `<nav>`, tombol halaman dengan `aria-current="page"`; truncation `buildPageRange` di `data-table.pagination.ts` |
| `DataTablePageSize` | `table`, `options?: number[]` (default `[10, 20, 50, 100]`, sesuai batas `per_page` 100 di `common.yaml`), `labels?: { label }` (default "Baris per halaman"); mengganti ukuran dan kembali ke halaman 1 lewat updater pemanggil, tanpa state sendiri |
| `DataTableView` | `table`, `isLoading?`, `isEmpty?`, `isFetching?`, `errorMessage?`, `onRetry?`, `empty: Snippet`, `labels?: { errorTitle, retry, loading }` (default "Gagal memuat data", "Coba lagi", "Memuat data"); merender salah satu dari error, skeleton 6 baris (`aria-busy`), snippet `empty`, atau `DataTable` dengan footer `DataTablePageSize` + `DataTablePagination` |

### 6.5 Shell (#90)

| Komponen | Props utama | Catatan |
|---|---|---|
| `AppShell` | `sidebar: Snippet<[{ collapsed: boolean }]>`, `header: Snippet`, `scrollKey?: string`, `children`, `labels?: { skipToContent?, closeSidebar?, sidebarTitle? }` | `<main>` memegang padding halaman `p-6 lg:p-8`; tautan "Lewati ke konten" mengarah ke `<main>`. Mulai `lg` frame memakai latar `sidebar` dengan panel inset berborder (`rounded-lg`, celah 8px atas, kanan, bawah) yang memegang scroll internal dan reset ke atas saat `scrollKey` berubah, serta memindahkan fokus ke `<main>` (`preventScroll: true`) saat `scrollKey` berubah setelah mount, sementara `Header` tetap menempel di atas panel. Dari `lg`, tombol header dan tombol `[` (diabaikan di field input, dialog, atau dengan Ctrl/Alt/Meta) menciutkan/melebarkan sidebar antara `16rem` dan `4rem`, disimpan di `localStorage` (`seduhan.sidebar`: `'expanded'`/`'collapsed'`, default `'expanded'`). Di bawah `lg` sidebar menjadi sheet (`Dialog` `bits-ui`: fokus terkunci, Escape menutup, klik tautan menutup, selalu `collapsed: false`, dan menutup sendiri saat layar melebar sampai `lg`), dengan nama dialog dari `sidebarTitle` (default "Menu"). `AppShell` menyediakan context (`getAppShellContext`) yang dibaca `Header` untuk tombol "Buka menu", `collapsed`, dan `toggleSidebar()` |
| `Sidebar` | `items: NavItem[]` (dari `web-core`, sudah difilter permission), `currentPath: string`, `brand: Snippet`, `collapsed?: boolean`, `labels?: { navigation }` | `<nav aria-label="Navigasi utama">`; item tanpa `children` tampil rata di atas, item dengan `children` menjadi grup berlabel (label = `label` item, `href`-nya tidak dirender); ikon dan teks per item; `aria-current="page"` pada item yang `href`-nya sama dengan `currentPath` atau induknya (`/` hanya cocok dengan `/`). Pada `collapsed: true` (mode rail), hanya ikon yang tampil dengan `Tooltip` di kanan, label tautan dan grup tetap tersedia untuk screen reader (`sr-only`), dan garis pemisah menggantikan label grup |
| `Header` | `title: string`, `breadcrumbs?: { label: string; href?: string }[]`, `actions?: Snippet`, `user: { name: string; companyName: string }`, `onLogout: () => void`, `onOpenProfile?: () => void`, `onChangePassword?: () => void`, `labels?` | Sticky; `title` adalah satu-satunya `<h1>` halaman (isi halaman mulai dari `<h2>`); breadcrumb di `<nav aria-label="Jejak halaman">`. Dari `lg`, tombol ikon `panel-left` (`aria-expanded`) menciutkan/melebarkan sidebar (`labels.collapseSidebar` / `labels.expandSidebar`). Menu profil (`DropdownMenu` dengan `header`) berisi nama dan company, lalu "Akun saya" (hanya bila `onOpenProfile` diberikan), "Ganti password" (hanya bila `onChangePassword` diberikan), dan "Keluar". Tanpa outlet switcher di warehouse |
| `ThemeToggle` | `labels?` | Menu ikon dengan pilihan Terang, Gelap, Ikuti sistem (bagian 5.5); dipasang `Header` di sebelah menu profil |
| `MockBadge` | `active: boolean` | Badge `warning` "Data mock" di header saat ada `MOCK_FLAGS` yang `true` |

`NavItem` didefinisikan di `@seduhan/ui` (presentasi) dan diisi aplikasi: `{ label: string; href: string; icon?: Component; permission?: string; children?: NavItem[] }`. Filter permission ada di `web-core` (bagian 7.6); `@seduhan/ui` hanya merender. Izin "salah satu dari beberapa kode" (menu Pengaturan, bagian 9.2) tidak bisa ditulis di satu `permission`, jadi aplikasi menyaringnya dengan `canAny` sebelum memanggil `filterNav` (`visibleNavItems` di `nav.ts`).

### 6.6 Storybook (#83 dan setiap task komponen)

- Framework `@storybook/sveltekit`, story `*.stories.svelte` dengan Svelte CSF bawaan framework (`defineMeta` di-import dari `@storybook/sveltekit`, tanpa addon terpisah), addon `addon-themes` (decorator atribut `data-theme`, pilihan Terang dan Gelap), `addon-a11y` (mode `test: 'error'`, jadi pelanggaran a11y menggagalkan test story), `addon-docs` (autodocs), `addon-vitest` (project `storybook`).
- Setiap komponen: story `Playground` dengan controls untuk semua prop dan variant, plus story per state (default, disabled, loading, invalid, kosong). Komponen yang butuh setup (tabel, dialog) memakai harness `*.demo.svelte` yang sama dengan test komponennya.
- Story `Foundations/Tokens` menampilkan semua role warna (termasuk `accent-*`), density, radius, dan tipografi. Toolbar pilihan brand (`data-brand`) ditambahkan saat brand kedua ada.
- `pnpm --filter @seduhan/ui storybook` (port 6006) dan `storybook:build` di CI.

## 7. `@seduhan/web-core`

```
packages/web-core/src/
  result.ts             # Result<T>
  errors/               # AppError + subclass, mapApiError, isErrorCode, toFieldErrors
  api/                  # envelope DTO, parseApiResponse*, safeApiCall, createApiClient, refresh
  session/              # SessionStore, auth repository interface, Me DTO
  guard/                # requireAuth, redirectTo helpers
  permission/           # can, canAny, filterNav
  mock/                 # resolveRepository, mockDelay, hasActiveMock
  list/                 # ListParams, PaginatedResult, toListQuery, mapPaginationMeta
  format/               # formatIdr, formatQuantity, formatDateTime, dateTimeStringSchema, decimalStringSchema
  contract/             # contractRegistry, defineDto, checkContracts (bagian 8)
  testing/              # fake auth repository, fake axios adapter
```

### 7.1 `Result` dan error (#87)

```ts
export type Result<T> = { success: true; data: T } | { success: false; error: AppError };
export const ok: <T>(data: T) => Result<T>;
export const err: (error: AppError) => Result<never>;

export class AppError extends Error {
  readonly code: string;          // error.code dari API, atau kode lokal di bawah
  readonly status: number | null; // status HTTP, null bila tanpa response
  readonly details: unknown;
}
export class ValidationError extends AppError { readonly fieldErrors: Record<string, string[]>; } // kode VALIDATION_ERROR (422)
export class UnprocessableError extends AppError {} // 422 selain VALIDATION_ERROR: aturan bisnis menolak (CURRENT_PASSWORD_WRONG, stok kurang, periode ditutup)
export class UnauthorizedError extends AppError {}  // 401
export class ForbiddenError extends AppError {}     // 403 (termasuk PASSWORD_CHANGE_REQUIRED, ORIGIN_NOT_ALLOWED, OWNER_ONLY)
export class NotFoundError extends AppError {}      // 404
export class ConflictError extends AppError {}      // 409 (CONFLICT_STALE, *_TAKEN, ...)
export class LockedError extends AppError { readonly lockedUntil: Date | null; } // kode ACCOUNT_LOCKED (423)
export class ServerError extends AppError { readonly requestId: string | null; } // 5xx (500, 502, 503 NOT_READY, 504)
export class NetworkError extends AppError {}       // kode NETWORK_ERROR, tanpa response
export class ResponseShapeError extends AppError {} // kode RESPONSE_SHAPE, response tidak cocok dengan DTO

export function mapApiError(error: unknown): AppError;
export function isErrorCode<C extends string>(error: unknown, ...codes: C[]):
  error is AppError & { readonly code: C };
export interface UnmatchedFieldError { key: string; messages: string[] }
export function toFieldErrors(
  fieldErrors: Record<string, string[]>,
  knownKeys: readonly string[],
  keyMap?: Record<string, string>
): { fields: Record<string, string[]>; unmatched: UnmatchedFieldError[] };
```

**Pemetaan** (`mapApiError`, urutan dicek dari atas):

| Kondisi | Class |
|---|---|
| Error sudah `AppError` | dikembalikan apa adanya |
| Request dibatalkan (axios `CanceledError`, `AbortSignal` dari TanStack Query) | `AppError` kode `CANCELED`; tidak pernah ditampilkan |
| Error axios tanpa `response` | `NetworkError` |
| Kode `VALIDATION_ERROR` | `ValidationError` |
| Kode `ACCOUNT_LOCKED` | `LockedError` (`lockedUntil` dari `details.locked_until`) |
| Status 401 / 403 / 404 / 409 | `UnauthorizedError` / `ForbiddenError` / `NotFoundError` / `ConflictError` |
| Status 422 (kode lain) | `UnprocessableError` |
| Status 500 sampai 599 | `ServerError` (`requestId` dari header `x-request-id`; axios menyimpan nama header dalam huruf kecil) |
| Status lain (400 `INVALID_BODY`, 413 `HTTP_413`, 429, ...) | `AppError` dengan kode dari backend |
| Bukan error axios (bug di kode klien) | `AppError` kode `UNKNOWN_ERROR` |

Kode selalu dibawa dari backend, jadi fitur memeriksa kasus khusus dengan `isErrorCode(error, 'EMAIL_TAKEN')`, bukan dengan `instanceof` saja.

**Pesan** (keputusan hybrid, 2026-12-29): `message` berasal dari backend, berbahasa Indonesia, dan bisa langsung dibaca user (aturan backend di `go-error-handling.md`). Teks lokal hanya untuk kasus yang pesan backend-nya tidak ada atau tidak berguna bagi user:

| Kasus | Teks lokal |
|---|---|
| `NETWORK_ERROR` | "Tidak bisa terhubung ke server. Periksa koneksi lalu coba lagi." |
| `RESPONSE_SHAPE` | "Respons server tidak sesuai. Hubungi admin." |
| `ServerError` | "Terjadi kesalahan di server. Coba lagi beberapa saat lagi." |
| Status 429 | "Terlalu banyak permintaan. Coba lagi sebentar lagi." |
| `UNKNOWN_ERROR` | "Terjadi kesalahan yang tidak terduga. Coba lagi." |

`mapApiError` menaruh teks lokal itu di `AppError.message`, jadi pemanggil selalu cukup membaca `error.message`; pesan backend untuk kasus tersebut tidak dipakai.

Kode `HTTP_<status>` dari framework (404 route, 405, 413) memakai pesan backend; `platform/errors.go` menerjemahkannya. Subclass `RateLimitedError` ditambahkan baru setelah ada endpoint yang membatasi laju request.

**Error per field**:
- `ValidationError.fieldErrors`: `details` berupa objek path field ke pesan (string atau array string) dinormalkan ke `Record<string, string[]>`. Pesannya tanpa nama field ("wajib diisi"), karena FE menampilkannya di bawah label.
- **Format path** (sama di backend, `api-spec/common.yaml`, dan `go-error-handling.md`): nama json tiap segmen dipisah titik, indeks array sebagai angka, tanpa nama struct root: `name`, `items.0.unit_price`, `address.city`. Backend membentuknya dari `FieldError.Namespace()` (#115), sehingga error di baris array yang berbeda tidak bertumpuk.
- `toFieldErrors` per segmen path: segmen yang mengandung `_` diubah ke camelCase dengan angka tetap ikut (`address_line_1` ke `addressLine1`), segmen yang sudah camelCase dan indeks array tidak berubah. Urutan per path mentah dari backend: (1) bila path lengkap ada di `keyMap`, nilainya dipakai apa adanya tanpa konversi; (2) bila tidak, setiap segmen dikonversi seperti di atas; (3) hasil langkah 1 atau 2 dicocokkan dengan `knownKeys`: cocok bila path lengkapnya atau segmen pertamanya ada di `knownKeys`. Path yang tidak cocok masuk `unmatched` dengan key hasil langkah 1 atau 2, tidak pernah dibuang.
- `applyServerErrors(form, error, options?: { keyMap?; labels? })` berada di `@seduhan/web-kit` (dibuat di #90, dipindah di #220), karena `web-core` tidak boleh import superforms: mengambil `knownKeys` dari data form, memanggil `toFieldErrors`, memasang `fields` ke `$errors`, dan mengembalikan `unmatched` sebagai teks "Label: pesan" (label dari `labels[key]`, atau key bila tidak ada) untuk digabung ke `message` form dengan pemisah "; " (skill `superforms`).
- Error aturan bisnis yang terkait satu field (`EMAIL_TAKEN`, `CURRENT_PASSWORD_WRONG`) dipasang ke field itu oleh fitur lewat `isErrorCode`.

**Siapa yang menampilkan**:

| Error | Tempat |
|---|---|
| Query gagal (halaman memuat data) | Inline di halaman: cabang `isError` dengan pesan dan tombol "Coba lagi"; tidak ada toast global |
| `ForbiddenError` kode `FORBIDDEN` atau `OWNER_ONLY` saat memuat halaman | `EmptyState` "Kamu tidak punya akses ke halaman ini" |
| `CANCELED` | Tidak ditampilkan |
| Mutasi dari form | `message` form plus error per field (skill `superforms`) |
| Mutasi dari tombol di luar form | `toast.error(error.message)` di `onError` pemanggil (skill `interaction-states`) |
| `ServerError` | Pesan lokal, ditambah "Kode: <requestId>" dengan `text-ink-muted` bila `requestId` ada |
| 401 | `apiClient` (bagian 7.3): sesi berakhir, guard mengarahkan ke `/login` |
| 403 `PASSWORD_CHANGE_REQUIRED` | `onPasswordChangeRequired` (bagian 7.3) |

Backend **wajib** memasukkan `X-Request-ID` ke CORS `ExposeHeaders` (`org-contract.md` bagian 8.1, #115); tanpa itu browser menyembunyikan header tersebut.

### 7.2 Envelope dan parser (#84, #87)

DTO envelope di `api/envelope.dto.ts`, didaftarkan ke contract (bagian 8): `paginationMetaDto` (`common#PaginationMeta`), `metaDto` (`common#Meta`), `errorDto` (`common#Error`), `errorEnvelopeDto` (`common#ErrorEnvelope`), `successEnvelopeDto` (`common#SuccessEnvelope`, dengan `data: z.unknown()`).

```ts
export function parseApiResponse<S extends z.ZodType>(schema: S, raw: unknown): z.output<S>;
export function parseApiResponseWithMeta<S extends z.ZodType>(schema: S, raw: unknown):
  { data: z.output<S>; meta: PaginationMetaDto };   // meta.pagination wajib ada
export function safeApiCall<T>(fn: () => Promise<T>): Promise<Result<T>>;
```

- Dua tahap (`svelte-type-safety.md` bagian 5): envelope dengan `data: z.unknown()`, lalu `schema.safeParse(data)`. Gagal parse melempar `ResponseShapeError` berisi path field yang salah (tidak berisi nilai, supaya data pribadi tidak masuk log).
- `safeApiCall` menangkap semua error dan mengembalikan `err(mapApiError(e))`; tidak pernah melempar.

### 7.3 `createApiClient` dan alur refresh (#87)

```ts
export interface TokenRefresher {            // satu-satunya jalur refresh (dipakai interceptor dan SessionStore.init)
  refresh(): Promise<Result<AccessTokenDto>>;
}
export interface ApiClientOptions {
  baseURL: string;                         // VITE_API_BASE_URL, contoh http://localhost:8080/api/v1
  timeoutMs?: number;                      // default 15000
  getAccessToken: () => string | null;
  setAccessToken: (token: string | null) => void;
  onSessionEnded: (reason: 'session_invalid' | 'refresh_superseded') => void;
  onPasswordChangeRequired?: () => void;   // 403 PASSWORD_CHANGE_REQUIRED
}
export interface ApiClient extends TokenRefresher {
  readonly http: AxiosInstance;            // dipakai repository.impl
}
export function createApiClient(options: ApiClientOptions): ApiClient;
```

- `withCredentials: true` untuk semua request, supaya cookie `refresh_token` (`Path=/api/v1/auth`) terkirim ke refresh dan logout. Header `Authorization: Bearer <token>` dipasang bila ada token.
- Refresh hanya dicoba bila response 401 dengan `error.code === 'UNAUTHENTICATED'` dan path request **bukan** `/auth/login`, `/auth/refresh`, atau `/auth/logout`. Request asli diulang **sekali** (penanda internal `_retried`).
- **Token sudah berganti**: setiap request mencatat token yang dipakainya. Bila request itu dapat 401 tetapi `getAccessToken()` sekarang berisi token lain (refresh lain sudah selesai), request langsung diulang dengan token baru tanpa refresh. Bila `getAccessToken()` sekarang `null` (sesi sudah diakhiri), request langsung gagal dengan `UnauthorizedError` tanpa refresh dan tanpa diulang.
- **Siapa yang memanggil `onSessionEnded`**: hanya interceptor, yaitu refresh yang dipicu 401 pada request biasa (berarti user sempat memegang token). `apiClient.refresh()` yang dipanggil langsung (oleh `SessionStore.init()`) hanya mengembalikan `Result` gagal dan **tidak** memanggil `onSessionEnded`, supaya pengunjung yang belum login tidak dianggap "sesi berakhir".
- **Single-flight dalam tab**: satu `Promise` refresh per instance client; request lain yang dapat 401 selama refresh berjalan menunggu promise yang sama.
- **Serial lintas tab**: isi refresh dijalankan di dalam `navigator.locks.request('seduhan.auth.refresh', ...)` (Web Locks API). Tab lain menunggu sampai refresh tab pertama selesai dan cookie barunya sudah tersimpan, sehingga beberapa tab yang dibuka bersamaan merotasi cookie bergantian dan tidak saling membuat `REFRESH_SUPERSEDED`. Bila `navigator.locks` tidak ada, refresh berjalan tanpa kunci.
- Respons refresh:

| Respons | Tindakan |
|---|---|
| 200 | `setAccessToken(data.access_token)`, ulangi request yang menunggu |
| 409 `REFRESH_SUPERSEDED` (pertama) | Tunggu 250 ms, lalu ulangi `POST /auth/refresh` sekali (masih di dalam kunci) |
| 409 `REFRESH_SUPERSEDED` (kedua) | `setAccessToken(null)`; jalur interceptor juga memanggil `onSessionEnded('refresh_superseded')` |
| 401 `SESSION_INVALID` | `setAccessToken(null)`; jalur interceptor juga memanggil `onSessionEnded('session_invalid')` |
| 403 `ORIGIN_NOT_ALLOWED`, error jaringan, lainnya | Request yang menunggu gagal dengan error itu; sesi tidak diakhiri |

```mermaid
sequenceDiagram
  participant P as Halaman
  participant C as apiClient
  participant L as Web Lock
  participant A as Go API
  P->>C: GET /users
  C->>A: GET /users (Bearer lama)
  A-->>C: 401 UNAUTHENTICATED
  C->>L: minta kunci seduhan.auth.refresh
  L-->>C: kunci didapat
  C->>A: POST /auth/refresh (cookie)
  alt 200
    A-->>C: access_token baru
    C->>L: lepas kunci
    C->>A: GET /users (Bearer baru)
    A-->>C: 200
    C-->>P: data
  else 409 REFRESH_SUPERSEDED
    C->>A: POST /auth/refresh (sekali lagi, setelah 250 ms)
    A-->>C: 200 atau gagal
    C->>L: lepas kunci
    Note over C: 200 lanjut seperti cabang 200, 409 kedua atau 401 seperti cabang SESSION_INVALID
  else 401 SESSION_INVALID
    C->>L: lepas kunci
    C-->>P: UnauthorizedError
    C->>P: onSessionEnded, aplikasi membuka halaman login
  end
```

Persyaratan deployment: cookie refresh `SameSite=Strict`, jadi aplikasi web dan API harus berada di site yang sama (kontrak `org` K12), dan origin aplikasi harus ada di `HTTP_ALLOWED_ORIGINS` API (CORS dengan credentials, cek `Origin` di refresh dan logout). Development: `http://localhost:5173` (dev) dan `http://localhost:4173` (preview dan e2e) ditambahkan ke `HTTP_ALLOWED_ORIGINS` di `.env` API lokal.

Catatan: tiap tab memegang access token sendiri. Logout di satu tab membuat tab lain gagal saat refresh berikutnya (`SESSION_INVALID`) lalu menampilkan login; sinkronisasi logout antar tab (BroadcastChannel) di luar fase ini.

### 7.4 Sesi (#88)

```ts
export type SessionStatus = 'unknown' | 'authenticated' | 'anonymous';
export interface SessionUser { id: string; name: string; username: string; email: string | null; mustChangePassword: boolean; }
export interface SessionProfile { user: SessionUser; company: { id: string; name: string }; isOwner: boolean; permissions: ReadonlySet<string>; }

export interface AuthRepository {               // implementasi real dan mock ada di fitur auth aplikasi
  getMe(): Promise<Result<SessionProfile>>;     // GET /auth/me
  logout(): Promise<Result<void>>;              // POST /auth/logout
}

export class SessionStore {                     // session.store.svelte.ts
  constructor(deps: { refresher: TokenRefresher; repository: AuthRepository });
  readonly status: SessionStatus;               // $state
  readonly profile: SessionProfile | null;      // $state
  readonly bootError: AppError | null;          // $state, error yang membuat init() tidak bisa memutuskan
  readonly accessToken: string | null;          // hanya di memori (K7)
  init(): Promise<SessionStatus>;               // lihat tabel di bawah
  retryInit(): Promise<SessionStatus>;          // kosongkan bootError, jalankan init() lagi
  signIn(accessToken: string): Promise<Result<SessionProfile>>; // dipanggil fitur login setelah POST /auth/login
  signOut(): Promise<void>;                     // logout lalu bersihkan; selalu berakhir anonymous
  end(): void;                                  // dipanggil dari onSessionEnded: token dan profil dihapus, status anonymous
  setAccessToken(token: string | null): void;  // hanya mengganti token, tidak mengubah status atau profile
}
export function createSessionStore(deps: { refresher: TokenRefresher; repository: AuthRepository }): SessionStore;
```

**Siapa yang mengubah apa**: `setAccessToken` hanya mengganti `accessToken`; `status`, `profile`, dan `bootError` tidak berubah. Hanya `init`, `retryInit`, `signIn`, `signOut`, dan `end` yang mengubah `status` dan `profile`. Ini penting karena tabel refresh di bagian 7.3 memanggil `setAccessToken(null)` sebelum `onSessionEnded`, dan handler aplikasi bertindak hanya bila `status` masih `authenticated`. `end`, `signIn`, dan `signOut` menaikkan penanda generasi sehingga `init()` yang masih berjalan membuang hasilnya bila generasi berubah; `signIn()` juga mengosongkan `accessToken` bila `getMe()` gagal.

`init()` adalah pemuatan profil saat aplikasi dibuka (yang di skill dan acceptance #88 disebut `getProfile()`):

| Keadaan | Hasil |
|---|---|
| `status` bukan `unknown` | Langsung mengembalikan `status`, tanpa request (setelah `signIn`, `signOut`, atau `end`) |
| Dipanggil lagi saat `init()` masih berjalan | Mengembalikan promise yang sama (single-flight) |
| `refresher.refresh()` berhasil, lalu `getMe()` berhasil | `init()` menyimpan `access_token` dari hasil refresh dengan `setAccessToken` (wajib, karena `mockRefresher` tidak terhubung ke store), lalu `authenticated`, `profile` terisi |
| Refresh gagal `SESSION_INVALID` atau `REFRESH_SUPERSEDED` kedua, atau `getMe()` gagal 401 | `anonymous` |
| Error lain (jaringan, 5xx, `ORIGIN_NOT_ALLOWED`, `RESPONSE_SHAPE`) | `status` tetap `unknown`, `bootError` terisi. Layout menampilkan `EmptyState` dengan pesan error (ditambah "Kode: <requestId>" untuk `ServerError`) dan tombol "Coba lagi" (`retryInit()`), bukan halaman login |

- `meDto` (`org/auth#Me`) dan `accessTokenDto` (`org/auth#AccessToken`) ada di `session/me.dto.ts` dan didaftarkan ke contract. Mapper `mapMeDtoToProfile` mengubah `permissions` menjadi `Set`.
- **Wiring di aplikasi** (`src/lib/shared/infrastructure/api.ts`): memanggil `createAppSession` dari `@seduhan/web-kit` untuk membuat `apiClient`, `session`, dan `handlers` dengan dependensi dari aplikasi (`baseURL`, `createAuthRepository`, `selectRefresher`, `queryClient`, `navigate`, `currentPath`). Supaya tidak saling menunggu saat dibuat, `getAccessToken` dan `setAccessToken` membaca variabel `session` lewat closure yang diisi setelah keduanya dibuat.
- **Navigasi** ada di `createSessionHandlers` (`@seduhan/web-kit`), bukan di `web-core` (yang tidak boleh import SvelteKit): `onSessionEnded` hanya bertindak bila `session.status === 'authenticated'` (selain itu diabaikan); bila ya, memanggil `session.end()`, `queryClient.clear()`, lalu `navigate('/login?redirectTo=' + encodeURIComponent(path + search), { replaceState: true })`; `onPasswordChangeRequired` memanggil `navigate('/account/password')` (halamannya dibuat epic #78). Tombol "Coba lagi" memanggil `retrySession`: `session.retryInit()`, lalu bila hasilnya `anonymous` `navigate` ke `/login?redirectTo=...` yang sama dengan `replaceState`, karena guard tidak berjalan ulang tanpa navigasi. `signOut()` diikuti `navigate('/login', { replaceState: true })` dan `queryClient.clear()`.

### 7.5 Guard (#88)

```ts
export type GuardDecision = { allow: true } | { allow: false; redirect: string };
export function requireAuth(session: SessionStore, url: URL): Promise<GuardDecision>;      // anonymous -> /login?redirectTo=<path+search>
export function redirectIfAuthenticated(session: SessionStore, url: URL): Promise<GuardDecision>; // untuk /login
export function safeRedirectTarget(value: string | null, origin: string, fallback?: string): string; // fallback default '/'
```

`safeRedirectTarget` mencegah open redirect. Langkahnya berurutan, dan kegagalan di langkah mana pun mengembalikan `fallback`:

1. `value` kosong atau `null`.
2. `value` memuat `\` atau karakter kontrol (kode 0 sampai 31 dan 127).
3. `value` tidak diawali tepat satu `/` (ditolak: `//evil.com`, `https://evil.com`, `javascript:...`).
4. `const url = new URL(value, origin)` (melempar = ditolak); `url.origin !== origin` ditolak.
5. **Periksa ulang setelah normalisasi**: `new URL()` menghapus dot segment dan men-decode `%2e`, sehingga `/.//evil.com` menjadi `//evil.com`. Karena itu `url.pathname` juga harus diawali tepat satu `/` (bukan `//`).
6. `url.pathname` tanpa garis miring di akhir, dalam huruf kecil, sama dengan `/login` ditolak (mencegah loop, termasuk `/login/` dan `/a/../login`).
7. Hasil: `url.pathname + url.search + url.hash`.

Test wajib (project `server`, `origin` = `https://app.example.id`): `/settings/users?page=2#x` lolos utuh; mengembalikan `fallback`: `null`, `''`, `//evil.com`, `/\evil.com`, `/\t/evil.com`, `/\n/evil.com` (karakter tab dan baris baru sungguhan), `https://evil.com`, `javascript:alert(1)`, `/.//evil.com`, `/a/..//evil.com`, `/%2e//evil.com`, `/%2e%2e//evil.com`, `/login`, `/login/`, `/./login`, `/a/../login`, `/login?redirectTo=/x`. Test tambahan: untuk setiap input di atas, `new URL(hasil, origin).origin === origin`. Algoritma ini diverifikasi dengan semua input tersebut di Node pada 2026-12-28.

`+layout.ts` grup `(app)` memanggil `requireAuth` lalu `redirect(307, decision.redirect)`; status `unknown` dengan `bootError` dibiarkan lewat supaya layout bisa menampilkan tombol "Coba lagi". Guard hanya UX; API tetap memeriksa izin.

### 7.6 Permission dan navigasi (#88)

```ts
export function can(profile: SessionProfile | null, code: string): boolean;
export function canAny(profile: SessionProfile | null, codes: readonly string[]): boolean;
export function filterNav<T extends { permission?: string; children?: T[] }>(items: readonly T[], profile: SessionProfile | null): T[];
```

Item tanpa `permission` tampil untuk semua user yang login. Grup yang semua anaknya tersaring ikut hilang. Owner tidak diperlakukan khusus, karena `permissions` owner sudah berisi semua kode.

### 7.7 Mock (#88)

```ts
export function resolveRepository<T>(useMock: boolean, createMock: () => T, createImpl: () => T): T;
export function mockDelay(ms?: number): Promise<void>;          // default 400 ms
export function hasActiveMock(flags: Record<string, boolean>): boolean;
```

Daftar flag tetap di aplikasi: `src/lib/shared/infrastructure/di/mock-config.ts` (`export const MOCK_FLAGS = { auth: useMock, company: useMock, user: useMock, role: useMock } as const;`).

### 7.8 List dan format (#88)

```ts
export interface ListParams<TSort extends string = string> { page: number; perPage: number; search?: string; sortBy?: TSort; sortOrder?: 'asc' | 'desc'; }
export interface PaginationMeta { page: number; perPage: number; totalData: number; totalPages: number; }
export interface PaginatedResult<T> { items: T[]; meta: PaginationMeta; }
export function toListQuery(params: ListParams, filters?: Record<string, string | undefined>): Record<string, string | number>; // key filter sudah snake_case dari pemanggil, kosong dibuang
export function mapPaginationMeta(dto: PaginationMetaDto): PaginationMeta;

export interface ListUrlAdapter { read(): URL; replace(url: URL): void; } // read() harus reaktif
export type Updater<T> = T | ((old: T) => T);
export interface ListStateOptions<TSort extends string, TFilter extends string> {
	url: ListUrlAdapter;
	sortFields: readonly TSort[];
	defaultSort: { id: TSort; desc: boolean };
	filters: Record<TFilter, (value: string) => boolean>;
	pageSizes?: readonly number[]; // default [10, 20, 50, 100]
	storage?: Pick<Storage, 'getItem' | 'setItem'>;
}
export function createListState<TSort extends string, TFilter extends string>(options: ListStateOptions<TSort, TFilter>): ListState<TSort, TFilter>; // URL: search, sort, order, page, filter keys; nilai default tidak ditulis; pageSize di localStorage ('seduhan.list.page-size')
export function listViewState(query: { isError: boolean; isPending: boolean; isPlaceholderData: boolean; itemCount: number }): { isLoading: boolean; isEmpty: boolean };

export function formatIdr(amount: number): string;     // rupiah utuh (pkg/money), Intl id-ID IDR tanpa desimal; melempar bila bukan safe integer
export function formatQuantity(value: string, maxFractionDigits?: number): string; // decimal string, tanpa parseFloat; default 4 digit, nol di belakang dibuang
export function formatDateTime(value: Date, style?: 'date' | 'datetime'): string;  // Intl id-ID
export const decimalStringSchema: z.ZodString;          // /^-?\d+(\.\d+)?$/
export const dateTimeStringSchema: z.ZodString;          // z.iso.datetime({ offset: true }); tetap string, tanpa transform
export function parseDateTime(value: string): Date;     // dipakai mapper; melempar bila tidak valid (sudah dijamin DTO)
```

## 8. DTO dan Contract Check (#84)

### 8.1 Konvensi DTO

- Lokasi: `src/features/<feature>/infrastructure/<feature>.dto.ts` di aplikasi, atau `packages/web-core/src/**/<name>.dto.ts` untuk DTO bersama. Satu schema Zod per komponen spec yang dipakai, nama `camelCase` + `Dto` (`userListItemDto`), tipe `UserListItemDto = z.output<typeof userListItemDto>`.
- Field memakai nama wire (`snake_case`) persis seperti spec. Mapper (`<feature>.mapper.ts`) yang mengubahnya ke entity.
- Setiap DTO didaftarkan ke komponen yang dicerminkannya:

```ts
export const userListItemDto = defineDto('org/users#UserListItem', z.object({ ... }));
```

- Referensi `'<file>#<Component>'`: `<file>` adalah path file spec tanpa `api-spec/modules/` dan tanpa `.yaml` (`org/users`, `inventory`), atau `common` untuk `api-spec/common.yaml`.
- DTO mencerminkan komponen **utuh**: setiap field spec ada di DTO dan sebaliknya. Field opsional di spec (tidak ada di `required`) memakai `.optional()`; `nullable: true` memakai `.nullable()`.
- Response endpoint yang dipakai aplikasi harus mereferensikan komponen bernama untuk `data` (atau `items` array-nya). Schema inline di path tidak bisa dipetakan; bila ada, spec diperbaiki dulu (`api-contract.md`).
- DTO menggambarkan bentuk **wire**: tanpa `.transform()`, `.pipe()`, `.default()`, `.catch()`, atau `.preprocess()`. Konversi (tanggal ke `Date`, permission ke `Set`) dilakukan mapper. Selain menjaga arti DTO, `z.toJSONSchema()` melempar error untuk transform ("Transforms cannot be represented in JSON Schema"), jadi contract check akan gagal.
- Request body juga punya DTO (`createUserRequestDto`, `defineDto('org/users#CreateUserRequest', ...)`) supaya mapper ke wire ikut dicek.

### 8.2 API contract

```ts
export const contractRegistry: z.core.$ZodRegistry<{ spec: string }>;
export function defineDto<S extends z.ZodType>(spec: string, schema: S): S;   // register ke contractRegistry, kembalikan schema yang sama
export interface ContractIssue { dto: string; spec: string; path: string; message: string; }
export function checkContracts(options: { modules: Record<string, unknown>; bundledRoot: string }): ContractIssue[];
```

Setiap package yang punya DTO memiliki satu file `src/contract.contract.spec.ts`:

```ts
const modules = import.meta.glob('./**/*.dto.ts', { eager: true });
test('DTO cocok dengan api-spec', () => {
  expect(checkContracts({ modules, bundledRoot: '../../api-spec/.bundled' })).toEqual([]);
});
```

`vitest.config.ts` punya project `contract` (Node) yang hanya menjalankan `*.contract.spec.ts`; task Turborepo `contract` = `vitest run --project contract`, bergantung pada `//#spec:bundle`.

### 8.3 Bundle spec

- Root script `spec:bundle` menjalankan `@redocly/cli bundle` untuk `api-spec/common.yaml` dan setiap `api-spec/modules/**/*.yaml`, menulis `api-spec/.bundled/<path>.json` (contoh `api-spec/.bundled/org/users.json`, `api-spec/.bundled/common.json`). Folder `.bundled/` masuk `.gitignore`.
- Bundle per file: komponen dari `common.yaml` dan `shared.yaml` ikut tersalin ke bundle file pemakainya, jadi satu referensi `org/users#UserListItem` cukup untuk me-resolve semua `$ref`.

### 8.4 Aturan perbandingan

Schema Zod diubah dengan `z.toJSONSchema(schema, { target: 'openapi-3.0', io: 'output' })`, komponen spec di-resolve dari bundle, lalu keduanya dinormalkan ke bentuk kanonik dan dibandingkan:

| Aspek | Aturan |
|---|---|
| Tipe | `string`, `integer`, `number`, `boolean`, `object`, `array` harus sama. `z.number().int()` = `integer` |
| Field | Nama field di kedua sisi harus sama persis (tidak ada field lebih atau kurang) |
| `required` | Daftar field wajib harus sama |
| `nullable` | Harus sama (`nullable: true` di spec = `.nullable()` di Zod) |
| `enum` | Himpunan nilai harus sama (`null` di enum spec diabaikan karena sudah diwakili `nullable`); `z.literal` = enum satu nilai |
| `format` | Dicek hanya untuk `uuid`, `date-time`, `date`, `email`. Format lain (`int64`, `password`) diabaikan |
| `allOf` | Objek digabung (properties dan `required`) sebelum dibandingkan |
| `$ref` | Di-resolve rekursif; objek inline dibandingkan sebagai bagian induknya |
| Tanpa tipe (`details` di `Error`) | Hanya cocok dengan `z.unknown()` |
| Objek bebas (`type: object` tanpa properties) | Hanya cocok dengan `z.record(z.string(), z.unknown())` |
| Diabaikan | `pattern`, `minimum`, `maximum`, `minLength`, `maxLength`, `default`, `description`, `example` (aturan validasi form ada di schema form, bukan DTO) |
| Tidak didukung | `oneOf`, `anyOf` di spec, `discriminator`, `additionalProperties` bertipe, union di Zod selain `nullable`, kunci JSON Schema yang tidak dikenal, properti `allOf` yang bentrok, `$ref` rekursif, `type` berupa array, tuple Zod, `nullable` di samping `$ref` (pakai `allOf`), `.default()`/`.catch()` di DTO, transform di Zod (pengecualian dari `z.toJSONSchema()` ditangkap dan dilaporkan sebagai issue DTO itu). Menghasilkan issue "pola belum didukung", tidak pernah lolos diam-diam |

Pesan issue: `<dto> -> <spec>: <path>: <pesan>`, contoh `userListItemDto -> org/users#UserListItem: $.roles[].code: ada di spec, tidak ada di DTO`. DTO yang referensinya tidak ditemukan juga issue.

### 8.5 Hasil spike (2026-12-28)

Spike di folder scratch (tidak di-commit) dengan `zod` 4.6.7 dan `@redocly/cli` 2.99.0 terhadap `api-spec/modules/org/users.yaml` dan `auth.yaml`:

| Pasangan | Hasil |
|---|---|
| `PaginationMeta` (`common`) | Cocok |
| `Error` (`details` tanpa tipe vs `z.unknown()`) | Cocok |
| `Me` (objek inline `company`, array string) | Cocok |
| `LoginResult` (`allOf` dari `AccessToken` dan objek `user`) | Cocok setelah `allOf` digabung |
| `UserListItem` | Tertangkap beda: field `roles[].code` (nullable, opsional) ada di `RoleRef` spec tetapi lupa ditulis di DTO spike; cocok setelah ditambahkan |
| `UserListItem` dengan `name` diganti `fullName` | Tertangkap: `required` beda, `name` hilang, `fullName` tidak ada di spec |

Semua pasangan diuji ulang dengan target `openapi-3.0` dan hasilnya sama. Temuan yang menjadi aturan di bagian 8.4: `z.uuid()` dan `z.number().int()` menambahkan `pattern`, `minimum`, dan `maximum` yang harus diabaikan; target `openapi-3.0` menghasilkan `nullable: true` sehingga lebih mudah dibandingkan dengan spec daripada `anyOf` null di draft 2020-12; `z.literal` menjadi `enum` satu nilai; `z.object` menambahkan `additionalProperties: false` dan `z.record` menambahkan `additionalProperties: {}`, yang dipakai untuk mengenali objek bebas.

## 9. `apps/warehouse` (#90, #91)

### 9.1 Struktur

```
apps/warehouse/
  package.json            # @seduhan/warehouse
  vite.config.ts          # tailwindcss(), sveltekit({ preprocess, adapter: adapter-static (fallback 'index.html'), alias $lib, $features }), Icons({ compiler: 'svelte' }), optimizeDeps.exclude: ['@seduhan/ui', '@seduhan/web-core', '@seduhan/web-kit', 'bits-ui', '@tanstack/svelte-table', '@tanstack/svelte-store', '@tanstack/svelte-query', 'sveltekit-superforms']
  tsconfig.json           # extends @seduhan/config/tsconfig.base.json dan $app/tsconfig (dibuat `svelte-kit sync`); types memuat $app/types
  vitest.config.ts        # project server, client, contract
  playwright.config.ts    # webServer: pnpm run build && pnpm run preview, port 4173, env VITE_MOCK=true
  .env.example            # VITE_API_BASE_URL=http://localhost:8080/api/v1 dan # VITE_MOCK=true
  static/
    logo.svg              # logo sementara kotak "W" #155e75 (WF-Q1)
  src/
    app.html              # script tema inline (bagian 5.5), splash screen awal (#splash), dan favicon
    app.css               # @import '@seduhan/ui/theme.css'; @source '../../../packages/ui/src'
    lib/shared/
      splash.ts           # setSplashStatus, removeSplash
      infrastructure/
        di/mock-config.ts   # MOCK_FLAGS
        api.ts              # wiring createAppSession (@seduhan/web-kit) (bagian 7.4)
        list-url.svelte.ts  # wrapper createListUrl (@seduhan/web-kit)
        nav.ts              # NAV_ITEMS, kartu hub pengaturan, judul halaman
        query-client.ts     # instance createQueryClient (@seduhan/web-kit)
        brand.ts            # APP_NAME, nama aplikasi yang tampil di UI
      presentation/
        AppBrand.svelte     # logo (static/logo.svg) dan nama aplikasi (sidebar, halaman login)
        PermissionGate.svelte # gerbang izin per halaman di AppShell (bagian 9.5)
    features/auth/        # #90: AuthRepository real dan mock, halaman login sementara
    features/user/        # #91: fitur contoh
    routes/
      +layout.ts          # export const ssr = false; export const prerender = false
      +layout.svelte      # QueryClientProvider, Toaster, import app.css
      +error.svelte       # halaman error rute (404 dan error generik, bagian 9.5)
      login/+page.ts, +page.svelte
      (app)/+layout.ts    # requireAuth
      (app)/+layout.svelte # AppShell, Sidebar, Header
      (app)/+page.svelte  # dashboard kosong ("Selamat datang, <nama>")
      (app)/settings/+page.svelte        # hub pengaturan (kartu sesuai permission)
      (app)/settings/users/+page.svelte  # #91
```

SvelteKit 3 menolak `svelte.config.js` (`config_file_unsupported`), menghapus modul `$lib`, dan menandai opsi `alias` deprecated (pengganti: subpath imports `#lib`, `#features` di `package.json`). Aplikasi tetap memakai `$lib` dan `$features` lewat `alias` karena rule, skill, dan plan task lain menulis keduanya; pindah ke subpath imports adalah perubahan sendiri untuk semua aplikasi web.

### 9.2 Navigasi fase 0

| Grup | Item | `href` | Permission |
|---|---|---|---|
| (tanpa label) | Dashboard | `/` | - |
| Sistem | Pengaturan | `/settings` | `canAny` dari kartu hub |

Kartu hub `/settings`: User (`/settings/users`, `org.user.view`), Role (`/settings/roles`, `org.role.view`), Riwayat login (`/settings/login-history`, `org.login_history.view`), Company dan lokasi (`/settings/company`, `org.company.manage`). Kartu yang belum dibuat tampil `disabled` dengan teks "Segera" sampai task-nya di epic #78 selesai (saat ini aktif: User #91, Company dan lokasi #174). Grup Inventory, Pembelian, Distribusi, dan Keuangan ditambahkan oleh epic fiturnya masing-masing.

### 9.3 Login, wajib ganti password, dan mock (#90, #170)

- `features/auth/infrastructure/auth.repository.mock.ts`: sesi dalam memori dengan akun mock (`admin`, `kantor`, `staf`, `baru`, `terkunci`), mengekspor `authRepositoryMock`, `credentialRepositoryMock`, `accountRepositoryMock`, dan `mockRefresher`. Mock diaktifkan lewat `VITE_MOCK=true` (`MOCK_FLAGS` di `mock-config.ts`).
- `/login` berisi `Card` dengan form superforms (`Username atau email`, `Password`, `Alert` untuk error dan pesan terkunci `ACCOUNT_LOCKED`). Setelah masuk, `session.signIn` memuat `/auth/me`; bila `mustChangePassword` benar, `(app)/+layout.ts` mengarahkan ke `/account/password` tanpa `AppShell`, dan setelah berhasil mengarahkan ke `/`.
- `features/auth/infrastructure/auth.repository.impl.ts` memakai endpoint nyata (`/auth/login`, `/auth/me`, `/auth/logout`, `/auth/password`; refresh lewat `apiClient`).

### 9.4 Fitur contoh user (#91, #172)

| Bagian | Isi |
|---|---|
| Entity | `User { id, name, username, email: string \| null, status: 'active' \| 'inactive', mustChangePassword, lastLoginAt: Date \| null, roles: { id, code: string \| null, name }[] }`, `CreatedUser { user, temporaryPassword }` |
| DTO | `userListItemDto` (`org/users#UserListItem`), `roleRefDto` (`org/users#RoleRef`), `createUserRequestDto` (`org/users#CreateUserRequest`), `userDetailDto` (`org/users#UserDetail`), `userWithTemporaryPasswordDto` (`org/users#UserWithTemporaryPassword`); `last_login_at` memakai `dateTimeStringSchema.nullable().optional()` dan mapper memanggil `parseDateTime` |
| Repository | `UserRepository.list(params: ListParams<'name' \| 'username' \| 'created_at' \| 'last_login_at'>, filters: { status?, roleId? }): Promise<Result<PaginatedResult<User>>>` (`GET /users`) dan `UserRepository.create(input: CreateUserInput): Promise<Result<CreatedUser>>` (`POST /users`) |
| Mock | 35 user seed yang lolos `userListItemDto.parse`, search pada nama, username, email; sort dan pagination sama dengan API; `create` memvalidasi role aktif, `OWNER_ONLY`, dan duplikasi username/email (termasuk user nonaktif); `mockDelay` |
| Halaman | `/settings/users`, breadcrumb Pengaturan > User, toolbar (cari dengan debounce 300 ms, filter status, filter role dari `GET /roles/lookup`), tombol `"Tambah user"` (`org.user.manage`), `DataTable` kolom Nama, Username, Email, Role, Status (`Badge`), Login terakhir; empat state (`interaction-states`); dialog tambah user dan `TemporaryPasswordDialog` sekali lihat |

### 9.5 Halaman error dan akses ditolak (#212)

- **Error rute (`+error.svelte`, `RouteError` dari `@seduhan/ui`)**: dipasang di `src/routes/+error.svelte` dengan `homeHref={resolve('/(app)')}`. Menampilkan varian `404` ("Halaman tidak ditemukan" dengan tautan "Ke Dashboard") dan varian generik untuk status lain ("Terjadi kesalahan" dengan tombol "Muat ulang" dan tautan "Ke Dashboard"); pesan error internal tidak pernah ditampilkan. Karena memakai `adapter-static` dan SvelteKit membungkus node rute dalam `<svelte:boundary>`, error pada `load` maupun render bermuara di sini di luar `AppShell`.
- **Akses ditolak (`PermissionGate`, `ForbiddenState` dari `@seduhan/ui`)**: tampil di dalam `AppShell` dengan pesan "Kamu tidak punya akses ke halaman ini" dan tautan "Ke Dashboard" (`homeHref`), berasal dari dua jalur:
  1. **Gerbang izin klien**: `(app)/+layout.svelte` membungkus `children` dalam `PermissionGate` yang memeriksa `canViewPage(profile, pathname)` dari `nav.ts` sebelum halaman dimuat sehingga request data halaman tidak ikut terkirim.
  2. **Respons API `FORBIDDEN` atau `OWNER_ONLY`**: halaman daftar (seperti `UserListPage`) memeriksa `isErrorCode(error, 'FORBIDDEN', 'OWNER_ONLY')` dan mengganti toolbar serta tabel dengan `ForbiddenState` tanpa tombol "Coba lagi". Error lain tetap menampilkan cabang error tabel dengan "Coba lagi".
- **Aturan halaman baru**: setiap halaman baru di `apps/warehouse` wajib mendaftarkan izinnya pada entri `PAGES` di `nav.ts` (yang paling panjang cocok lebih dulu; halaman di bawah `/settings/*` tanpa entri sendiri mewarisi izin any-of milik hub `/settings`). Pemeriksaan klien hanya untuk UX; API tetap menjadi otoritas.

## 10. Test

| Project Vitest | Lingkungan | Pola file | Package |
|---|---|---|---|
| `server` | Node | `*.spec.ts`, `*.test.ts` (bukan `*.svelte.spec.ts`, bukan `*.contract.spec.ts`) | semua |
| `client` | Chromium (`@vitest/browser-playwright`) | `*.svelte.spec.ts` | ui, web-kit, warehouse |
| `storybook` | Chromium (`@storybook/addon-vitest`) | `*.stories.svelte` | ui |
| `contract` | Node | `*.contract.spec.ts` | web-core, warehouse |

- `expect.requireAssertions: true` di semua project (`svelte-testing.md` bagian 5).
- E2E Playwright (`*.e2e.ts`) hanya di `apps/warehouse`, terhadap `pnpm run preview` dengan `VITE_MOCK=true` (diatur di `playwright.config.ts`). Wajib di #90/#170: anonim ke `/` diarahkan ke `/login?redirectTo=%2F`, masuk kembali ke `/`, wajib ganti password, dan keluar kembali ke `/login`.
- Test wajib per task tercantum di acceptance issue masing-masing; test refresh (#87) memakai fake adapter axios dari `@seduhan/web-core/testing`, bukan `vi.mock`.

## 11. CI

Workflow `.github/workflows/web.yml` (#82, diperluas di #83 dan #84, dipecah di #203), dua job paralel di `ubuntu-latest`: `web` (semua pemeriksaan kecuali test `@seduhan/ui`) dan `ui-test` (test `@seduhan/ui` saja). `ui-test` tanpa `needs`, dan dipisah supaya test browser `ui` tidak berebut CPU dengan task lain.

Langkah 1 sampai 4 sama di kedua job:

1. `actions/checkout`, `pnpm/action-setup` (membaca `packageManager`), `actions/setup-node` (`node-version-file: .nvmrc`, `cache: pnpm`).
2. `pnpm install --frozen-lockfile`.
3. `pnpm exec playwright install --with-deps chromium` dari root, memakai devDependency `playwright` root (dibutuhkan project `client`, `storybook`, dan e2e; ditambahkan saat package pertama yang memakainya ada, #83). `~/.cache/ms-playwright` di-cache dengan key versi Playwright; saat cache kena tidak ada langkah instalasi. Paket sistem Chromium berasal dari image runner, sehingga tidak ada unduhan `apt`.
4. Cache lokal Turborepo `.turbo/cache` dipulihkan (`actions/cache`, key per job dan per commit, fallback ke cache terbaru milik job yang sama; cache bersifat immutable, jadi dua job tidak boleh berbagi key), sehingga task dengan input yang tidak berubah diambil dari cache. `turbo.json` memasukkan `.nvmrc` dan `.npmrc` ke `globalDependencies`, sehingga upgrade Node atau perubahan konfigurasi npm membatalkan seluruh cache. Entri yang lebih tua dari 7 hari dihapus di akhir job agar cache tidak terus membesar.

Job `web` lalu menjalankan:

1. `pnpm format:check`.
2. `pnpm spec:lint`.
3. `pnpm turbo run lint check build contract storybook:build`.
4. `pnpm turbo run test --filter='!@seduhan/ui'`.
5. `pnpm --filter @seduhan/design-tokens build && git diff --exit-code packages/ui/src/theme.generated.css` (#83).
6. `pnpm turbo run e2e` (#90).

Job `ui-test` lalu menjalankan `pnpm turbo run test --filter=@seduhan/ui`.

Path filter (`pull_request` dan `push` ke `main`): `apps/warehouse/**`, `apps/cafe/**`, `packages/**`, `!packages/go-core/**`, `api-spec/**`, `scripts/bundle-spec.mjs`, `package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml`, `turbo.json`, `.nvmrc`, `.npmrc`, `.prettierignore`, `prettier.config.js`, `.github/workflows/web.yml`. PR yang hanya mengubah `api-spec/**` tetap menjalankan contract check. Concurrency dan `permissions: contents: read` mengikuti `go.yml`; `TURBO_TELEMETRY_DISABLED=1`; `timeout-minutes: 15` di tiap job agar job yang macet berhenti cepat.

## 12. Pemetaan ke Task

| Task | Bagian dokumen ini | Catatan |
|---|---|---|
| #82 tooling | 3, 4, 11 | `typescript` 6.0.3 (K10) |
| #83 tokens | 3, 5 (termasuk 5.6 sampai 5.7), 6.1, 6.6 | Test `derive.spec.ts` bagian 5.7 wajib |
| #84 contract | 7.2 (DTO envelope), 8 | |
| #85 ui-base | 6.1, 6.2, 6.6 | |
| #86 ui-overlay | 6.1, 6.3, 6.6 | |
| #87 core-http | 7.1, 7.2, 7.3 | Termasuk Web Locks dan test multi-tab dengan fake lock. Test wajib: `refresh()` yang dipanggil langsung dan dapat 401 `SESSION_INVALID` tidak memanggil `onSessionEnded`; request yang dapat 401 saat `getAccessToken()` sudah `null` gagal dengan `UnauthorizedError` tanpa memanggil `/auth/refresh`. Error (bagian 7.1): setiap baris tabel pemetaan termasuk `CANCELED` dan `UNKNOWN_ERROR`; teks lokal di `message`; `requestId` dari `x-request-id`; `isErrorCode` mempersempit tipe di kedua cabang (test tipe); `toFieldErrors` untuk key yang sudah camelCase, angka (`address_line_1`), indeks array, `keyMap` yang menang atas konversi, dan path tak dikenal masuk `unmatched` |
| #88 core-session | 7.4 sampai 7.8 | `getProfile()` di acceptance = `SessionStore.init()`. Test wajib: pengunjung tanpa cookie (fake refresher gagal `SESSION_INVALID`) menjalankan `init()`, hasilnya `anonymous`; `setAccessToken` tidak mengubah `status`; test `safeRedirectTarget` bagian 7.5 |
| #89 ui-table | 6.4, 6.6 | |
| #90 shell | 5.5, 6.5, 7.1 (`applyServerErrors`), 7.4 (wiring dan navigasi), 9.1 sampai 9.3, 10, 11 langkah 7 | Test wajib: handler `onSessionEnded` tidak bernavigasi bila `status` bukan `authenticated`, dan bernavigasi sekali ke `/login?redirectTo=...` bila ya; `applyServerErrors` memasang field yang dikenal dan mengembalikan sisanya sebagai "Label: pesan" |
| #91 sample | 9.4 | Task USR epic #78 melanjutkan fitur ini |

## 13. Pertanyaan Terbuka

| # | Pertanyaan | Dampak | Sementara |
|---|---|---|---|
| WF-Q1 | Logo brand dari client (overview Q8, Q19). Warna utama `warehouse` sudah dipilih: petrol (K4, 2026-12-29) | Logo di sidebar, halaman login, splash screen, dan favicon | Kotak berhuruf "W" (`static/logo.svg`) dan teks "Warehouse App" |
| WF-Q2 | Hosting aplikasi web dan Storybook. **Ditutup** 2027-01-02 ([ADR-0016](./adr/0016-hosting-deploy-backup.md)) | Deploy, publish Storybook | Satu origin per aplikasi (SPA di `/`, API di `/api`, bagian 7.3), Storybook di Cloudflare Pages |
| WF-Q3 | Zona waktu tampilan tanggal (company atau browser) | `formatDateTime` | Zona waktu browser |
| WF-Q4 | Kapan upgrade dari Node 22 (EOL 2027-04-30) ke LTS berikutnya | `.nvmrc`, `engines.node`, CI, mesin developer | Node 22; upgrade lewat PR sendiri sebelum 2027-04-30 |
