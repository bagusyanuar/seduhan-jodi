# PRD Fitur: Purchase Order

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Inventory |
| **Kode ID** | `WRH-INV-PRC` |
| **PRD global area** | [../../prd.md](../../prd.md) |
| **Status** | Draft |
| **Versi** | 0.2 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Approver (client)** | Owner, manajemen Yuli |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2026-12-25 |
| **Fase rilis** | Fase 1 |
| **Dokumen terkait** | [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 2.3, [Supplier](../supplier/prd.md), [Penerimaan barang](../goods-receipt/prd.md), [Stok dan kartu stok](../stock/prd.md), [Integrasi](../../../../integrations.md) alur 5.2, user stories (menyusul) |

> PRD ini mewarisi aturan lintas fitur dari [PRD Inventory](../../prd.md) dan perilaku modul dari [spek modul `procurement`](../../../../../architecture/modules/procurement.md). Di sini hanya yang spesifik untuk sistem warehouse.

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal, dari jawaban INV5 (semua PO disetujui owner) |
| 0.2 | 2026-12-25 | Tech lead project | Uang muka di PO (INV13) |

---

## 1. Latar Belakang dan Masalah

Pembelian adalah pengeluaran terbesar Yuli. Tanpa PO yang disetujui, pembelian bisa terjadi tanpa sepengetahuan owner, harga tidak terkontrol, dan barang yang datang tidak bisa dicocokkan dengan pesanan. Purchasing juga perlu cara cepat untuk memesan barang yang stoknya menipis.

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| Semua pembelian lewat PO disetujui | Penerimaan barang yang merujuk PO disetujui | 100% (wajib, INV10) |
| Persetujuan cepat | Waktu dari PO diajukan sampai disetujui | Ditetapkan owner |
| Stok tidak kosong | Barang di bawah minimum tanpa PO berjalan | Ditetapkan owner |

## 3. Di Luar Scope (Non-Goals)

- Permintaan pembelian internal (purchase requisition) sebelum PO: belum dibutuhkan, purchasing langsung membuat PO.
- PPN dan diskon di PO: menunggu G10 (pertanyaan 1).
- Pengiriman PO ke supplier lewat email atau WhatsApp dari sistem: fase berikutnya. Fase 1 mengunduh PDF.
- Pembayaran uang muka: dicatat di area Finance. PO hanya menyimpan nominal dan jatuh temponya (INV13).
- PO otomatis tanpa campur tangan purchasing.

## 4. Pengguna dan Persona

| Persona | Kebutuhan utama di fitur ini |
|---|---|
| Purchasing (`PUR`) | Membuat PO cepat dari stok minimum, memantau PO berjalan |
| Owner (`OWN`) | Menyetujui PO dengan informasi harga dan stok yang cukup |
| Staf gudang (`GDG`) | Melihat PO yang akan datang untuk persiapan penerimaan |
| Finance (`FNC`) | Melihat komitmen pembelian |

## 5. Ringkasan Fitur

| Fitur | Deskripsi singkat | Prioritas | Fase |
|---|---|---|---|
| Daftar dan detail PO | Filter status, supplier, periode | Must | 1 |
| Buat dan ubah PO | Supplier, tanggal kirim diharapkan, baris barang | Must | 1 |
| Approval owner | Ajukan, setujui, tolak | Must | 1 |
| Revisi, batal, tutup PO | Sesuai status | Must | 1 |
| PO dari stok minimum | Baris terisi dari barang di bawah minimum | Should | 1 |
| Cetak atau unduh PDF | Dokumen PO untuk supplier | Must | 1 |
| Pemantauan PO | PO terlambat, sisa yang belum diterima | Should | 1 |
| Uang muka | Nominal atau persen dan jatuh tempo, dipotong di tagihan | Must | 1 |

## 6. Alur Pengguna (User Flow)

```mermaid
flowchart TD
    A[Purchasing: buat PO] --> B[Pilih supplier]
    B --> C[Tambah barang: satuan dan harga terakhir terisi otomatis]
    C --> D[Ajukan]
    D --> E[Owner review: total, harga ditandai, stok saat ini]
    E --> F{Keputusan}
    F -- Tolak + catatan --> G[Purchasing ubah dan ajukan ulang] --> D
    F -- Setujui --> H[PO disetujui, riwayat harga tercatat]
    H --> I[Unduh PDF, kirim ke supplier]
    I --> J[Barang datang: penerimaan RCV]
    J --> K{Semua diterima?}
    K -- Ya --> L[PO selesai]
    K -- Sebagian --> M{Supplier masih kirim sisa?}
    M -- Ya --> J
    M -- Tidak --> N[Tutup PO dengan alasan]
```

## 7. Functional Requirements

| ID | Requirement | Prioritas | Catatan |
|---|---|---|---|
| FR-WRH-INV-PRC-001 | Pengguna harus bisa melihat daftar PO dengan filter status, supplier, periode, dan pencarian nomor, dengan pagination dari server. | Must | |
| FR-WRH-INV-PRC-002 | Purchasing harus bisa membuat PO: supplier, tanggal kirim diharapkan, termin (isian awal dari supplier), referensi eksternal (opsional), catatan, dan baris barang. Lokasi tujuan otomatis gudang Yuli. | Must | BR-CORE-PROCUREMENT-011 |
| FR-WRH-INV-PRC-003 | Saat barang ditambahkan, satuan terisi dari mapping supplier (atau satuan beli bawaan barang) dan harga dari harga beli terakhir; keduanya boleh diubah. | Must | BR-CORE-PROCUREMENT-007, 009 |
| FR-WRH-INV-PRC-004 | Baris PO harus menampilkan stok tersedia, stok minimum, dan jumlah di PO lain yang masih berjalan untuk barang itu. | Must | Membantu menentukan jumlah |
| FR-WRH-INV-PRC-005 | Baris yang harganya naik melebihi batas dari harga terakhir harus ditandai, dengan harga terakhir dan persentase kenaikannya. | Must | BR-CORE-PROCUREMENT-010, BR-WRH-INV-SUP-002 |
| FR-WRH-INV-PRC-006 | Sistem harus menghitung nilai baris dan total PO sesuai BR-CORE-PROCUREMENT-012. | Must | |
| FR-WRH-INV-PRC-007 | Purchasing harus bisa menyimpan draft, mengubah, mengajukan, dan membatalkan PO yang belum disetujui. | Must | BR-CORE-PROCUREMENT-016 |
| FR-WRH-INV-PRC-008 | Owner harus bisa menyetujui atau menolak PO yang diajukan; penolakan wajib berisi catatan dan PO kembali bisa diubah pembuatnya. | Must | BR-WRH-INV-PRC-001 |
| FR-WRH-INV-PRC-009 | Halaman persetujuan harus menampilkan total, baris yang harganya ditandai, dan stok tersedia setiap barang. | Must | |
| FR-WRH-INV-PRC-010 | Saat PO disetujui, sistem harus mencatat riwayat harga, membuat mapping barang supplier yang belum ada, dan menerbitkan event. | Must | BR-CORE-PROCUREMENT-007, 008 |
| FR-WRH-INV-PRC-011 | Purchasing harus bisa merevisi PO disetujui yang belum punya penerimaan; PO kembali ke draft dengan nomor revisi baru dan harus disetujui ulang. | Must | BR-CORE-PROCUREMENT-015 |
| FR-WRH-INV-PRC-012 | Owner harus bisa membatalkan PO disetujui yang belum punya penerimaan, dengan alasan. | Must | BR-CORE-PROCUREMENT-016 |
| FR-WRH-INV-PRC-013 | Purchasing harus bisa menutup PO yang diterima sebagian, dengan alasan. | Must | BR-CORE-PROCUREMENT-017 |
| FR-WRH-INV-PRC-014 | Pengguna harus bisa mengunduh PDF PO yang disetujui: data Yuli, supplier, nomor dan revisi, tanggal, baris dengan kode barang supplier, satuan, jumlah, harga, total, termin. | Must | |
| FR-WRH-INV-PRC-015 | Detail PO harus menampilkan per baris: dipesan, diterima, ditolak, sisa, dan daftar penerimaan terkait. | Must | |
| FR-WRH-INV-PRC-016 | Purchasing sebaiknya bisa membuat PO dari daftar barang di bawah minimum: pilih barang, sistem mengelompokkan per supplier utama dan mengisi jumlah kekurangan dalam satuan beli (dibulatkan ke atas). | Should | BR-WRH-INV-PRC-003 |
| FR-WRH-INV-PRC-017 | Daftar PO sebaiknya menandai PO yang melewati tanggal kirim diharapkan dan belum diterima penuh. | Should | |
| FR-WRH-INV-PRC-018 | Owner harus melihat jumlah dan total PO yang menunggu persetujuan di dashboard. | Must | |
| FR-WRH-INV-PRC-019 | Purchasing harus bisa mengisi uang muka PO sebagai nominal atau persen dari total, dengan tanggal jatuh tempo; uang muka ikut disetujui owner bersama PO. | Must | BR-CORE-PROCUREMENT-027 |
| FR-WRH-INV-PRC-020 | Detail PO harus menampilkan uang muka, jumlah yang sudah dipotong di tagihan, dan sisanya. | Must | BR-CORE-PROCUREMENT-029 |
| FR-WRH-INV-PRC-021 | PDF PO harus mencantumkan uang muka dan jatuh temponya bila ada. | Must | |

## 8. Business Rules

Aturan PO mengikuti [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 2.3 (BR-CORE-PROCUREMENT-011 sampai 018), dan aturan area BR-WRH-INV-003, 007, 008, dan 009. Konfigurasi dan aturan khusus sistem warehouse:

| ID | Aturan | Contoh |
|---|---|---|
| BR-WRH-INV-PRC-001 | **Semua PO wajib disetujui owner** sebelum bisa diterima (INV5, konfigurasi BR-CORE-PROCUREMENT-014). Di role bawaan hanya Owner yang memegang `procurement.purchase_order.approve`. PO yang dibuat owner sendiri tetap melalui langkah persetujuan dan tercatat di audit. | |
| BR-WRH-INV-PRC-002 | Barang bonus dari supplier dicatat sebagai baris PO dengan harga Rp0, karena penerimaan tanpa PO tidak diperbolehkan (INV10). | Beli 50 `ktn` susu, bonus 2 `ktn`: dua baris, 50 × Rp216.000 dan 2 × Rp0. |
| BR-WRH-INV-PRC-003 | Jumlah usulan dari stok minimum = (stok minimum − stok tersedia − jumlah di PO berjalan), dikonversi ke satuan beli dan **dibulatkan ke atas**. Jika hasilnya ≤ 0, barang tidak diusulkan. | Minimum 240 `pcs`, tersedia 110, PO berjalan 0: kurang 130 `pcs` = 10,83 `ktn` → 11 `ktn`. |
| BR-WRH-INV-PRC-004 | Usulan nomor dokumen: `PO-YYMM-NNNN`, nomor urut per bulan; revisi ditulis sebagai akhiran `-R1`, `-R2` di PDF. | `PO-2701-0003-R1` |

## 9. Non-Functional Requirements

Mengikuti NFR area dan [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 3.

| ID | Kategori | Requirement |
|---|---|---|
| NFR-WRH-INV-PRC-001 | Kegunaan | Form PO mendukung minimal 100 baris dengan pencarian barang (kode, nama, barcode, kode supplier) tanpa memuat ulang halaman. |
| NFR-WRH-INV-PRC-002 | Konsistensi | Persetujuan dan pembatalan PO memeriksa status terbaru, sehingga PO yang sudah diubah atau dibatalkan di sesi lain tidak bisa disetujui. |

## 10. Role dan Permission

Permission modul `procurement`: [spek modul](../../../../../architecture/modules/procurement.md) bagian 5. Permission role bawaan sistem warehouse (BR-WRH-OFC-ROL-001) untuk fitur ini:

| Aksi | Permission | Staf gudang | Purchasing | Admin penjualan | Finance | Admin | Owner |
|---|---|---|---|---|---|---|---|
| Lihat PO | `procurement.purchase_order.view` | ✅ | ✅ | ❌ | ✅ | ❌ | ✅ |
| Lihat harga di PO | `procurement.purchase_price.view` | ❌ | ✅ | ❌ | ✅ | ❌ | ✅ |
| Buat, ubah, ajukan, revisi, batalkan (belum disetujui), tutup | `procurement.purchase_order.manage` | ❌ | ✅ | ❌ | ❌ | ❌ | ✅ |
| Setujui, tolak, batalkan PO disetujui | `procurement.purchase_order.approve` | ❌ | ❌ | ❌ | ❌ | ❌ | ✅ |

Staf gudang melihat PO tanpa harga, untuk persiapan penerimaan.

## 11. Data dan Integrasi

### 11.1 Entitas Data Utama

Purchase order dan barisnya: [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 4. Berscope company + lokasi tujuan (gudang).

### 11.2 Event yang Diterbitkan dan Dikonsumsi

| Event | Arah | Modul lawan | Keterangan |
|---|---|---|---|
| `procurement.purchase_order_approved` | Terbit | `finance`, notifikasi (menyusul), fase 2: integrasi | Membawa uang muka dan jatuh temponya (BR-CORE-PROCUREMENT-028) |

Stok tersedia, stok minimum, dan barang di bawah minimum dibaca lewat interface baca modul `inventory`.

### 11.3 Integrasi Eksternal

Tidak ada di fase 1.

## 12. Laporan

| Laporan | Isi | Filter | Pengguna |
|---|---|---|---|
| PO berjalan | PO disetujui yang belum selesai, sisa per baris, tanggal kirim diharapkan | Supplier, terlambat | Purchasing, gudang, owner |
| Rekap pembelian | Total PO disetujui per supplier, barang, kategori | Periode | Owner, finance |
| PO menunggu persetujuan | PO diajukan, umur, total | - | Owner |

## 13. Edge Case dan Penanganan Error

| Situasi | Perilaku yang diharapkan |
|---|---|
| Barang yang sama dua kali di satu PO | Boleh jika satuan atau harga berbeda (misalnya baris bonus Rp0); diberi peringatan |
| Supplier dinonaktifkan setelah PO diajukan | PO tetap bisa disetujui dan diproses |
| Barang dinonaktifkan setelah PO disetujui | PO tetap bisa diterima (BR-CORE-INVENTORY-004) |
| Owner menyetujui PO yang baru saja direvisi di sesi lain | Ditolak karena status sudah berubah (NFR-WRH-INV-PRC-002) |
| Revisi PO yang sudah punya penerimaan | Tidak bisa; tutup PO lalu buat PO baru untuk tambahan |
| Jumlah desimal untuk satuan yang tidak boleh desimal | Ditolak (BR-CORE-INVENTORY-012) |
| PO tanpa baris | Tidak bisa diajukan |

## 14. Acceptance Criteria

- [ ] PO tidak bisa diterima sebelum disetujui owner.
- [ ] Satuan dan harga terisi otomatis dari mapping dan harga terakhir.
- [ ] Kenaikan harga di atas batas ditandai untuk purchasing dan owner.
- [ ] Penolakan wajib catatan; PO yang ditolak bisa diubah dan diajukan ulang.
- [ ] Revisi hanya untuk PO tanpa penerimaan dan memerlukan persetujuan ulang.
- [ ] PO tertutup otomatis saat semua baris diterima, dan bisa ditutup manual dengan alasan.
- [ ] Riwayat harga dan mapping baru tercatat saat PO disetujui.
- [ ] PDF PO berisi kode barang supplier dan revisi.

## 15. Dependensi dan Risiko

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | `ITM`, `SUP`, `STK` | Tinggi | `ITM` dan `STK` sudah Draft, `SUP` bersamaan |
| Dependensi | Template PDF butuh identitas usaha Yuli (nama, alamat, logo) | Sedang | Diambil dari pengaturan company (`WRH-OFC-CMP`) |
| Risiko | Owner menjadi bottleneck karena semua PO perlu persetujuannya | Pembelian tertunda | Dashboard persetujuan; batas nilai bisa ditambahkan nanti lewat konfigurasi (pertanyaan 2) |

## 16. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Apakah harga di PO termasuk atau belum termasuk PPN? Apakah ada diskon per baris atau per PO dari supplier? (G10) | Owner, finance | Terbuka | Versi ini tanpa PPN dan diskon |
| 2 | Jika owner sedang tidak ada, apakah ada wakil yang boleh menyetujui PO? | Owner | Terbuka | Bisa diatur lewat permission tanpa perubahan sistem |
| 3 | Bagaimana PO dikirim ke supplier saat ini (WhatsApp, email, telepon)? | Manajemen Yuli | Terbuka | Menentukan prioritas kirim PO dari sistem |
| 4 | Berapa jumlah PO per hari atau per minggu? (INV1) | Manajemen Yuli | Terbuka | |
| 5 | Apakah uang muka dibayar sebelum PO dikirim ke supplier (PO baru berlaku setelah uang muka lunas)? | Manajemen Yuli, finance | Terbuka | Usulan: tidak dikunci sistem; status bayar terlihat dari Finance |

## 17. Lampiran

Tidak ada.
