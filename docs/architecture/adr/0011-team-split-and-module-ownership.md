# ADR-0011: Pembagian tim per sistem, fondasi bersama lebih dulu, dan kepemilikan modul

| | |
|---|---|
| **Status** | Accepted, pemegang modul `org` dan definisi selesai fase 0 digantikan oleh ADR-0014; nama `backoffice-core` digantikan oleh ADR-0015 |
| **Tanggal** | 2026-12-25 |
| **Pengambil keputusan** | Tech lead project |
| **Dikonsultasikan ke** | Tim developer |
| **Menggantikan** | - |
| **Terkait** | ADR-0001, ADR-0002, ADR-0008, ADR-0010, ADR-0012 |

---

## Konteks

ADR-0010 memisahkan sistem Yuli dan sistem Seduhan Jodi dalam satu monorepo. ADR-0012 menetapkan struktur backend-nya: aplikasi backend tipis per sistem (`apps/warehouse-api`, `apps/cafe-api`) dengan modul dan fondasi bersama di Go module `packages/go-core`. Pekerjaan dibagi ke developer fullstack:

- Satu developer memegang **sistem Yuli** (warehouse), yang dikerjakan lebih dulu.
- Satu developer memegang **sistem Seduhan Jodi** (cafe).

Kedua sistem memakai banyak bagian yang sama di `packages/go-core`: utilitas teknis (`pkg/`), infrastruktur (`platform/`: database, outbox, eventbus, middleware, config loader), modul `org` (auth, user, role, company, lokasi), dan modul bisnis yang dipakai keduanya (`inventory`, `procurement`, nanti `finance`).

Kalau masing-masing developer langsung mengerjakan fitur, ada risiko:

1. Dua versi untuk hal yang sama (format response, error, pagination, auth).
2. Konflik di file bersama, dan saling menunggu.
3. Perubahan modul bersama merusak sistem lain tanpa disadari.

Tim sudah punya implementasi `pkg/` dari project sebelumnya (flex-be) yang bisa menjadi titik awal.

## Faktor Pertimbangan

1. Kedua developer bisa bekerja paralel setelah fondasi siap
2. Satu versi untuk setiap komponen bersama
3. Setiap bagian kode punya pemilik yang jelas
4. Perubahan modul bersama selalu direview
5. Memakai ulang yang sudah dikuasai tim

## Opsi yang Dipertimbangkan

### Opsi 1: Langsung paralel, fondasi dibuat sambil jalan

- **Kelebihan:** fitur terlihat lebih cepat.
- **Kekurangan:** komponen bersama dibuat dua kali atau saling tunggu, dan konvensi baru disepakati setelah kode berbeda arah.

### Opsi 2: Satu orang membuat seluruh fondasi, yang lain menunggu

- **Kelebihan:** konsisten.
- **Kekurangan:** satu developer menganggur, dan fondasi hanya dipahami satu orang.

### Opsi 3: Fondasi dikerjakan bersama lebih dulu (fase 0), lalu paralel dengan kepemilikan modul yang jelas

- **Kelebihan:** konvensi dibakukan sekali, kedua developer memahami fondasi, dan kerja paralel sesudahnya minim konflik.
- **Kekurangan:** fitur baru dimulai setelah fase 0 selesai.

## Keputusan

Kami memilih **Opsi 3**.

### Fase 0: fondasi bersama

Dikerjakan sebelum fitur, dengan port dari flex-be sebagai titik awal. Isi standar dan perubahan wajib saat port ada di rule `go-architecture.md` bagian 4.

| Bagian | Pemegang |
|---|---|
| `go.work`, `packages/go-core/go.mod`, `packages/go-core/pkg/*` (port dari flex-be dengan perbaikan wajib, plus `quantity` dan `idgen`) | Developer sistem Yuli |
| `packages/go-core/platform/` (database dan transaksi, outbox, eventbus, audit, docnumber) | Developer sistem Yuli |
| `packages/go-core/modules/org` (auth dengan `user_identities` siap SSO, user, role, permission, company, lokasi), `platform/middleware` | Developer sistem Seduhan Jodi |
| `platform` config loader, server dan worker helper, pola `cmd/` dan `internal/bootstrap/modules.go` di aplikasi sistem | Berdua |
| `apps/warehouse-api` (kerangka) | Developer sistem Yuli |
| `apps/cafe-api` (kerangka) | Developer sistem Seduhan Jodi |
| Monorepo tooling (pnpm, Turborepo, `go.mod`, `api-spec/common.yaml`), `packages/ui`, `packages/backoffice-core` | Berdua |

Setiap bagian direview oleh developer lainnya. Fase 0 selesai ketika kedua aplikasi sistem bisa login, menjalankan migration modul `org` ke database masing-masing, dan memanggil satu endpoint contoh dengan response, error, dan pagination standar.

### Setelah fase 0: kepemilikan

| Bagian | Pemilik | Aturan perubahan |
|---|---|---|
| `go.work`, `packages/go-core/pkg`, `packages/go-core/platform`, `packages/go-core/modules/org`, `api-spec/common.yaml`, `packages/ui`, `packages/backoffice-core` | **Bersama** | PR wajib direview developer lainnya |
| `apps/warehouse-api`, modul `inventory`, `procurement`, `distribution` beserta migration dan `api-spec` modulnya, `apps/warehouse` | Developer sistem Yuli | Developer Seduhan Jodi berkontribusi lewat PR yang direview pemilik (misalnya resep dan pemakaian stok dari POS di `inventory`) |
| `apps/cafe-api`, modul `catalog`, `sales`, `hr` beserta migration dan `api-spec` modulnya, backoffice Seduhan Jodi, `pos`, `kds`, `ess`, `packages/dart/*` | Developer sistem Seduhan Jodi | Developer Yuli berkontribusi lewat PR yang direview pemilik |
| Modul `finance` | **Diputuskan belakangan** | Sampai diputuskan, perubahan direview keduanya |
| `packages/domain/<modul>` | Pemilik modul backend terkait | Dibuat saat aplikasi kedua membutuhkan logika yang sama |

- Kepemilikan dituangkan ke file `CODEOWNERS`, supaya GitHub otomatis meminta review pemilik.
- Perubahan di `packages/go-core` harus lolos build dan test untuk **kedua** aplikasi sistem (ADR-0012).
- Registrasi modul lewat `module.go` dan migration per modul (ADR-0008, ADR-0012) menjaga konflik tetap kecil.

## Konsekuensi

### Positif

- Konvensi response, error, pagination, auth, event, dan migration dibakukan sekali.
- Kedua developer memahami fondasi, sehingga tidak ada satu orang yang menjadi titik lemah.
- Setiap folder punya pemilik dan reviewer yang jelas.

### Negatif / Trade-off

- Fitur Yuli baru mulai setelah fase 0 selesai.
- Perubahan di bagian bersama selalu butuh review orang lain, sehingga sedikit lebih lambat.
- Modul `inventory` dan `procurement` dipakai kedua sistem tapi dimiliki satu orang, sehingga kebutuhan Seduhan Jodi bergantung pada review developer Yuli.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Fase 0 berlarut-larut | Definisi selesai yang konkret (login, migration `org`, satu endpoint contoh), dan fitur yang tidak memblokir boleh mulai di branch terpisah |
| Port dari flex-be membawa celah yang sudah diketahui | Perubahan wajib dicatat di rule `go-architecture.md` bagian 4 dan dicek saat review |
| Pemilik modul menjadi bottleneck review | Batas waktu review disepakati tim, dan perubahan kecil boleh direview siapa pun yang paham modulnya |
| Kepemilikan `finance` terlambat diputuskan | Diputuskan sebelum fitur `SIN` (tagihan supplier) di sistem Yuli dikerjakan |

## Tindak Lanjut

- [ ] Buat file `CODEOWNERS` setelah username GitHub tim dipastikan
- [ ] Putuskan pemilik modul `finance`
- [ ] Buat skill `go-pkg-utils` setelah `pkg/` ada
- [ ] Siapkan job CI yang menjalankan build dan test untuk kedua aplikasi sistem

## Kapan Ditinjau Ulang

- Jika jumlah developer bertambah, misalnya satu orang khusus Flutter atau khusus finance.
- Jika repo dipisah per sistem (ADR-0010).
- Jika review lintas tim terus menjadi bottleneck.

## Referensi

- [ADR-0010](./0010-separate-systems-per-management.md)
- Rule `go-architecture.md` bagian 4
- [GitHub: About code owners](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-code-owners)
