# PRD Fitur: Tagihan Supplier

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Inventory |
| **Kode ID** | `WRH-INV-SIN` |
| **PRD global area** | [../../prd.md](../../prd.md) |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Approver (client)** | Owner, manajemen Yuli, finance Yuli |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2026-12-25 |
| **Fase rilis** | Fase 1, bersama area Finance warehouse |
| **Dokumen terkait** | [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 2.5–2.6, [spek modul `inventory`](../../../../../architecture/modules/inventory.md) BR-CORE-INVENTORY-058, [Purchase order](../purchase-order/prd.md), [Penerimaan barang](../goods-receipt/prd.md), [Retur pembelian](../purchase-return/prd.md), [Integrasi](../../../../integrations.md) alur 5.2, user stories (menyusul) |

> PRD ini mewarisi aturan lintas fitur dari [PRD Inventory](../../prd.md) dan perilaku modul dari [spek modul `procurement`](../../../../../architecture/modules/procurement.md). Di sini hanya yang spesifik untuk sistem warehouse.

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal, dari jawaban INV12 (purchasing, pencocokan tiga arah) dan INV13 (uang muka dan pembayaran bertahap, pembayaran dicatat di Finance) |

---

## 1. Latar Belakang dan Masalah

Supplier mengirim faktur setelah barang dikirim. Faktur bisa salah: menagih barang yang tidak diterima, harga berbeda dari yang disepakati, atau lupa memotong uang muka. Tanpa pencocokan, Yuli bisa membayar lebih. Beberapa supplier juga meminta uang muka di depan dan pembayaran dalam beberapa termin, sehingga hutang perlu dicatat lengkap dengan jadwalnya.

Fitur ini mencatat dan memeriksa tagihan. Pembayaran dan saldo hutang dicatat di area Finance.

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| Tidak membayar barang yang tidak diterima | Tagihan yang jumlahnya melebihi penerimaan | 0 (ditolak sistem) |
| Selisih harga terkendali | Tagihan dengan selisih harga yang diposting tanpa approval owner | 0 |
| Hutang tercatat tepat waktu | Selisih hari antara tanggal faktur dan posting | Ditetapkan owner |

## 3. Di Luar Scope (Non-Goals)

- **Pembayaran ke supplier, saldo hutang, dan umur hutang**: area Finance warehouse, yang ikut masuk fase 1 (INV13).
- **Pembayaran uang muka**: dicatat di Finance; fitur ini hanya memotongkan uang muka di tagihan.
- **Perhitungan PPN**: disiapkan sebagai opsi, aktif setelah status PKP Yuli diketahui (G10).
- **Impor faktur elektronik** atau integrasi e-Faktur: belum di fase 1.
- **Tagihan untuk jasa atau biaya non-barang** (sewa, listrik): area Finance.

## 4. Pengguna dan Persona

| Persona | Kebutuhan utama di fitur ini |
|---|---|
| Purchasing (`PUR`) | Mencatat faktur cepat dari penerimaan, melihat selisih sebelum posting |
| Owner (`OWN`) | Menyetujui tagihan dengan selisih harga |
| Finance (`FNC`) | Melihat tagihan terposting dan jadwal pembayaran untuk dibayar di Finance |

## 5. Ringkasan Fitur

| Fitur | Deskripsi singkat | Prioritas | Fase |
|---|---|---|---|
| Catat tagihan dari penerimaan | Pilih penerimaan supplier yang belum ditagih | Must | 1 |
| Pencocokan tiga arah | Harga vs PO, jumlah vs penerimaan | Must | 1 |
| Approval selisih harga | Owner menyetujui atau menolak | Must | 1 |
| Biaya tambahan dan pembulatan | Ongkos kirim, selisih pembulatan faktur | Must | 1 |
| Potong uang muka | Dari uang muka PO terkait | Must | 1 |
| Jadwal pembayaran | Satu atau beberapa termin | Must | 1 |
| PPN | DPP, PPN, nomor faktur pajak (opsional) | Should | 1 |
| Pembatalan tagihan | Selama belum ada pembayaran | Must | 1 |

## 6. Alur Pengguna (User Flow)

```mermaid
flowchart TD
    A[Faktur supplier datang] --> B[Purchasing: pilih supplier, isi nomor dan tanggal faktur]
    B --> C[Pilih penerimaan yang belum ditagih]
    C --> D[Baris terisi jumlah belum ditagih dan harga PO]
    D --> E[Sesuaikan jumlah dan harga sesuai faktur]
    E --> F[Tambah biaya, potong uang muka, isi total faktur]
    F --> G[Atur jadwal pembayaran]
    G --> H{Ada selisih harga di luar toleransi?}
    H -- Tidak --> I[Posting]
    H -- Ya --> J[Ajukan ke owner] --> K{Owner}
    K -- Tolak --> E
    K -- Setujui --> I
    I --> L[Event: hutang dan jadwal ke Finance, koreksi nilai ke Inventory]
```

## 7. Functional Requirements

| ID | Requirement | Prioritas | Catatan |
|---|---|---|---|
| FR-WRH-INV-SIN-001 | Pengguna harus bisa melihat daftar tagihan dengan filter supplier, status, periode faktur, dan jatuh tempo, dengan pagination dari server. | Must | |
| FR-WRH-INV-SIN-002 | Purchasing harus bisa membuat tagihan: supplier, nomor faktur supplier, tanggal faktur, catatan, dan lampiran foto faktur (Could). | Must | BR-CORE-PROCUREMENT-030 |
| FR-WRH-INV-SIN-003 | Sistem harus menolak nomor faktur yang sudah dipakai untuk supplier yang sama. | Must | |
| FR-WRH-INV-SIN-004 | Purchasing harus bisa memilih satu atau lebih penerimaan supplier itu yang masih punya jumlah belum ditagih; baris terisi jumlah belum ditagih dan harga PO. | Must | |
| FR-WRH-INV-SIN-005 | Sistem harus menolak jumlah ditagih yang melebihi jumlah belum ditagih. | Must | BR-CORE-PROCUREMENT-031 |
| FR-WRH-INV-SIN-006 | Setiap baris harus menampilkan harga PO, harga tagihan, selisih per satuan dan total, serta menandai selisih di luar toleransi. | Must | BR-CORE-PROCUREMENT-032, 038 |
| FR-WRH-INV-SIN-007 | Purchasing harus bisa menambah biaya tambahan dengan keterangan dan nominal. | Must | BR-WRH-INV-SIN-002 |
| FR-WRH-INV-SIN-008 | Purchasing harus bisa memotong uang muka dari PO terkait, maksimal sisa uang muka yang belum dipotong. | Must | BR-CORE-PROCUREMENT-029 |
| FR-WRH-INV-SIN-009 | Purchasing harus mengisi total sesuai faktur fisik; sistem harus membandingkannya dengan total hitungan dan menolak selisih di atas batas pembulatan. | Must | BR-CORE-PROCUREMENT-033 |
| FR-WRH-INV-SIN-010 | Purchasing harus bisa mengatur jadwal pembayaran: bawaan satu termin dari termin supplier, bisa dipecah menjadi beberapa termin yang jumlahnya sama dengan total. | Must | BR-CORE-PROCUREMENT-035 |
| FR-WRH-INV-SIN-011 | Jika PPN diaktifkan, form harus menampilkan DPP, tarif, PPN, dan nomor faktur pajak. | Should | BR-WRH-INV-SIN-001 |
| FR-WRH-INV-SIN-012 | Purchasing harus bisa memposting tagihan tanpa selisih di luar toleransi, dan mengajukan tagihan dengan selisih ke owner. | Must | BR-CORE-PROCUREMENT-036 |
| FR-WRH-INV-SIN-013 | Owner harus bisa menyetujui (langsung terposting) atau menolak (dengan catatan) tagihan dengan selisih. | Must | |
| FR-WRH-INV-SIN-014 | Saat terposting, sistem harus memperbarui jumlah ditagih di penerimaan dan menerbitkan event dalam satu transaksi. | Must | BR-CORE-PROCUREMENT-037 |
| FR-WRH-INV-SIN-015 | Owner harus bisa membatalkan tagihan terposting dengan alasan, selama belum ada pembayaran yang tercatat di Finance. | Must | BR-CORE-PROCUREMENT-036 |
| FR-WRH-INV-SIN-016 | Detail PO dan penerimaan harus menampilkan tagihan terkait dan jumlah yang sudah ditagih. | Must | |
| FR-WRH-INV-SIN-017 | Pengguna harus melihat daftar penerimaan yang belum ditagih (barang diterima, faktur belum datang). | Must | Untuk tindak lanjut ke supplier |

## 8. Business Rules

Aturan uang muka dan tagihan mengikuti [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 2.5–2.6 (BR-CORE-PROCUREMENT-027 sampai 038) dan koreksi nilai stok BR-CORE-INVENTORY-058. Konfigurasi dan aturan khusus sistem warehouse:

| ID | Aturan | Contoh |
|---|---|---|
| BR-WRH-INV-SIN-001 | PPN **belum diaktifkan** sampai status PKP Yuli diketahui (G10, konfigurasi BR-CORE-PROCUREMENT-034). Selama tidak aktif, PPN di faktur supplier dicatat sebagai bagian harga per baris. | |
| BR-WRH-INV-SIN-002 | Biaya tambahan (misalnya ongkos kirim) **tidak menambah nilai stok** di fase 1; diteruskan ke Finance sebagai beban pembelian (pertanyaan 2). | |
| BR-WRH-INV-SIN-003 | Usulan: toleransi harga **0%** dan batas pembulatan **Rp100** (konfigurasi BR-CORE-PROCUREMENT-032, 033). | |
| BR-WRH-INV-SIN-004 | Tagihan dengan selisih **wajib disetujui owner** (INV12). Di role bawaan hanya Owner yang memegang `procurement.supplier_invoice.approve`. | |
| BR-WRH-INV-SIN-005 | Usulan: selisih harga yang disetujui **mengoreksi nilai stok** untuk bagian barang yang masih di gudang; sisanya menjadi selisih harga di Finance (BR-CORE-INVENTORY-058). | |
| BR-WRH-INV-SIN-006 | Usulan nomor dokumen: `SI-YYMM-NNNN`, nomor urut per bulan; nomor faktur supplier disimpan terpisah. | `SI-2701-0002` |

### Contoh lengkap

PO `PO-2701-0001`: 50 `ktn` susu UHT @ Rp216.000, uang muka 30% = Rp3.240.000 (sudah dibayar di Finance). Diterima 48 `ktn` (`GR-2701-0001` dan `GR-2701-0002`).

Faktur supplier `INV/SS/0157`: 48 `ktn` @ Rp218.000, ongkos kirim Rp150.000.

| Komponen | Nilai |
|---|---|
| Nilai barang: 48 × Rp218.000 | Rp10.464.000 |
| Biaya tambahan: ongkos kirim | Rp150.000 |
| Uang muka dipotong | −Rp3.240.000 |
| **Total tagihan** | **Rp7.374.000** |
| Selisih harga: 48 × (Rp218.000 − Rp216.000) | Rp96.000 → butuh approval owner |
| Jadwal pembayaran | Rp3.687.000 jatuh tempo 30 hari, Rp3.687.000 jatuh tempo 60 hari |

Setelah disetujui: Finance mencatat hutang Rp7.374.000 dengan dua termin. Jika stok susu saat itu 300 `pcs`, nilai stok naik Rp50.000 dan Rp46.000 menjadi selisih harga di Finance (contoh BR-CORE-INVENTORY-058).

## 9. Non-Functional Requirements

Mengikuti NFR area dan [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 3.

| ID | Kategori | Requirement |
|---|---|---|
| NFR-WRH-INV-SIN-001 | Konsistensi | Dua tagihan bersamaan untuk penerimaan yang sama tidak boleh melebihi jumlah belum ditagih (penguncian baris penerimaan). |
| NFR-WRH-INV-SIN-002 | Batas modul | Status pembayaran dibaca dari modul `finance` lewat interface baca, tanpa join ke tabelnya. |

## 10. Role dan Permission

Permission modul `procurement`: [spek modul](../../../../../architecture/modules/procurement.md) bagian 5. Permission role bawaan sistem warehouse (BR-WRH-OFC-ROL-001) untuk fitur ini:

| Aksi | Permission | Staf gudang | Purchasing | Admin penjualan | Finance | Admin | Owner |
|---|---|---|---|---|---|---|---|
| Lihat tagihan | `procurement.supplier_invoice.view` | ❌ | ✅ | ❌ | ✅ | ❌ | ✅ |
| Buat, ubah, posting tanpa selisih | `procurement.supplier_invoice.manage` | ❌ | ✅ | ❌ | ❌ | ❌ | ✅ |
| Setujui selisih, batalkan tagihan terposting | `procurement.supplier_invoice.approve` | ❌ | ❌ | ❌ | ❌ | ❌ | ✅ |

## 11. Data dan Integrasi

### 11.1 Entitas Data Utama

Uang muka PO, tagihan, baris, biaya tambahan, dan jadwal pembayaran: [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 4. Berscope company.

### 11.2 Event yang Diterbitkan dan Dikonsumsi

| Event | Arah | Modul lawan | Keterangan |
|---|---|---|---|
| `procurement.purchase_order_approved` | Terbit (dari `PRC`) | `finance` | Kewajiban uang muka |
| `procurement.supplier_invoice_posted` | Terbit | `finance`, `inventory` | Hutang dan jadwal; koreksi nilai stok dari selisih harga |
| `procurement.supplier_invoice_cancelled` | Terbit | `finance`, `inventory` | Pembalik |

### 11.3 Integrasi Eksternal

Tidak ada di fase 1.

## 12. Laporan

| Laporan | Isi | Filter | Pengguna |
|---|---|---|---|
| Penerimaan belum ditagih | Penerimaan dan nilai yang belum ada fakturnya | Supplier, umur | Purchasing, finance |
| Rekap tagihan | Tagihan per supplier, total, uang muka dipotong | Periode, supplier, status | Finance, owner |
| Selisih harga tagihan | Baris dengan selisih harga, disetujui siapa | Periode, supplier | Owner |
| Jadwal jatuh tempo | Termin tagihan per tanggal (status bayar dari Finance) | Periode, supplier | Finance, owner |

## 13. Edge Case dan Penanganan Error

| Situasi | Perilaku yang diharapkan |
|---|---|
| Faktur menagih barang yang belum diterima | Jumlah ditolak sistem; purchasing meminta faktur koreksi ke supplier |
| Satu faktur untuk beberapa PO | Boleh, selama supplier sama (baris dari penerimaan beberapa PO) |
| Satu penerimaan ditagih dalam dua faktur | Boleh, sampai jumlah belum ditagih habis |
| Faktur datang sebelum barang diterima | Belum bisa dicatat; disimpan sampai penerimaan tercatat |
| Uang muka dipotong melebihi sisa | Ditolak |
| Jumlah jadwal pembayaran tidak sama dengan total | Tidak bisa diposting |
| Total faktur fisik berbeda lebih dari batas pembulatan | Tidak bisa diposting; periksa baris atau minta faktur koreksi |
| Barang sudah diretur dengan potong tagihan sebelum faktur dicatat | Jumlah belum ditagih sudah berkurang (BR-CORE-PROCUREMENT-031) |
| Pembatalan tagihan yang sudah dibayar sebagian | Ditolak; koreksi lewat Finance |

## 14. Acceptance Criteria

- [ ] Tagihan hanya bisa memuat penerimaan supplier yang sama, maksimal jumlah belum ditagih.
- [ ] Nomor faktur duplikat per supplier ditolak.
- [ ] Selisih harga di luar toleransi wajib disetujui owner sebelum posting.
- [ ] Uang muka dipotong tidak melebihi sisa uang muka PO.
- [ ] Total faktur fisik harus cocok dengan total hitungan dalam batas pembulatan.
- [ ] Jadwal pembayaran berjumlah sama dengan total tagihan.
- [ ] Posting menerbitkan event berisi hutang, jadwal, dan selisih harga; nilai stok terkoreksi sesuai contoh.
- [ ] Tagihan yang sudah dibayar tidak bisa dibatalkan.

## 15. Dependensi dan Risiko

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | Area Finance warehouse (hutang, pembayaran uang muka dan termin) di fase 1 | Tinggi: tanpa Finance, tagihan tidak bisa dibayar di sistem | PRD area Finance warehouse ditulis setelah Distribution; event disepakati lebih dulu |
| Dependensi | `PRC` (uang muka), `RCV`, `RTN` | Tinggi | Ditulis bersamaan atau sudah Draft |
| Dependensi | Status PKP Yuli (G10) | Sedang: PPN belum dihitung | PPN sebagai konfigurasi |
| Risiko | Purchasing mengubah harga baris supaya cocok dengan PO, padahal faktur berbeda | Hutang tercatat salah | Total faktur fisik wajib cocok (FR-009), lampiran foto faktur |

## 16. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Apakah Yuli PKP? Jika ya, berapa tarif dan aturan pembulatan PPN di faktur supplier? (G10) | Owner, finance | Terbuka | |
| 2 | Apakah ongkos kirim dari supplier perlu menambah nilai stok (dibagi ke barang), atau cukup sebagai beban? | Owner, finance | Terbuka | Usulan fase 1: beban |
| 3 | Apakah selisih harga yang disetujui mengoreksi nilai stok (usulan), atau seluruhnya dicatat sebagai selisih di Finance? (PRD `STK` pertanyaan 5) | Finance Yuli | Terbuka | Usulan: koreksi untuk barang yang masih di gudang |
| 4 | Apakah ada potongan harga di faktur (diskon tunai, diskon volume)? | Manajemen Yuli | Terbuka | |
| 5 | Berapa toleransi selisih pembulatan yang wajar di faktur supplier? | Finance Yuli | Terbuka | Usulan: Rp100 |

## 17. Lampiran

Tidak ada.
