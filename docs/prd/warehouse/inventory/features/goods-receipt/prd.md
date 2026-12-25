# PRD Fitur: Penerimaan Barang

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Inventory |
| **Kode ID** | `WRH-INV-RCV` |
| **PRD global area** | [../../prd.md](../../prd.md) |
| **Status** | Draft |
| **Versi** | 0.2 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Approver (client)** | Owner, manajemen Yuli |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2026-12-25 |
| **Fase rilis** | Fase 1 |
| **Dokumen terkait** | [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 2.4, [Purchase order](../purchase-order/prd.md), [Stok dan kartu stok](../stock/prd.md), [Stock opname](../stock-count/prd.md), [Integrasi](../../../../integrations.md) alur 5.2, user stories (menyusul) |

> PRD ini mewarisi aturan lintas fitur dari [PRD Inventory](../../prd.md) dan perilaku modul dari [spek modul `procurement`](../../../../../architecture/modules/procurement.md). Di sini hanya yang spesifik untuk sistem warehouse.

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal, dari jawaban INV10 (penerimaan wajib merujuk PO) |
| 0.2 | 2026-12-25 | Tech lead project | Penerimaan barang pengganti dari retur (`RTN`) |

---

## 1. Latar Belakang dan Masalah

Saat barang datang, staf gudang harus memastikan yang diterima sesuai pesanan: barangnya, jumlahnya, kondisinya, dan untuk barang tertentu tanggal kadaluarsanya. Kiriman supplier sering tidak lengkap atau ada yang rusak. Tanpa pencatatan per PO, sisa pesanan dan barang yang ditolak sulit dilacak, dan tagihan supplier tidak bisa dicocokkan.

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| Stok bertambah sesuai fisik | Selisih opname yang berasal dari salah penerimaan | 0 kejadian |
| Penerimaan tercatat saat barang datang | Selisih waktu barang datang dan penerimaan disimpan | Hari yang sama |
| Barang ditolak terlacak | Penerimaan dengan barang ditolak yang punya alasan | 100% |

## 3. Di Luar Scope (Non-Goals)

- Penerimaan tanpa PO: tidak diperbolehkan di sistem warehouse (INV10).
- Pengembalian barang yang sudah masuk stok ke supplier: fitur `RTN`.
- Pencocokan dengan tagihan supplier: fitur `SIN`.
- Pemeriksaan mutu berlapis (QC terpisah sebelum masuk stok): belum dibutuhkan; barang ditolak dicatat langsung saat penerimaan.
- Pemindaian barcode saat penerimaan: fase berikutnya (INV2).

## 4. Pengguna dan Persona

| Persona | Kebutuhan utama di fitur ini |
|---|---|
| Staf gudang (`GDG`) | Mencatat barang datang dengan cepat di tablet, termasuk batch dan barang ditolak |
| Purchasing (`PUR`) | Memantau kiriman yang kurang atau ditolak untuk ditindaklanjuti ke supplier |
| Finance (`FNC`) | Nilai barang diterima untuk dicocokkan dengan tagihan |
| Owner (`OWN`) | Membatalkan penerimaan yang salah |

## 5. Ringkasan Fitur

| Fitur | Deskripsi singkat | Prioritas | Fase |
|---|---|---|---|
| Daftar dan detail penerimaan | Filter supplier, PO, periode | Must | 1 |
| Catat penerimaan dari PO | Baris terisi sisa PO, isi diterima dan ditolak | Must | 1 |
| Penerimaan sebagian | Beberapa penerimaan untuk satu PO | Must | 1 |
| Batch dan kadaluarsa | Wajib untuk barang yang dilacak, satu baris bisa beberapa batch | Must | 1 |
| Surat jalan supplier | Nomor dan tanggal sebagai referensi | Must | 1 |
| Pembatalan penerimaan | Dokumen pembalik untuk koreksi | Must | 1 |
| Cetak bukti terima | Bukti untuk sopir supplier | Should | 1 |
| Foto surat jalan | Lampiran | Could | 1 |

## 6. Alur Pengguna (User Flow)

```mermaid
flowchart TD
    A[Barang datang dengan surat jalan] --> B[Staf gudang: pilih PO dari daftar PO berjalan supplier itu]
    B --> C[Baris terisi sisa PO]
    C --> D[Isi jumlah diterima dan ditolak per baris]
    D --> E{Barang dilacak kadaluarsa?}
    E -- Ya --> F[Isi batch dan tanggal kadaluarsa, pecah per batch]
    E -- Tidak --> G[Isi nomor dan tanggal surat jalan]
    F --> G
    G --> H[Simpan]
    H --> I{Barang dibekukan opname?}
    I -- Ya --> J[Ditolak, tunggu opname selesai]
    I -- Tidak --> K[Penerimaan tersimpan, event ke inventory dan finance]
    K --> L[Stok bertambah, sisa PO diperbarui]
```

## 7. Functional Requirements

| ID | Requirement | Prioritas | Catatan |
|---|---|---|---|
| FR-WRH-INV-RCV-001 | Pengguna harus bisa melihat daftar penerimaan dengan filter supplier, nomor PO, status, dan periode, dengan pagination dari server. | Must | |
| FR-WRH-INV-RCV-002 | Staf gudang harus bisa memulai penerimaan dengan memilih PO yang disetujui atau diterima sebagian, dicari dari nomor PO atau nama supplier. | Must | BR-WRH-INV-RCV-001 |
| FR-WRH-INV-RCV-003 | Baris penerimaan harus terisi dari baris PO dengan satuan PO, jumlah dipesan, sudah diterima, dan sisa; jumlah diterima terisi sisa sebagai usulan. | Must | |
| FR-WRH-INV-RCV-004 | Staf gudang harus bisa mengisi jumlah diterima dan jumlah ditolak per baris; jumlah ditolak wajib beralasan. Baris boleh diisi 0 jika barangnya belum datang. | Must | BR-CORE-PROCUREMENT-021 |
| FR-WRH-INV-RCV-005 | Sistem harus menolak jumlah diterima + ditolak yang melebihi sisa baris PO. | Must | BR-WRH-INV-RCV-002 |
| FR-WRH-INV-RCV-006 | Untuk barang yang dilacak kadaluarsa, staf gudang harus mengisi nomor batch dan tanggal kadaluarsa, dan bisa memecah satu baris ke beberapa batch. | Must | BR-CORE-PROCUREMENT-023 |
| FR-WRH-INV-RCV-007 | Sistem harus memperingatkan jika tanggal kadaluarsa sudah lewat atau masuk batas hampir kadaluarsa. | Must | BR-WRH-INV-STK-004 |
| FR-WRH-INV-RCV-008 | Staf gudang harus mengisi nomor dan tanggal surat jalan supplier, serta catatan opsional. | Must | BR-CORE-PROCUREMENT-024 |
| FR-WRH-INV-RCV-009 | Saat disimpan, sistem harus memeriksa pembekuan opname dan menolak baris barang yang dibekukan, dengan nomor opnamenya. | Must | BR-CORE-PROCUREMENT-025 |
| FR-WRH-INV-RCV-010 | Penerimaan yang tersimpan harus memperbarui jumlah diterima dan ditolak di PO, mengubah status PO, dan menerbitkan event dalam satu transaksi. | Must | BR-CORE-PROCUREMENT-018, NFR-CORE-PROCUREMENT-004 |
| FR-WRH-INV-RCV-011 | Layar penerimaan menampilkan harga dan nilai hanya untuk pengguna dengan permission harga beli. | Must | |
| FR-WRH-INV-RCV-012 | Owner harus bisa membatalkan penerimaan dengan alasan, jika stok cukup dan penerimaan belum dicocokkan dengan tagihan supplier. Sisa PO dikembalikan. | Must | BR-CORE-PROCUREMENT-026 |
| FR-WRH-INV-RCV-013 | Purchasing harus melihat daftar baris yang ditolak dan sisa PO yang belum datang, untuk ditindaklanjuti ke supplier. | Must | |
| FR-WRH-INV-RCV-014 | Pengguna sebaiknya bisa mencetak bukti terima (tanpa harga) untuk ditandatangani sopir supplier. | Should | |
| FR-WRH-INV-RCV-015 | Staf gudang sebaiknya bisa melampirkan foto surat jalan dan foto barang ditolak. | Could | |

## 8. Business Rules

Aturan penerimaan mengikuti [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 2.4 (BR-CORE-PROCUREMENT-019 sampai 026), dan aturan area BR-WRH-INV-001, 002, 003, 008, dan 009. Konfigurasi dan aturan khusus sistem warehouse:

| ID | Aturan | Contoh |
|---|---|---|
| BR-WRH-INV-RCV-001 | Penerimaan **wajib merujuk PO** yang disetujui (INV10, konfigurasi BR-CORE-PROCUREMENT-019). Barang yang datang tanpa PO ditahan sampai purchasing membuat PO dan owner menyetujuinya; barang bonus dicatat lewat baris PO Rp0 (BR-WRH-INV-PRC-002). Satu-satunya pengecualian: barang pengganti dari retur yang disetujui diterima dengan merujuk retur (BR-CORE-PROCUREMENT-044). | |
| BR-WRH-INV-RCV-002 | Usulan: **toleransi kelebihan 0%** (konfigurasi BR-CORE-PROCUREMENT-021). Kelebihan kiriman tidak diterima ke stok kecuali PO direvisi atau dibuat PO tambahan. | PO 50 `ktn`, datang 52: terima 50, 2 dikembalikan ke sopir atau dibuatkan PO tambahan. |
| BR-WRH-INV-RCV-003 | Barang yang ditolak tidak masuk stok dan tidak menambah nilai. Jumlah ditolak tetap menjadi sisa PO sampai diganti supplier atau PO ditutup. | Lihat contoh BR-CORE-PROCUREMENT-021. |
| BR-WRH-INV-RCV-004 | Usulan nomor dokumen: `GR-YYMM-NNNN` untuk penerimaan dan `GRC-YYMM-NNNN` untuk pembatalan penerimaan, nomor urut per bulan. | `GR-2701-0004` |

### Contoh lengkap

PO `PO-2701-0001` ke PT Susu Segar: 50 `ktn` susu UHT @ Rp216.000 (Rp10.800.000), 2 `ktn` bonus @ Rp0.

| Penerimaan | Diterima | Ditolak | Nilai | Stok + | Sisa PO (susu / bonus) | Status PO |
|---|---|---|---|---|---|---|
| `GR-2701-0001` | 30 `ktn` susu, batch `C01` | 0 | Rp6.480.000 | 360 `pcs` | 20 / 2 | Diterima sebagian |
| `GR-2701-0002` | 18 `ktn` susu (10 batch `C01`, 8 batch `C02`) + 2 `ktn` bonus | 2 `ktn` susu (penyok) | Rp3.888.000 + Rp0 | 240 `pcs` | 2 / 0 | Diterima sebagian |
| Supplier tidak mengganti 2 `ktn` | | | | | | Ditutup oleh purchasing |

## 9. Non-Functional Requirements

Mengikuti NFR area dan [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 3.

| ID | Kategori | Requirement |
|---|---|---|
| NFR-WRH-INV-RCV-001 | Kegunaan | Layar penerimaan dirancang untuk tablet di gudang: target sentuh besar, satu baris per barang, isian jumlah dengan tombol cepat "sesuai sisa". |
| NFR-WRH-INV-RCV-002 | Data | Isian yang belum disimpan bertahan saat koneksi putus atau halaman dimuat ulang (NFR-WRH-INV-002). |

## 10. Role dan Permission

Permission modul `procurement`: [spek modul](../../../../../architecture/modules/procurement.md) bagian 5. Permission role bawaan sistem warehouse (BR-WRH-OFC-ROL-001) untuk fitur ini:

| Aksi | Permission | Staf gudang | Purchasing | Admin penjualan | Finance | Admin | Owner |
|---|---|---|---|---|---|---|---|
| Lihat penerimaan | `procurement.goods_receipt.view` | ✅ | ✅ | ❌ | ✅ | ❌ | ✅ |
| Catat penerimaan | `procurement.goods_receipt.manage` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ |
| Lihat harga dan nilai | `procurement.purchase_price.view` | ❌ | ✅ | ❌ | ✅ | ❌ | ✅ |
| Batalkan penerimaan | `procurement.goods_receipt.cancel` | ❌ | ❌ | ❌ | ❌ | ❌ | ✅ |

## 11. Data dan Integrasi

### 11.1 Entitas Data Utama

Penerimaan dan barisnya: [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 4. Berscope company + lokasi (gudang).

### 11.2 Event yang Diterbitkan dan Dikonsumsi

| Event | Arah | Modul lawan | Keterangan |
|---|---|---|---|
| `procurement.goods_received` | Terbit | `inventory`, `finance` | Stok + per batch dan nilai (BR-CORE-INVENTORY-033); persediaan dan barang diterima belum ditagih |
| `procurement.goods_receipt_cancelled` | Terbit | `inventory`, `finance` | Kebalikan penerimaan |

Pembekuan opname dan data barang dibaca lewat interface baca modul `inventory`.

### 11.3 Integrasi Eksternal

Tidak ada di fase 1.

## 12. Laporan

| Laporan | Isi | Filter | Pengguna |
|---|---|---|---|
| Rekap penerimaan | Penerimaan per supplier dan barang, jumlah dan nilai | Periode, supplier | Purchasing, finance, owner |
| Barang ditolak | Baris ditolak, alasan, supplier | Periode, supplier, alasan | Purchasing, owner |
| Kiriman belum lengkap | Sisa PO yang belum datang setelah tanggal kirim diharapkan | Supplier | Purchasing |

## 13. Edge Case dan Penanganan Error

| Situasi | Perilaku yang diharapkan |
|---|---|
| Barang datang tanpa PO | Tidak bisa dicatat; purchasing membuat PO dan owner menyetujui dulu (BR-WRH-INV-RCV-001) |
| Kiriman melebihi sisa PO | Kelebihan ditolak sistem (BR-WRH-INV-RCV-002) |
| Barang berbeda dari yang dipesan (salah kirim) | Tidak dicatat sebagai penerimaan PO itu; dikembalikan ke sopir |
| Dua staf menerima PO yang sama bersamaan | Penerimaan kedua ditolak jika melebihi sisa (NFR-CORE-PROCUREMENT-006) |
| Barang yang dibekukan opname | Baris itu ditolak; staf menyimpan penerimaan tanpa baris itu dan mencatatnya setelah opname difinalkan |
| Tanggal kadaluarsa sudah lewat | Peringatan; staf sebaiknya mencatatnya sebagai ditolak |
| Penerimaan salah, stok sudah terkirim ke customer | Pembatalan ditolak karena stok tidak cukup; dikoreksi lewat penyesuaian stok (`ADJ`) |
| Penerimaan salah, tagihan supplier sudah dicocokkan | Pembatalan ditolak; koreksi lewat retur (`RTN`) atau penyesuaian tagihan (`SIN`) |
| PO ditutup atau dibatalkan saat staf sedang mengisi penerimaan | Simpan ditolak karena status PO sudah berubah |

## 14. Acceptance Criteria

- [ ] Penerimaan hanya bisa dibuat dari PO disetujui.
- [ ] Jumlah diterima + ditolak tidak bisa melebihi sisa PO.
- [ ] Barang ditolak tidak menambah stok dan tetap menjadi sisa PO.
- [ ] Batch dan kadaluarsa wajib untuk barang yang dilacak; satu baris bisa dipecah ke beberapa batch.
- [ ] Penerimaan menambah stok dan nilai sesuai contoh lengkap di bagian 8.
- [ ] Status PO berubah otomatis menjadi diterima sebagian atau diterima.
- [ ] Barang yang dibekukan opname tidak bisa diterima.
- [ ] Pembatalan penerimaan mengurangi stok dan mengembalikan sisa PO, dan ditolak jika stok tidak cukup.
- [ ] Harga tersembunyi untuk staf gudang.

## 15. Dependensi dan Risiko

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | `PRC`, `STK`, `OPN` (pembekuan) | Tinggi | Ditulis bersamaan atau sudah Draft |
| Dependensi | Konsumen event di `inventory` dan `finance` | Tinggi | Isi event disepakati di `modules-and-events.md` |
| Risiko | Barang datang saat PO belum disetujui owner | Barang tertahan, sopir menunggu | Dashboard persetujuan owner; purchasing memastikan PO disetujui sebelum tanggal kirim |
| Risiko | Penerimaan dicatat terlambat setelah barang dikirim ke customer | Pengiriman tertolak karena stok tidak boleh minus | Prosedur pencatatan di hari yang sama; layar penerimaan cepat di tablet |

## 16. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Apakah kelebihan kiriman kecil boleh diterima (toleransi persen)? | Manajemen Yuli | Terbuka | Usulan: 0% |
| 2 | Siapa yang biasanya menerima barang, dan apakah perlu tanda tangan digital penerima? | Manajemen Yuli | Terbuka | |
| 3 | Apa yang dilakukan dengan barang ditolak: dikembalikan langsung ke sopir, atau disimpan menunggu diambil supplier? | Manajemen Yuli | Terbuka | Jika disimpan, perlu lokasi karantina (INV8) |

## 17. Lampiran

Tidak ada.
