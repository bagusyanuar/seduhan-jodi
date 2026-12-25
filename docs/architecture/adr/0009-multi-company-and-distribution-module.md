# ADR-0009: Multi-company dalam satu database, dengan modul distribution untuk bisnis distributor

| | |
|---|---|
| **Status** | Superseded oleh ADR-0010 |
| **Tanggal** | 2026-12-25 |
| **Pengambil keputusan** | Tech lead project |
| **Dikonsultasikan ke** | Owner (konfirmasi struktur bisnis) |
| **Menggantikan** | - |
| **Terkait** | ADR-0002, ADR-0008, [Overview produk](../../prd/overview.md) |

---

## Konteks

Draft awal overview menganggap gudang pusat sebagai unit internal Seduhan Jodi (central kitchen). Setelah klarifikasi dengan client, strukturnya ternyata berbeda:

- **Yuli** adalah bisnis distributor yang terpisah dari manajemen Seduhan Jodi, tapi **owner-nya sama**.
- Yuli **membeli lalu menjual kembali** bahan dan perlengkapan, tanpa produksi.
- Yuli menjual ke outlet Seduhan Jodi **dan ke cafe lain** di luar grup. Untuk saat ini penjualannya hanya B2B, tanpa POS atau toko eceran.
- Yuli punya barang yang tidak dipakai Seduhan Jodi, misalnya bahan yang hanya dibeli cafe lain.
- Seduhan Jodi juga membeli dari supplier lain selain Yuli.
- Pembelian Seduhan Jodi dilakukan **di setiap outlet**. Barang dikirim ke dan disimpan di outlet masing-masing. Seduhan Jodi tidak punya gudang sendiri.
- Owner menegaskan data dan pembukuan kedua bisnis **tidak boleh dicampur**, karena manajemennya berbeda.
- Yuli memberi **perlakuan harga khusus** untuk Seduhan Jodi.
- Karyawan kedua bisnis direncanakan memakai **satu HRIS**, dikelola **satu tim HR**.

Owner ingin keduanya dikelola di sistem yang sama dan bisa melihat gambaran gabungan. Manajemen masing-masing bisnis hanya boleh melihat datanya sendiri.

Pertanyaannya: apakah Yuli dan Seduhan Jodi dipisah database-nya, bagaimana master barangnya, dan bagaimana alur jual-beli di antara keduanya dimodelkan.

## Faktor Pertimbangan

1. Data antar bisnis terpisah: manajemen satu bisnis tidak bisa melihat data bisnis lain
2. Owner butuh laporan per bisnis dan gabungan
3. Alur pesanan dari Seduhan Jodi ke Yuli tidak diinput dua kali
4. Katalog, satuan, dan harga tiap bisnis bisa berubah sendiri tanpa saling merusak
5. Yuli melayani customer lain dengan proses yang sama seperti Seduhan Jodi
6. Konsisten dengan ADR-0002 dan ADR-0008 (satu database, schema per modul, event + outbox)
7. Yuli tetap bisa dipisahkan di masa depan jika bisnisnya dijual atau pindah sistem

## Opsi yang Dipertimbangkan

### Opsi 1: Database terpisah per bisnis

Satu database untuk Seduhan Jodi dan satu untuk Yuli, bisa dengan deployment yang sama atau terpisah.

- **Kelebihan:** isolasi fisik penuh. Memisahkan Yuli kelak menjadi mudah.
- **Kekurangan:** pesanan antar bisnis harus lewat integrasi antar sistem. Laporan gabungan owner butuh ETL. Migration, backup, dan monitoring menjadi dua kali. Bertentangan dengan alasan ADR-0008 memilih satu database.

### Opsi 2: Satu database, Yuli sebagai lokasi gudang Seduhan Jodi

Yuli dimodelkan sebagai lokasi stok milik Seduhan Jodi, dan pengiriman ke outlet sebagai transfer stok.

- **Kelebihan:** paling sederhana.
- **Kekurangan:** tidak sesuai kenyataan. Yuli bisnis terpisah dengan pembukuan sendiri, harga jual ber-margin, dan customer lain. Penjualan ke cafe lain tidak punya tempat, dan data Yuli tidak bisa dipisahkan dari Seduhan Jodi.

### Opsi 3: Satu database, multi-company, master barang bersama

Yuli dan Seduhan Jodi menjadi dua company di satu database, dan keduanya memakai satu master barang yang sama.

- **Kelebihan:** tidak perlu mapping barang.
- **Kekurangan:** katalog saling terikat. Perubahan nama, kode, atau satuan di Yuli ikut mengubah resep Seduhan Jodi. Barang khusus Yuli muncul di Seduhan Jodi. Satuan jual Yuli (karton) berbeda dengan satuan stok Seduhan Jodi (ml). Memisahkan Yuli kelak menjadi sulit.

### Opsi 4: Satu database, multi-company, master barang per company dengan mapping

Yuli dan Seduhan Jodi menjadi dua company di satu database. Setiap company punya master barang sendiri. Barang yang dibeli Seduhan Jodi dari Yuli dihubungkan lewat mapping barang supplier, sama seperti dengan supplier lain.

- **Kelebihan:** memenuhi semua faktor pertimbangan. Yuli melayani Seduhan Jodi dengan proses yang sama seperti customer lain, dan alur antar company bisa diotomasi lewat penanda company terkait.
- **Kekurangan:** mapping barang harus dipelihara. Semua query harus disiplin membatasi `company_id`.

## Keputusan

Kami memilih **Opsi 4: satu database, multi-company, master barang per company dengan mapping**.

### Company

- `org.companies` berisi lebih dari satu company: **Seduhan Jodi** (cafe dengan banyak outlet) dan **Yuli** (distributor).
- Setiap data master dan transaksi membawa `company_id`. Data outlet juga membawa `outlet_id` (rule `multi-outlet.md`).
- Role diberikan per company, dan untuk operasional outlet juga per outlet. Owner diberi role di kedua company. Tidak ada akses lintas company secara default.
- Laporan gabungan lintas company adalah query eksplisit yang dijaga permission, hanya untuk role yang diberi akses ke semua company terkait.

### Master barang

- `inventory.items` dimiliki satu company: `UNIQUE (company_id, code)`. Tidak ada master barang bersama.
- Seduhan Jodi mencatat Yuli sebagai supplier biasa di `procurement.suppliers`, dengan `linked_company_id` menunjuk company Yuli.
- Purchase order dan penerimaan barang membawa `location_id` tujuan: outlet pemesan untuk Seduhan Jodi, gudang untuk Yuli. Setiap outlet Seduhan Jodi memesan dan menerima barangnya sendiri.
- `procurement.supplier_items` memetakan barang Seduhan Jodi ke barang supplier: satuan beli, faktor konversi ke satuan dasar (`NUMERIC(14,4)`), dan harga beli terakhir. Untuk supplier yang terhubung, mapping menyimpan `linked_item_id` (ID barang di company Yuli) sebagai referensi ID tanpa foreign key.
- Yuli mencatat Seduhan Jodi sebagai customer biasa, dengan `linked_company_id` menunjuk company Seduhan Jodi. Setiap outlet Seduhan Jodi menjadi alamat kirim customer itu, dan harga khusus untuk Seduhan Jodi diatur lewat daftar harga per customer.

### Lokasi stok

- Stok dicatat per **lokasi** (`inventory.locations`), bukan langsung per outlet. Lokasi dimiliki satu company dan bertipe `outlet` (terhubung ke `outlet_id`) atau `warehouse` (gudang Yuli).
- `inventory.stock_balances` dan `inventory.stock_movements` membawa `company_id` dan `location_id`. Untuk lokasi outlet, `outlet_id` ikut disimpan agar query dan laporan outlet tetap mengikuti rule `multi-outlet.md`.

### Modul baru: `distribution`

Penjualan B2B Yuli tidak cocok di modul `sales`, yang khusus POS dan offline-first. Ditambahkan **modul backend `distribution`** dengan schema `distribution`, yang mencakup customer, sales order, pengiriman barang, invoice penjualan, dan piutang customer.

- Stok Yuli tetap dikelola modul `inventory`, dan pembelian Yuli ke supplier-nya tetap di modul `procurement`. Keduanya dibatasi `company_id`.
- Area produk baru di PRD: **Distribution**, kode area `DST`, folder `docs/prd/distribution/`.

### Alur antar company

```mermaid
sequenceDiagram
    participant SJ as Seduhan Jodi (procurement)
    participant D as Yuli (distribution)
    participant I as Yuli (inventory)
    SJ->>SJ: PO ke supplier Yuli disetujui
    SJ-->>D: event procurement.purchase_order_approved
    D->>D: Sales order dari customer Seduhan Jodi dibuat (status draft)
    D->>D: Yuli konfirmasi, kirim barang, terbitkan invoice
    D-->>I: event distribution.shipment_dispatched (stok Yuli berkurang)
    D-->>SJ: event distribution.shipment_dispatched
    SJ->>SJ: Draft penerimaan barang dibuat dari pengiriman
    SJ->>SJ: Staf outlet cek fisik dan konfirmasi (stok outlet bertambah, hutang ke Yuli)
```

- Event hanya diproses lintas company jika supplier atau customer-nya punya `linked_company_id`. Untuk supplier dan customer biasa, prosesnya manual seperti biasa.
- Hasil event di company lain selalu berupa **draft** yang dikonfirmasi manusia di company itu. Tidak ada company yang langsung mengubah stok atau pembukuan company lain.
- Barang diterjemahkan lewat `supplier_items.linked_item_id`. Barang tanpa mapping membuat draft gagal dibuat dan ditandai untuk dilengkapi, tidak diabaikan diam-diam.

### Pembukuan

- Pembukuan kedua company **tidak dicampur**. Jurnal dan laporan keuangan per company, masing-masing dengan COA sendiri. Penjualan Yuli ke Seduhan Jodi menjadi pendapatan dan piutang di Yuli, dan menjadi pembelian dan hutang di Seduhan Jodi.
- Laporan gabungan owner mengeliminasi transaksi antar company. Detailnya ditetapkan di PRD Finance.

### HRIS

- Satu HRIS (modul `hr`) untuk karyawan kedua company. Setiap karyawan tercatat di satu company (`company_id`), dan payroll dijalankan per company sehingga jurnal beban gaji masuk ke pembukuan company masing-masing.
- Satu tim HR memegang kedua company, dengan role HRIS yang diberikan secara eksplisit di masing-masing company.

## Konsekuensi

### Positif

- Satu database, satu deployment, satu backup. Konsisten dengan ADR-0008.
- Pesanan Seduhan Jodi ke Yuli cukup diinput sekali.
- Yuli melayani cafe lain dan Seduhan Jodi dengan proses yang sama.
- Katalog dan satuan tiap company mandiri.
- Yuli masih bisa dipisahkan kelak: tidak ada foreign key lintas company, dan hubungan antar company hanya lewat `linked_company_id` dan event.

### Negatif / Trade-off

- Scope bertambah: satu modul dan satu area produk baru.
- Mapping barang Seduhan Jodi ke barang Yuli harus dipelihara di Seduhan Jodi.
- Setiap query wajib membatasi `company_id`. Kebocoran data antar company lebih berbahaya daripada antar outlet karena manajemennya berbeda.
- Draft dari event menambah satu langkah konfirmasi, sebagai ganti input ulang.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Query lupa membatasi `company_id`, sehingga data satu bisnis terlihat oleh bisnis lain | Scope company diambil dari konteks autentikasi di repository, bukan dari client. Test integrasi untuk akses lintas company. Pertimbangkan row-level security PostgreSQL |
| Mapping barang tidak lengkap sehingga draft penerimaan gagal | Draft gagal ditandai dan muncul di daftar tugas purchasing. Mapping bisa dibuat dari layar penerimaan |
| Harga di invoice Yuli berbeda dengan harga di PO Seduhan Jodi | Selisih ditampilkan saat konfirmasi penerimaan dan dicatat |
| Laporan gabungan menghitung transaksi antar company dua kali | Eliminasi antar company menjadi business rule di PRD Finance, diuji dengan data contoh |

## Tindak Lanjut

- [ ] Revisi overview, glossary, dan personas untuk dua company dan area Distribution
- [ ] Perbarui rule `multi-outlet.md` (scope company), `AGENTS.md`, dan skill `db-migration` (modul `distribution`)
- [ ] Tambahkan kode area `DST` ke konvensi ID dan skill `new-prd`
- [x] Konfirmasi ke owner: pembukuan Yuli dan Seduhan Jodi dipisah (dijawab 2026-12-25)
- [ ] PRD area Distribution
- [ ] Katalog event lintas company di `docs/architecture/modules-and-events.md`

## Kapan Ditinjau Ulang

- Jika Yuli dijual, dipisah kepemilikannya, atau pindah ke sistem lain (pertimbangkan Opsi 1).
- Jika Yuli mulai berjualan eceran dengan POS (perlu dibahas apakah memakai modul `sales`).
- Jika Yuli mulai memproduksi barang (perlu fitur produksi di `inventory`).
- Jika jumlah company bertambah jauh dan pembatasan per company perlu ditegakkan di level database.

## Referensi

- [ADR-0002](./0002-go-modular-monolith.md), [ADR-0008](./0008-database-and-migration-strategy.md)
- [PostgreSQL: Row Security Policies](https://www.postgresql.org/docs/current/ddl-rowsecurity.html)
