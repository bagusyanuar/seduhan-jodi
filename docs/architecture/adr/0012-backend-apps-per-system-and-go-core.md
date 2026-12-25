# ADR-0012: Aplikasi backend per sistem dengan Go module bersama `packages/go-core` dan `go.work`

| | |
|---|---|
| **Status** | Accepted |
| **Tanggal** | 2026-12-25 |
| **Pengambil keputusan** | Tech lead project |
| **Dikonsultasikan ke** | Tim developer |
| **Menggantikan** | ADR-0010, bagian struktur backend (satu `apps/api` yang di-deploy dua kali dengan `ENABLED_MODULES`) |
| **Terkait** | ADR-0001, ADR-0002, ADR-0008, ADR-0010, ADR-0011 |

---

## Konteks

ADR-0010 memutuskan dua sistem terpisah (Yuli dan Seduhan Jodi) dalam satu monorepo. Untuk backend, ADR-0010 memakai **satu kode Go di `apps/api`** yang di-deploy dua kali, dengan modul aktif dipilih lewat konfigurasi `ENABLED_MODULES`.

ADR-0011 kemudian membagi tim per sistem: satu developer memegang sistem Yuli, satu developer memegang sistem Seduhan Jodi. Dengan pembagian ini muncul kebutuhan:

1. Setiap sistem punya **folder backend sendiri** yang jelas pemiliknya dan menjadi satu unit deploy.
2. Modul yang dipakai kedua sistem (`org`, `inventory`, `procurement`, nanti `finance`) tetap **tidak disalin**.
3. Kalau kelak repo dipisah per sistem, backend sistem itu bisa diambil tanpa memecah satu aplikasi besar.

Belum ada kode Go sama sekali, sehingga struktur masih bisa diubah tanpa biaya migrasi.

## Faktor Pertimbangan

1. Folder dan unit deploy backend per sistem, sesuai pembagian tim
2. Tidak ada duplikasi modul bersama
3. Pemisahan repo kelak semudah mungkin
4. Modul yang tidak dipakai sebuah sistem tidak ikut ter-compile
5. Kerumitan build dan CI tetap wajar

## Opsi yang Dipertimbangkan

### Opsi 1: Satu `apps/api`, modul aktif lewat konfigurasi (ADR-0010)

- **Kelebihan:** satu `go.mod`, build paling sederhana.
- **Kekurangan:** tidak ada folder backend per sistem. Semua modul ikut ter-compile di kedua deployment. Kesalahan konfigurasi bisa menyalakan modul yang salah. Memisahkan repo kelak berarti memecah `apps/api`.

### Opsi 2: Backend per sistem, modul disalin ke masing-masing

- **Kelebihan:** pemisahan paling tegas.
- **Kekurangan:** modul bersama ditulis dua kali, dan perbaikan bug harus dilakukan di dua tempat.

### Opsi 3: Aplikasi backend tipis per sistem, modul dan fondasi di satu Go module bersama, dihubungkan `go.work`

- **Kelebihan:** folder dan unit deploy per sistem, modul tidak disalin, daftar modul ditentukan di kode (bukan konfigurasi), dan pemisahan repo kelak cukup mengambil aplikasi sistem beserta Go module bersama.
- **Kekurangan:** tiga `go.mod`, butuh `go.work`, dan build Docker atau CI harus menyertakan Go module bersama.

## Keputusan

Kami memilih **Opsi 3**.

### Struktur

```text
go.work                              # use ./apps/warehouse-api, ./apps/cafe-api, ./packages/go-core
apps/
├── warehouse-api/                   # backend sistem Yuli (tipis)
│   ├── go.mod                       # module github.com/bagusyanuar/seduhan-jodi/apps/warehouse-api
│   ├── cmd/
│   │   ├── api/main.go
│   │   ├── worker/main.go
│   │   └── migrate/main.go
│   └── internal/
│       ├── config/                  # konfigurasi khusus sistem Yuli
│       └── bootstrap/
│           └── modules.go           # daftar modul Yuli, berurutan:
│                                    # org, inventory, procurement, distribution, (finance)
├── cafe-api/                        # backend sistem Seduhan Jodi (tipis, nama final menyusul)
│   ├── go.mod
│   ├── cmd/ (api, worker, migrate)
│   └── internal/
│       ├── config/
│       └── bootstrap/modules.go     # org, catalog, sales, inventory, procurement, (finance), hr
packages/
└── go-core/                         # Go module bersama
    ├── go.mod                       # module github.com/bagusyanuar/seduhan-jodi/packages/go-core
    ├── pkg/                         # utilitas teknis (rule go-architecture.md bagian 4)
    ├── platform/                    # database, outbox, eventbus, audit, docnumber,
    │                                # middleware, config loader, server dan worker helper
    ├── modules/
    │   └── <modul>/                 # org, catalog, sales, inventory, procurement,
    │       ├── domain/              # distribution, finance, hr
    │       ├── usecase/
    │       ├── infrastructure/
    │       ├── delivery/
    │       └── module.go            # Register (HTTP dan repository) dan RegisterConsumers (worker)
    └── migrations/
        └── <modul>/                 # migration per modul (ADR-0008)
```

### Aturan

- **Aplikasi sistem itu tipis.** Isinya hanya proses (`cmd/`), konfigurasi sistem, dan daftar modul di `internal/bootstrap/modules.go`. Logika bisnis tidak boleh ditulis di aplikasi sistem.
- **Daftar modul ditentukan di kode.** Sistem Yuli tidak meng-import modul `catalog`, `sales`, atau `hr`, jadi modul itu tidak ikut ter-compile. Konfigurasi `ENABLED_MODULES` dari ADR-0010 tidak dipakai.
- **Setiap modul mendaftarkan dirinya sendiri** lewat `modules/<modul>/module.go`. Aplikasi sistem hanya memanggil fungsi register modul yang dipakainya, berurutan. Menambah modul ke satu sistem tidak mengubah wiring modul lain.
- **Runner migration** di setiap aplikasi sistem menjalankan folder `packages/go-core/migrations/<modul>` untuk modul yang ada di daftarnya, ke database sistem itu.
- **Batas di dalam `go-core`** (dijaga linter `depguard` di CI dan review):
  - `pkg/` tidak meng-import `platform/` atau `modules/`.
  - `platform/` tidak meng-import `modules/`.
  - Antar modul hanya lewat paket `domain` (rule `go-architecture.md` bagian 3).
- **`go.work` di-commit** di root repo, karena ini monorepo aplikasi, bukan library. Build Docker setiap aplikasi sistem memakai konteks root repo agar `packages/go-core` ikut tersedia.
- **Satu versi dependensi.** Dependensi pihak ketiga yang sama dipakai dengan versi yang sama di ketiga module. Pemeriksaannya masuk CI.
- Yang tidak berubah dari ADR-0010: dua sistem dengan database, deployment, dan aplikasi sendiri; integrasi menyusul; sistem Yuli lebih dulu.

### Kepemilikan

| Folder | Pemilik |
|---|---|
| `apps/warehouse-api` | Developer sistem Yuli |
| `apps/cafe-api` | Developer sistem Seduhan Jodi |
| `packages/go-core/pkg`, `platform`, `modules/org`, `go.work` | Bersama (ADR-0011) |
| `packages/go-core/modules/<modul>` dan `migrations/<modul>` | Pemilik modul (ADR-0011) |

## Konsekuensi

### Positif

- Setiap developer punya aplikasi backend sendiri yang menjadi satu unit deploy.
- Modul bersama ditulis sekali dan dipakai kedua sistem.
- Modul yang tidak dipakai tidak ikut ter-compile, sehingga binary lebih kecil dan tidak ada risiko salah konfigurasi.
- Memisahkan repo kelak: ambil `apps/warehouse-api` dan `packages/go-core`, tanpa memecah kode.

### Negatif / Trade-off

- Tiga `go.mod` dan `go.sum` yang harus dijaga sinkron.
- Build dan CI harus menyertakan `packages/go-core` dan `go.work`.
- Modul tidak lagi dilindungi oleh aturan `internal/` Go terhadap kode di luar `go-core`, sehingga batas dijaga linter dan review.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Versi dependensi berbeda antar module | Pemeriksaan versi di CI, dan `go work sync` dijalankan saat menambah dependensi |
| Logika bisnis bocor ke aplikasi sistem | Rule `go-architecture.md`: aplikasi sistem hanya berisi `cmd/`, konfigurasi, dan daftar modul. Dicek saat review |
| Perubahan di `go-core` merusak sistem lain | CI menjalankan build dan test untuk kedua aplikasi sistem setiap ada perubahan di `packages/go-core` |
| Build Docker gagal karena `go-core` tidak ikut | Konteks build dari root repo, dan Dockerfile menyalin `go.work`, aplikasi sistem, dan `packages/go-core` |

## Tindak Lanjut

- [ ] Perbarui rule `go-architecture.md`, skill Go terkait, dan `AGENTS.md` ke struktur baru
- [ ] Perbarui ADR-0011 (lokasi fondasi bersama dan kepemilikan)
- [ ] Scaffold `go.work`, `packages/go-core` (mulai dari `pkg/`), dan `apps/warehouse-api`
- [ ] Pasang `depguard` dan job CI untuk kedua aplikasi sistem
- [ ] Putuskan nama final `apps/cafe-api` bersama nama aplikasi web Seduhan Jodi

## Kapan Ditinjau Ulang

- Jika repo dipisah per sistem: `packages/go-core` menjadi repo atau module yang dipublikasikan.
- Jika `go-core` perlu dipecah lagi (misalnya `pkg/` dipakai project lain).
- Jika menjaga tiga module terbukti lebih mahal daripada manfaatnya.

## Referensi

- [ADR-0010](./0010-separate-systems-per-management.md), [ADR-0011](./0011-team-split-and-module-ownership.md)
- [Go: Tutorial getting started with multi-module workspaces](https://go.dev/doc/tutorial/workspaces)
- [golangci-lint: depguard](https://golangci-lint.run/usage/linters/#depguard)
