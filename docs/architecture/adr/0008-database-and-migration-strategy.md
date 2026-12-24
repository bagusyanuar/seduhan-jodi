# ADR-0008: Strategi database dan migration (satu PostgreSQL, schema dan migration per modul)

| | |
|---|---|
| **Status** | Accepted |
| **Tanggal** | 2026-12-24 |
| **Pengambil keputusan** | Tech lead project |
| **Dikonsultasikan ke** | - |
| **Menggantikan** | - |
| **Terkait** | ADR-0002, ADR-0004 |

---

## Konteks

Sistem mencakup POS, backoffice, warehouse, HRIS, dan finance. Pekerjaan akan dibagi per aplikasi ke lebih dari satu developer, dan setiap developer bekerja fullstack. Artinya beberapa orang akan menambah tabel dan migration di backend Go secara paralel.

Ada dua kekhawatiran:

1. Apakah satu database untuk semua aplikasi akan terlalu besar, sehingga lebih baik memakai database terpisah per aplikasi?
2. Migration berurutan (`000014_...`) mudah bentrok saat beberapa orang bekerja di branch berbeda.

ADR-0002 sudah menetapkan satu database dengan schema per modul. ADR ini merinci strategi database dan migration-nya.

## Faktor Pertimbangan

1. Konsistensi data antar modul (penjualan → stok → jurnal, payroll → jurnal)
2. Laporan lintas modul (HPP, laba rugi per outlet)
3. PowerSync membaca dari satu sumber Postgres
4. Developer bisa menambah migration secara paralel tanpa bentrok
5. Beban operasional (backup, monitoring, koneksi)
6. Data sensitif (HR, payroll, keuangan) bisa dibatasi aksesnya

## Opsi yang Dipertimbangkan

### Opsi 1: Database terpisah per aplikasi (POS + backoffice, warehouse, HRIS, finance)

- **Kelebihan:** isolasi fisik; migration tiap database mandiri.
- **Kekurangan:** transaksi dan konsistensi lintas database sulit, laporan tidak bisa JOIN, data master (outlet, user, karyawan, item) harus disinkronkan antar database, PowerSync butuh banyak sumber, operasional berlipat. Pembagian aplikasi juga tidak sama dengan kepemilikan data, karena backoffice menyentuh hampir semua modul.

### Opsi 2: Satu database, satu urutan migration untuk semua modul

- **Kelebihan:** sederhana.
- **Kekurangan:** nomor migration bentrok antar developer, dan kegagalan di satu modul menghentikan semuanya.

### Opsi 3: Satu database, schema per modul, folder dan tabel versi migration per modul

- **Kelebihan:** semua kelebihan satu database, ditambah kemandirian migration per modul.
- **Kekurangan:** runner migration perlu mengatur urutan modul.

## Keputusan

Kami memilih **Opsi 3**.

### Database

- **Satu instance PostgreSQL, satu database** (`seduhan_jodi`), dengan **satu schema per modul backend**: `org`, `catalog`, `sales`, `inventory`, `procurement`, `finance`, `hr`.
- Foreign key hanya boleh di dalam schema yang sama atau ke schema `org`. Tidak ada foreign key ke schema modul lain.
- `wal_level=logical` aktif untuk PowerSync, dengan role replikasi khusus dan publication untuk tabel yang di-sync.
- Data sensitif dibatasi dengan **role Postgres per schema**. Contohnya, akses ke tabel payroll hanya melalui role yang dipakai proses yang membutuhkannya.

### Migration

- Memakai **golang-migrate**, dengan **satu folder migration per modul** (`migrations/<modul>/`).
- Setiap modul punya **tabel versi sendiri** di schema `public`: `schema_migrations_<modul>` (parameter `x-migrations-table`). Tabel versi ditaruh di `public` karena golang-migrate membuatnya sebelum migration pertama, yaitu sebelum schema modul ada.
- Migration pertama setiap modul membuat schema-nya (`CREATE SCHEMA IF NOT EXISTS ...`).
- Nama file memakai **timestamp UTC** (`20261224103000_create_orders`), bukan nomor urut.
- Runner `cmd/migrate` menjalankan modul secara berurutan: `org` lebih dulu, lalu modul lain. Status dirty dicatat per modul.
- Folder migration setiap modul dimiliki pemilik modulnya (CODEOWNERS).

### Skala

- Ukuran database ditentukan oleh volume transaksi, bukan jumlah modul. Perkiraan awal puluhan juta baris dan sekitar 10–30 GB per tahun untuk jaringan sekitar 10 outlet, yang masih kecil untuk PostgreSQL.
- Tabel bervolume tinggi (order, operasi order, pembayaran, pergerakan stok, baris jurnal, absensi) dirancang agar bisa dipartisi per bulan.
- Jika laporan membebani transaksi, tambahkan **read replica** untuk laporan. Database utama tetap satu.

### Infrastruktur

- **Development dan staging:** satu container PostgreSQL (Docker), versi dikunci, volume persisten.
- **Production:** utamakan **managed PostgreSQL** yang mendukung logical replication, karena backup dengan point-in-time recovery dan pemeliharaannya sudah ditangani. Jika self-host dengan Docker: volume persisten, backup terjadwal ke luar server (WAL backup dengan point-in-time recovery), dan monitoring sejak hari pertama.
- **PowerSync self-hosted** memakai storage bucket yang terpisah dari database utama.

## Konsekuensi

### Positif

- Transaksi dan laporan lintas modul tetap sederhana.
- PowerSync cukup membaca satu sumber.
- Developer menambah migration di modulnya masing-masing tanpa bentrok nomor atau urutan.
- Satu database untuk di-backup, dimonitor, dan diamankan.
- Karena tidak ada foreign key lintas schema dan komunikasi antar modul lewat event, satu schema masih bisa dipindah ke database sendiri di masa depan.

### Negatif / Trade-off

- Runner migration harus dipelihara (daftar dan urutan modul).
- Tidak ada isolasi fisik antar modul. Pembatasan akses mengandalkan role Postgres dan disiplin kode.
- Partisi tabel harus diputuskan sejak tabel dibuat.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Foreign key lintas schema ditambahkan dan merusak independensi urutan migration | Aturan di `db-migration` dan review PR. Pertimbangkan pengecekan otomatis di CI |
| Migration satu modul gagal di production | Status dirty per modul, migration diuji di staging, dan `.down.sql` wajib ada |
| Kehilangan data karena backup tidak berjalan | Backup otomatis dengan point-in-time recovery, dan uji restore berkala |
| Beban laporan mengganggu kasir | Read replica untuk laporan, index diawali `outlet_id`, dan partisi |

## Tindak Lanjut

- [ ] Implementasi runner `cmd/migrate` dan target Makefile per modul
- [ ] Tetapkan role database per schema dan hak aksesnya
- [ ] Pilih managed PostgreSQL atau self-host untuk production, termasuk strategi backup
- [ ] Tentukan tabel yang dipartisi sejak awal

## Kapan Ditinjau Ulang

- Jika ada regulasi yang mewajibkan data HR atau payroll terisolasi secara fisik.
- Jika satu modul butuh skala atau ketersediaan yang sangat berbeda dari modul lain.
- Jika laporan analitik tetap membebani walaupun sudah memakai read replica (pertimbangkan data warehouse terpisah).

## Referensi

- [PostgreSQL: Schemas](https://www.postgresql.org/docs/current/ddl-schemas.html)
- [golang-migrate: PostgreSQL driver](https://github.com/golang-migrate/migrate/tree/master/database/postgres)
- [PowerSync: PostgreSQL source database setup](https://docs.powersync.com/installation/database-setup)
