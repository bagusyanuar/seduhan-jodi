# Spek Modul Bersama: `inventory` (Barang, Satuan, Stok)

| | |
|---|---|
| **Modul** | `packages/go-core/modules/inventory` |
| **Kode ID** | `CORE-INVENTORY` |
| **Dipakai oleh** | Sistem warehouse (`apps/warehouse-api`) dan sistem cafe (`apps/cafe-api`) |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik** | Bersama (ADR-0011): ditulis developer sistem warehouse, direview developer sistem cafe |
| **Terakhir diperbarui** | 2026-12-25 |
| **Dokumen terkait** | [ADR-0008](../adr/0008-database-and-migration-strategy.md), [ADR-0010](../adr/0010-separate-systems-per-management.md), [ADR-0013](../adr/0013-docs-per-system.md), rule `money-precision.md`, rule `multi-outlet.md`, [Glossary bagian 7](../../prd/glossary.md#7-inventory-stok-dan-resep), PRD fitur [Barang dan satuan (warehouse)](../../prd/warehouse/inventory/features/item/prd.md) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal: barang, kategori, satuan, konversi, barcode, pelacakan kadaluarsa, stok minimum. Aturan stok dan mutasi menyusul bersama PRD fitur `STK` |

---

## 1. Tujuan Dokumen

Spek ini berisi **perilaku modul `inventory` yang sama di kedua sistem**. Kodenya satu, jadi aturannya ditulis sekali di sini (ADR-0013).

- PRD inventory setiap sistem berisi kebutuhan pengguna sistem itu dan **merujuk** aturan di sini.
- Kebutuhan yang hanya dipakai satu sistem (misalnya resep dan pemakaian resep di sistem cafe) **tidak** ditulis di sini, melainkan di PRD sistem itu.
- Jika satu sistem butuh perilaku berbeda, aturannya menjadi **opsi konfigurasi** atau **atribut data** di spek ini. Kode tidak boleh bercabang berdasarkan nama sistem atau company.
- Perubahan spek ini lewat PR yang direview pemilik kedua sistem.

Setiap sistem punya **master barang sendiri** di databasenya (ADR-0010). Tidak ada master barang bersama.

Versi ini mencakup bagian barang dan satuan. Bagian stok, mutasi, opname, dan penyesuaian ditambahkan saat PRD fitur `STK`, `OPN`, dan `ADJ` ditulis.

## 2. Business Rules

### 2.1 Barang

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-001 | Barang milik satu company. **Kode barang** unik di dalam company, dibandingkan tanpa membedakan huruf besar-kecil dan tanpa spasi di awal atau akhir, termasuk terhadap barang nonaktif. | `KPI-001` = ` kpi-001 ` |
| BR-CORE-INVENTORY-002 | Setiap barang punya **tipe barang**: `raw` (bahan baku), `semi_finished` (setengah jadi), `merchandise` (barang dagang), `supply` (perlengkapan). Tipe yang boleh dipilih di satu sistem adalah konfigurasi sistem itu. | Sistem warehouse hanya mengizinkan `merchandise` (Yuli tidak mengolah barang). |
| BR-CORE-INVENTORY-003 | Barang yang sudah dipakai di dokumen atau punya mutasi stok **tidak bisa dihapus**, hanya dinonaktifkan. Barang yang belum pernah dipakai boleh dihapus. | |
| BR-CORE-INVENTORY-004 | Barang nonaktif tidak muncul di lookup dan tidak bisa dipakai di dokumen baru. Dokumen yang sudah ada tetap bisa diproses sampai selesai. | PO yang sudah disetujui tetap bisa diterima walaupun barangnya dinonaktifkan. |
| BR-CORE-INVENTORY-005 | Barang yang masih punya stok di lokasi mana pun tidak bisa dinonaktifkan. Stok harus dikeluarkan atau disesuaikan menjadi nol lebih dulu. | |

### 2.2 Kategori

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-006 | Kategori barang berupa daftar **satu level** (tanpa subkategori), milik satu company, dengan nama unik di dalam company. | Kopi, Susu, Sirup, Kemasan |
| BR-CORE-INVENTORY-007 | Satu barang punya paling banyak satu kategori. Kategori yang masih dipakai barang aktif tidak bisa dinonaktifkan. | |

### 2.3 Satuan dan konversi

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-008 | **Satuan** (UoM) adalah daftar milik company dengan kode unik, misalnya `gr`, `ml`, `pcs`, `ktn`. Setiap satuan punya penanda **boleh desimal**. | `kg` boleh desimal; `pcs` dan `ktn` tidak. |
| BR-CORE-INVENTORY-009 | Setiap barang punya tepat satu **satuan dasar**. Stok, mutasi, dan resep disimpan dalam satuan dasar. | Satuan dasar susu UHT = `pcs` (kotak 1 liter). |
| BR-CORE-INVENTORY-010 | Barang boleh punya **satuan tambahan**, masing-masing dengan **faktor konversi** ke satuan dasar: jumlah satuan dasar dalam 1 satuan tambahan. Faktor lebih dari 0, desimal 4 angka (`NUMERIC(14,4)`). Satuan dasar selalu berfaktor 1. Satu satuan hanya muncul sekali per barang. | Susu UHT: `ktn` faktor 12. Gula: satuan dasar `gr`, `sak` faktor 50.000. |
| BR-CORE-INVENTORY-011 | Konversi ke satuan dasar: `jumlah dasar = jumlah × faktor`. Konversi antar dua satuan tambahan selalu lewat satuan dasar. Hasil dibulatkan ke 4 angka desimal (half up). | Kirim 3 `ktn` + 5 `pcs` susu UHT = 3 × 12 + 5 × 1 = 41 `pcs`. Gula 0,5 `sak` = 0,5 × 50.000 = 25.000 `gr`. |
| BR-CORE-INVENTORY-012 | Jumlah dalam satuan yang tidak boleh desimal harus bilangan bulat, di semua dokumen. | 2,5 `ktn` ditolak. 2,5 `kg` diterima. |
| BR-CORE-INVENTORY-013 | Satuan dasar barang **tidak bisa diubah** setelah barang dipakai di dokumen atau punya mutasi. | |
| BR-CORE-INVENTORY-014 | Faktor konversi satuan tambahan **tidak bisa diubah** setelah satuan itu dipakai di dokumen barang tersebut. Jika isi kemasan berubah, tambahkan satuan baru dan nonaktifkan yang lama. Satuan tambahan yang belum dipakai boleh diubah atau dihapus. | Supplier mengganti karton isi 12 menjadi isi 24: tambah satuan `ktn24` faktor 24, nonaktifkan `ktn`. Dokumen lama tetap terbaca isi 12. |
| BR-CORE-INVENTORY-015 | Barang bisa menandai satu **satuan beli bawaan** dan satu **satuan jual bawaan** dari satuannya (dasar atau tambahan). Keduanya hanya isian awal di dokumen dan boleh diganti pengguna. Satuan beli per supplier diatur di modul `procurement`. | Susu UHT: beli bawaan `ktn`, jual bawaan `pcs`. |
| BR-CORE-INVENTORY-016 | Satuan dari daftar company yang masih dipakai barang aktif tidak bisa dinonaktifkan. | |

### 2.4 Barcode

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-017 | Barang boleh punya beberapa **barcode**, masing-masing terikat ke satu satuan barang itu. Barcode unik di dalam company. | Barcode kotak susu → `pcs`; barcode karton → `ktn`. |
| BR-CORE-INVENTORY-018 | Barcode hanya disimpan sebagai teks (angka atau huruf, tanpa validasi format tertentu). Pemindaian dengan scanner atau kamera bukan bagian spek ini. | |

### 2.5 Kadaluarsa dan batch

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-019 | Setiap barang punya penanda **lacak kadaluarsa** (bawaan: tidak). Jika aktif, setiap stok masuk barang itu wajib mencatat **nomor batch** dan **tanggal kadaluarsa**, dan stok disimpan per batch. Aturan stok per batch dan pengeluaran FEFO (kadaluarsa terdekat keluar lebih dulu) ditulis bersama fitur stok. | Susu UHT dilacak; gula pasir tidak. |
| BR-CORE-INVENTORY-020 | Penanda lacak kadaluarsa hanya bisa diubah saat stok barang itu nol di semua lokasi. | |

### 2.6 Stok minimum

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-021 | **Stok minimum** diatur per barang per lokasi, dalam satuan dasar, boleh kosong (tanpa peringatan). Peringatan muncul saat saldo stok di lokasi itu **di bawah** stok minimum. | Stok minimum susu UHT di gudang = 120 `pcs`. Saldo 119 memicu peringatan, saldo 120 tidak. |

## 3. Non-Functional Requirements

| ID | Kategori | Requirement |
|---|---|---|
| NFR-CORE-INVENTORY-001 | Presisi | Jumlah dan faktor konversi memakai `decimal.Decimal` di Go, `NUMERIC(14,4)` di PostgreSQL, dan string desimal di API (rule `money-precision.md`). Tidak ada `float` untuk jumlah. |
| NFR-CORE-INVENTORY-002 | Audit | Pembuatan dan perubahan barang (nilai sebelum dan sesudah), perubahan satuan dan faktor konversi, perubahan penanda lacak kadaluarsa, serta penonaktifan dan pengaktifan kembali barang, kategori, dan satuan tercatat dengan pelaku dan waktu. |
| NFR-CORE-INVENTORY-003 | Scope | Semua query barang, kategori, satuan, dan barcode difilter `company_id` dari sesi login. Pengaturan per lokasi juga difilter lokasi yang boleh diakses pengguna (rule `multi-outlet.md`). |
| NFR-CORE-INVENTORY-004 | Lookup | Lookup barang (`GET /items/lookup`) hanya berisi barang aktif dengan ID, kode, nama, satuan dasar, dan satuannya, dengan pencarian kode, nama, atau barcode dari server (rule `rbac-lookup.md`). |
| NFR-CORE-INVENTORY-005 | Batas modul | Modul lain merujuk barang dan satuan hanya lewat ID dan lookup atau interface modul `inventory`, tanpa join langsung ke tabelnya (rule `go-architecture.md`). |

## 4. Data

| Entitas | Atribut kunci | Keterangan |
|---|---|---|
| Satuan (`inventory.uoms`) | `id`, `company_id`, `code`, `name`, `allows_decimal`, `status` | Kode unik per company |
| Kategori (`inventory.item_categories`) | `id`, `company_id`, `name`, `status` | Nama unik per company |
| Barang (`inventory.items`) | `id`, `company_id`, `code`, `name`, `item_type`, `category_id`, `base_uom_id`, `default_purchase_uom_id`, `default_sales_uom_id`, `track_expiry`, `description`, `status`, `created_by`, `updated_by` | Unik per (`company_id`, kode tanpa beda huruf besar-kecil) |
| Satuan barang (`inventory.item_uoms`) | `id`, `item_id`, `uom_id`, `conversion_factor` (`NUMERIC(14,4)`), `status` | Baris satuan dasar berfaktor 1. Unik per (`item_id`, `uom_id`) |
| Barcode (`inventory.item_barcodes`) | `id`, `company_id`, `item_id`, `item_uom_id`, `code` | Unik per (`company_id`, `code`) |
| Pengaturan barang per lokasi (`inventory.item_location_settings`) | `item_id`, `location_id`, `company_id`, `min_stock` (`NUMERIC(14,4)`, satuan dasar) | `location_id` merujuk `org.locations` |

## 5. Permission Modul `inventory` (bagian barang)

| Kode | Label |
|---|---|
| `inventory.item.view` | Lihat barang |
| `inventory.item.manage` | Kelola barang (buat, ubah, satuan, barcode, nonaktifkan, aktifkan kembali, hapus yang belum dipakai) |
| `inventory.item.import` | Impor barang dari file |
| `inventory.item_category.manage` | Kelola kategori barang |
| `inventory.uom.manage` | Kelola daftar satuan |
| `inventory.min_stock.manage` | Atur stok minimum per lokasi |

## 6. Event

Belum ada event dari bagian barang di versi ini. Modul lain membaca barang lewat lookup dan interface modul. Event stok ditambahkan bersama fitur stok.

## 7. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Apakah penanda lacak kadaluarsa perlu bisa diaktifkan untuk barang yang masih punya stok (stok lama dianggap satu batch tanpa tanggal)? | Kedua pemilik sistem | Terbuka | Usulan: tidak, sesuai BR-CORE-INVENTORY-020 |
| 2 | Apakah sistem cafe butuh kategori bertingkat? Jika ya, BR-CORE-INVENTORY-006 diubah menjadi opsi konfigurasi. | Developer sistem cafe | Terbuka | |
