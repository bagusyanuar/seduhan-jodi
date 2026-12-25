# PRD Fitur: Supplier

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Inventory |
| **Kode ID** | `WRH-INV-SUP` |
| **PRD global area** | [../../prd.md](../../prd.md) |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Approver (client)** | Owner, manajemen Yuli |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2026-12-25 |
| **Fase rilis** | Fase 1 |
| **Dokumen terkait** | [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 2.1–2.2, [Barang dan satuan](../item/prd.md), [Purchase order](../purchase-order/prd.md), user stories (menyusul) |

> PRD ini mewarisi aturan lintas fitur dari [PRD Inventory](../../prd.md) dan perilaku modul dari [spek modul `procurement`](../../../../../architecture/modules/procurement.md). Di sini hanya yang spesifik untuk sistem warehouse.

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal, dari jawaban INV15 (riwayat harga otomatis dari PO) dan mapping barang per supplier |

---

## 1. Latar Belakang dan Masalah

Yuli membeli barang yang sama dari beberapa supplier, dengan kemasan, kode barang, dan harga yang berbeda. Purchasing perlu tahu supplier mana menjual barang apa, dalam kemasan apa, dan berapa harga terakhirnya, supaya PO cepat dibuat dan tidak salah satuan. Owner perlu melihat tren harga beli untuk menjaga margin penjualan ke customer.

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| PO cepat dan benar | Baris PO yang satuan dan harganya terisi otomatis dari mapping | Ditetapkan owner |
| Harga terkendali | Kenaikan harga di atas batas yang terdeteksi sebelum PO disetujui | 100% |

## 3. Di Luar Scope (Non-Goals)

- Daftar harga resmi per supplier dengan tanggal berlaku: belum dibutuhkan, harga berasal dari PO (INV15).
- Penilaian kinerja supplier (ketepatan waktu, tingkat penolakan): bisa ditambahkan dari data penerimaan nanti.
- Hutang dan pembayaran supplier: area Finance.
- Portal supplier atau pengiriman PO otomatis lewat email: belum di fase 1.

## 4. Pengguna dan Persona

| Persona | Kebutuhan utama di fitur ini |
|---|---|
| Purchasing (`PUR`) | Mengelola supplier, mapping barang, melihat riwayat harga |
| Owner (`OWN`) | Melihat tren harga dan supplier utama |
| Staf gudang (`GDG`) | Melihat kode barang supplier saat mencocokkan surat jalan |
| Finance (`FNC`) | Melihat data supplier dan termin pembayaran |

## 5. Ringkasan Fitur

| Fitur | Deskripsi singkat | Prioritas | Fase |
|---|---|---|---|
| Daftar dan detail supplier | Cari, filter status | Must | 1 |
| Kelola supplier | Kode, nama, kontak, alamat, NPWP, termin, catatan | Must | 1 |
| Mapping barang supplier | Kode dan nama di supplier, satuan beli, supplier utama | Must | 1 |
| Riwayat harga beli | Otomatis dari PO disetujui, per barang dan supplier | Must | 1 |
| Perbandingan harga | Harga terakhir semua supplier untuk satu barang | Should | 1 |
| Impor supplier dan mapping | Dari file template untuk data awal | Should | 1 |
| Lookup supplier | Pilihan supplier di PO | Must | 1 |

## 6. Alur Pengguna (User Flow)

```mermaid
flowchart TD
    A[Purchasing: tambah supplier] --> B[Isi data supplier dan termin]
    B --> C[Tambah mapping barang: kode supplier, satuan beli]
    C --> D{Kemasan supplier sudah ada di barang?}
    D -- Belum --> E[Admin tambah satuan barang di ITM] --> C
    D -- Sudah --> F[Simpan]
    F --> G[PO: satuan dan harga terakhir terisi otomatis]
    G --> H[PO disetujui: riwayat harga bertambah]
```

## 7. Functional Requirements

| ID | Requirement | Prioritas | Catatan |
|---|---|---|---|
| FR-WRH-INV-SUP-001 | Pengguna harus bisa melihat daftar supplier dengan pencarian (kode, nama, kontak), filter status, sort, dan pagination dari server. | Must | |
| FR-WRH-INV-SUP-002 | Purchasing harus bisa membuat dan mengubah supplier: kode, nama, nama kontak, telepon, email, alamat, NPWP, termin pembayaran (hari), dan catatan. | Must | BR-CORE-PROCUREMENT-001, 004 |
| FR-WRH-INV-SUP-003 | Purchasing harus bisa menonaktifkan dan mengaktifkan kembali supplier, dan menghapus supplier yang belum pernah dipakai. | Must | BR-CORE-PROCUREMENT-002 |
| FR-WRH-INV-SUP-004 | Purchasing harus bisa menambah, mengubah, dan menonaktifkan mapping barang di halaman supplier maupun di halaman barang: barang, kode dan nama di supplier, satuan beli, supplier utama. | Must | BR-CORE-PROCUREMENT-005 |
| FR-WRH-INV-SUP-005 | Pilihan satuan beli hanya berisi satuan aktif barang itu. Jika kemasan belum ada, form mengarahkan ke penambahan satuan di barang. | Must | BR-CORE-PROCUREMENT-006 |
| FR-WRH-INV-SUP-006 | Satu barang hanya boleh punya satu supplier utama; menandai supplier utama baru melepas yang lama. | Must | |
| FR-WRH-INV-SUP-007 | Halaman supplier harus menampilkan barang yang dimapping beserta harga beli terakhir dan tanggalnya. | Must | BR-CORE-PROCUREMENT-009 |
| FR-WRH-INV-SUP-008 | Pengguna dengan permission harga harus bisa melihat riwayat harga beli satu barang dari satu supplier: tanggal, harga per satuan, nomor PO. | Must | BR-CORE-PROCUREMENT-008 |
| FR-WRH-INV-SUP-009 | Halaman barang sebaiknya menampilkan perbandingan harga terakhir dari semua supplier, dikonversi ke harga per satuan dasar. | Should | |
| FR-WRH-INV-SUP-010 | Purchasing sebaiknya bisa mengimpor supplier dan mapping barang dari file template (semua-atau-tidak, error per baris). | Should | NFR-WRH-INV-007 |
| FR-WRH-INV-SUP-011 | Sistem harus menyediakan lookup supplier aktif (ID, kode, nama, termin). | Must | rule `rbac-lookup.md` |

## 8. Business Rules

Aturan supplier, mapping, dan harga mengikuti [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 2.1–2.2 (BR-CORE-PROCUREMENT-001 sampai 010). Konfigurasi dan aturan khusus sistem warehouse:

| ID | Aturan | Contoh |
|---|---|---|
| BR-WRH-INV-SUP-001 | Sistem warehouse tidak memakai daftar harga resmi; harga beli hanya dari PO (INV15). | |
| BR-WRH-INV-SUP-002 | Usulan: batas kenaikan harga **10%** (konfigurasi BR-CORE-PROCUREMENT-010). | Harga terakhir Rp216.000, PO baru Rp240.000 (naik 11,1%): ditandai di PO. |
| BR-WRH-INV-SUP-003 | Harga per satuan dasar untuk perbandingan = harga per satuan beli ÷ faktor konversi, hanya untuk tampilan (desimal 2 angka). | PT Susu Segar Rp216.000 per `ktn` (12) = Rp18.000,00 per `pcs`. CV Distribusi Rp420.000 per `ktn24` = Rp17.500,00 per `pcs`. |

## 9. Non-Functional Requirements

Mengikuti NFR area dan [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 3. Tidak ada NFR khusus.

## 10. Role dan Permission

Permission modul `procurement`: [spek modul](../../../../../architecture/modules/procurement.md) bagian 5. Permission role bawaan sistem warehouse (BR-WRH-OFC-ROL-001) untuk fitur ini:

| Aksi | Permission | Staf gudang | Purchasing | Admin penjualan | Finance | Admin | Owner |
|---|---|---|---|---|---|---|---|
| Lihat supplier dan mapping | `procurement.supplier.view` | ✅ | ✅ | ❌ | ✅ | ✅ | ✅ |
| Kelola supplier dan mapping | `procurement.supplier.manage` | ❌ | ✅ | ❌ | ❌ | ✅ | ✅ |
| Lihat harga beli dan riwayat | `procurement.purchase_price.view` | ❌ | ✅ | ❌ | ✅ | ❌ | ✅ |
| Lookup supplier | (login) | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |

## 11. Data dan Integrasi

### 11.1 Entitas Data Utama

Supplier, mapping barang supplier, dan riwayat harga: [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 4. Semua berscope company.

### 11.2 Event yang Diterbitkan dan Dikonsumsi

Tidak ada. Riwayat harga ditulis di dalam modul `procurement` saat PO disetujui.

### 11.3 Integrasi Eksternal

Tidak ada di fase 1.

## 12. Laporan

| Laporan | Isi | Filter | Pengguna |
|---|---|---|---|
| Daftar supplier | Data supplier, jumlah barang dimapping, termin | Status | Purchasing, owner |
| Riwayat harga beli | Harga per barang dan supplier dari waktu ke waktu | Barang, supplier, periode | Purchasing, owner |
| Perbandingan harga | Harga terakhir per satuan dasar dari semua supplier per barang | Kategori | Purchasing, owner |

## 13. Edge Case dan Penanganan Error

| Situasi | Perilaku yang diharapkan |
|---|---|
| Kode supplier sudah dipakai (termasuk nonaktif) | Ditolak dengan tautan ke supplier itu |
| Nama supplier sama dengan supplier lain | Boleh, dengan peringatan |
| Mapping barang yang sama ke supplier yang sama | Ditolak |
| Satuan beli mapping dinonaktifkan di barang | Mapping ditandai perlu diperbarui; PO baru memakai satuan beli bawaan barang |
| Barang nonaktif yang punya mapping | Mapping tetap tersimpan, tidak muncul di pilihan PO |
| Menonaktifkan supplier yang punya PO berjalan | Boleh; PO berjalan tetap diproses (BR-CORE-PROCUREMENT-002) |

## 14. Acceptance Criteria

- [ ] Supplier bisa dibuat, diubah, dinonaktifkan; kode duplikat ditolak.
- [ ] Mapping barang hanya bisa memilih satuan aktif barang itu.
- [ ] Satu barang hanya punya satu supplier utama.
- [ ] Riwayat harga bertambah otomatis saat PO disetujui, dan harga terakhir tampil di supplier dan barang.
- [ ] Harga beli tersembunyi untuk pengguna tanpa `procurement.purchase_price.view`.

## 15. Dependensi dan Risiko

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | `ITM` (barang dan satuan) | Tinggi | Sudah Draft |
| Risiko | Kemasan supplier didaftarkan sebagai satuan barang dengan faktor salah | Stok salah saat diterima | Kalimat konversi di form satuan (FR-WRH-INV-ITM-005) |

## 16. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Berapa jumlah supplier Yuli, dan apakah datanya sudah ada di Excel? (INV1, INV14) | Manajemen Yuli | Terbuka | |
| 2 | Apakah batas kenaikan harga 10% sesuai? | Owner | Terbuka | |
| 3 | Apakah perlu menyimpan rekening bank supplier untuk pembayaran? | Finance Yuli | Terbuka | Dibahas bersama area Finance |

## 17. Lampiran

Tidak ada.
