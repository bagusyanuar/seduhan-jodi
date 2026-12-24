# ADR-0002: Backend Go sebagai modular monolith

| | |
|---|---|
| **Status** | Accepted |
| **Tanggal** | 2026-12-24 |
| **Pengambil keputusan** | Tech lead project |
| **Dikonsultasikan ke** | - |
| **Menggantikan** | - |
| **Terkait** | ADR-0001, ADR-0004 |

---

## Konteks

Backend harus melayani lima area bisnis: POS (sales), Catalog, Inventory/Warehouse, Procurement, Finance, dan HRIS. Area-area ini saling terhubung erat:

- Penjualan POS mengurangi stok bahan baku (lewat resep) dan menghasilkan jurnal penjualan.
- Penerimaan barang dari supplier menambah stok dan menghasilkan hutang usaha.
- Payroll menghasilkan jurnal beban gaji.

Tim berukuran kecil dan sudah memiliki konvensi Go yang matang dari project sebelumnya (Fiber v3, GORM, Clean Architecture + DDD per modul).

## Faktor Pertimbangan

1. Konsistensi data antar modul (stok, jurnal, penjualan)
2. Kecepatan pengembangan dengan tim kecil
3. Batas modul jelas supaya kode tetap terawat seiring bertambahnya fitur
4. Kemudahan deploy dan operasional
5. Tetap terbuka untuk dipecah jika kelak dibutuhkan

## Opsi yang Dipertimbangkan

### Opsi 1: Microservice per modul

- **Kelebihan:** deploy dan skala per modul independen, batas sangat tegas.
- **Kekurangan:** transaksi terdistribusi, konsistensi data sulit, overhead operasional (banyak service, network, observability) terlalu besar untuk tim kecil.

### Opsi 2: Monolith tanpa batas modul

- **Kelebihan:** paling cepat di awal.
- **Kekurangan:** cepat menjadi kode yang saling bergantung tanpa aturan, sulit dirawat dan mustahil dipecah.

### Opsi 3: Modular monolith

- **Kelebihan:** satu proses dan satu database dengan batas modul yang dijaga aturan. Transaksi lokal tetap mudah. Bisa dipecah per modul kelak.
- **Kekurangan:** butuh disiplin dan alat bantu untuk menjaga batas modul.

## Keputusan

Kami memilih **Opsi 3: modular monolith** dalam satu module Go, dengan dua binary:

- `apps/api`: REST API untuk backoffice dan endpoint upload PowerSync
- `apps/worker`: pemrosesan event secara asinkron (stok, jurnal, laporan, notifikasi)

Modul awal: `sales`, `catalog`, `inventory`, `procurement`, `finance`, `hr`, `org`. Setiap modul mengikuti pola Clean Architecture + DDD: `domain`, `usecase`, `infrastructure`, `delivery`.

Aturan batas modul:

1. Modul tidak boleh mengakses tabel modul lain secara langsung, termasuk `Preload()` GORM lintas modul. Akses lewat interface repository milik modul lain dengan batch fetching (`GetByIDs`).
2. Tabel setiap modul berada di schema PostgreSQL masing-masing (`sales.*`, `inventory.*`, `finance.*`, dan seterusnya).
3. Efek samping lintas modul memakai **event + outbox pattern**. Contoh: `sales` menerbitkan `OrderPaid` dalam transaksi yang sama dengan penyimpanan order, lalu `worker` meneruskannya ke `inventory` (kurangi stok) dan `finance` (buat jurnal).
4. Batas import dijaga linter (`depguard` atau `go-arch-lint`) di CI.

Stack: Go, Fiber v3, GORM, PostgreSQL, golang-migrate, Zap. Konvensi detail mengikuti rules di `.agents/rules/` (diadaptasi dari project sebelumnya).

## Konsekuensi

### Positif

- Transaksi dalam satu modul tetap atomik dan sederhana.
- Satu binary API untuk di-deploy dan dimonitor.
- Batas modul dan schema terpisah memudahkan memecah modul menjadi service sendiri jika kelak dibutuhkan.
- Proses berat (posting jurnal, perhitungan HPP) tidak memperlambat respons kasir karena dikerjakan worker.

### Negatif / Trade-off

- Efek lintas modul bersifat *eventually consistent*. Contoh: stok dan jurnal diperbarui beberapa detik setelah pembayaran, bukan seketika.
- Butuh infrastruktur outbox dan worker sejak awal.
- Satu modul yang bermasalah (misalnya memory leak) dapat memengaruhi seluruh API.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Batas modul dilanggar seiring waktu | Linter import di CI, rules agent, dan review PR |
| Event gagal diproses sehingga stok atau jurnal tidak sesuai | Outbox dengan retry, idempotensi di consumer, dead-letter, dan laporan rekonsiliasi |
| Urutan event salah | Consumer memproses per agregat secara berurutan dan memakai versi atau timestamp |

## Tindak Lanjut

- [ ] Tulis `architecture/modules-and-events.md`: daftar modul, kepemilikan data, dan katalog event
- [ ] Implementasi outbox dan worker dasar di `platform/`
- [ ] Pasang linter batas modul di CI
- [ ] Port dan sesuaikan rules Go dari project sebelumnya (multi-outlet, UUID v7, outbox)

## Kapan Ditinjau Ulang

- Jika satu modul butuh skala atau siklus rilis yang sangat berbeda dari modul lain.
- Jika tim bertambah besar dan beberapa tim sering bentrok di modul yang sama.

## Referensi

- [Modular Monolith (Kamil Grzybek)](https://www.kamilgrzybek.com/blog/posts/modular-monolith-primer)
- [Transactional Outbox Pattern](https://microservices.io/patterns/data/transactional-outbox.html)
