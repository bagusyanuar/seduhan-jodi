# ADR-0001: Monorepo dengan pnpm workspace dan Turborepo

| | |
|---|---|
| **Status** | Accepted |
| **Tanggal** | 2026-12-24 |
| **Pengambil keputusan** | Tech lead project |
| **Dikonsultasikan ke** | - |
| **Menggantikan** | - |
| **Terkait** | ADR-0002, ADR-0003, ADR-0005 |

---

## Konteks

Seduhan Jodi adalah ERP untuk client F&B yang mencakup POS, Office, Finance, HRIS, dan Warehouse. Sistem terdiri dari beberapa aplikasi dengan tiga stack berbeda:

- **Go** untuk backend (API dan worker)
- **SvelteKit** untuk backoffice web
- **Flutter** untuk aplikasi tablet (POS, KDS, ESS)

Semua aplikasi memakai kontrak API yang sama, banyak kode bersama (UI, client API, library Go), dan sering berubah bersamaan dalam satu fitur. Tim sudah terbiasa memakai pnpm workspace dan Turborepo di project frontend sebelumnya.

## Faktor Pertimbangan

1. Perubahan lintas aplikasi (misalnya endpoint baru beserta client web dan mobile) bisa dikerjakan dan direview dalam satu PR
2. Kontrak API dan kode bersama selalu sinkron
3. Build dan test hanya untuk bagian yang berubah, dengan caching
4. Memakai tooling yang sudah dikuasai tim
5. Overhead setup dan perawatan rendah

## Opsi yang Dipertimbangkan

### Opsi 1: Polyrepo (satu repo per aplikasi)

- **Kelebihan:** batas kepemilikan jelas, pipeline CI per repo sederhana.
- **Kekurangan:** perubahan lintas aplikasi tersebar di banyak PR, kontrak API mudah tidak sinkron, kode bersama harus dipublish sebagai package.

### Opsi 2: Monorepo dengan Makefile/Taskfile saja

- **Kelebihan:** paling sederhana, tanpa dependensi tambahan.
- **Kekurangan:** tidak ada caching, tidak tahu dependensi antar package, sehingga CI akan membangun semuanya.

### Opsi 3: Monorepo dengan pnpm workspace + Turborepo

- **Kelebihan:** caching lokal dan remote, `--filter` untuk menjalankan task hanya pada package yang berubah, sudah dikuasai tim.
- **Kekurangan:** Turborepo berbasis ekosistem JS, sehingga aplikasi Go dan Flutter perlu dibungkus `package.json`.

### Opsi 4: Monorepo dengan Nx atau Bazel

- **Kelebihan:** dukungan polyglot lebih baik (plugin Go dan Flutter untuk Nx, Bazel untuk skala sangat besar).
- **Kekurangan:** kurva belajar tinggi, konfigurasi berat, berlebihan untuk ukuran tim dan project saat ini.

## Keputusan

Kami memilih **Opsi 3: monorepo dengan pnpm workspace + Turborepo**.

Turborepo menjadi task runner dan cache di atas tiga manajer dependensi bawaan masing-masing ekosistem:

| Ekosistem | Manajer dependensi |
|---|---|
| JS / Svelte | pnpm workspace (`pnpm-workspace.yaml`) |
| Go | `go.mod` (dan `go.work` jika ada lebih dari satu module) |
| Dart / Flutter | pub workspace (`pubspec.yaml` root, Dart 3.6+) |

Aplikasi Go dan Flutter memiliki `package.json` tipis yang script-nya memanggil perintah bawaan (`go build`, `flutter test`, dan lainnya). Caching untuk Go dan Flutter diatur lewat `inputs` dan `outputs` di `turbo.json` per package.

Struktur tingkat atas:

```
apps/        # aplikasi yang di-deploy: api, worker, backoffice, pos, kds, ess
packages/    # kode bersama: ui, api-client, config, dart/*
api-spec/    # kontrak OpenAPI
docs/        # dokumentasi
```

## Konsekuensi

### Positif

- Satu PR untuk satu fitur, walaupun menyentuh Go, Svelte, dan Flutter sekaligus.
- Kontrak API dan client hasil generate selalu satu versi.
- CI cepat karena hanya menjalankan task yang terdampak dan memakai cache.

### Negatif / Trade-off

- Turborepo tidak memahami import Go dan Dart. Dependensi antar package non-JS harus dideklarasikan manual (dependensi `workspace:*` di `package.json` atau `inputs` di `turbo.json`).
- Developer perlu memasang tiga toolchain (Node, Go, Flutter).
- Artifact build mobile (APK/IPA) terlalu besar untuk remote cache.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Versi toolchain berbeda antar developer | Kunci versi lewat `.mise.toml` (atau `.nvmrc`, `go.mod` toolchain, `.fvmrc`) |
| Cache Go/Flutter tidak invalid saat kode bersama berubah | Deklarasikan dependensi antar package secara eksplisit dan uji perilaku cache saat setup |
| CI mobile lambat dan mahal | Pisahkan job mobile dan jalankan hanya jika `apps/pos/**` atau `packages/dart/**` berubah |

## Tindak Lanjut

- [ ] Scaffold struktur monorepo (`pnpm-workspace.yaml`, `turbo.json`, wrapper `package.json` untuk Go dan Flutter)
- [ ] Tentukan cara mengunci versi toolchain
- [ ] Setup CI dengan filter path dan remote cache

## Kapan Ditinjau Ulang

- Jika jumlah aplikasi atau package non-JS bertambah banyak sehingga deklarasi dependensi manual sering salah, pertimbangkan Nx.
- Jika waktu build CI tetap lambat meskipun cache sudah dioptimalkan.

## Referensi

- [Turborepo](https://turbo.build/repo/docs)
- [pnpm workspace](https://pnpm.io/workspaces)
- [Dart pub workspaces](https://dart.dev/tools/pub/workspaces)
