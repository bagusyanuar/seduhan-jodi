# PRD Fitur: Retur Pembelian

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Inventory |
| **Kode ID** | `WRH-INV-RTN` |
| **PRD global area** | [../../prd.md](../../prd.md) |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Approver (client)** | Owner, manajemen Yuli |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2026-12-25 |
| **Fase rilis** | Fase 1 |
| **Dokumen terkait** | [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 2.7, [Penerimaan barang](../goods-receipt/prd.md), [Tagihan supplier](../supplier-invoice/prd.md), [Stok dan kartu stok](../stock/prd.md), user stories (menyusul) |

> PRD ini mewarisi aturan lintas fitur dari [PRD Inventory](../../prd.md) dan perilaku modul dari [spek modul `procurement`](../../../../../architecture/modules/procurement.md). Di sini hanya yang spesifik untuk sistem warehouse.

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal, dari jawaban INV11 (penyelesaian dipilih per retur, disetujui owner) |

---

## 1. Latar Belakang dan Masalah

Kadang cacat baru ketahuan setelah barang masuk gudang: kotak bocor di dalam karton, varian salah, atau supplier setuju menukar barang yang mendekati kadaluarsa. Barang itu dikembalikan ke supplier, dan penyelesaiannya berbeda-beda: dipotong dari tagihan, diganti barang baru, atau uang dikembalikan. Tanpa pencatatan, stok sistem tidak turun, potongan tagihan terlupa, dan barang pengganti tidak terlacak.

Barang yang ditolak saat datang tidak termasuk di sini; itu dicatat di penerimaan (`RCV`).

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| Hak Yuli atas retur tidak hilang | Retur yang belum selesai (potongan, pengganti, atau uang kembali belum diterima) lebih dari 30 hari | Ditetapkan owner |
| Stok sesuai fisik | Barang retur yang sudah diserahkan tapi stok belum berkurang | 0 |

## 3. Di Luar Scope (Non-Goals)

- Barang ditolak saat penerimaan: fitur `RCV`.
- Retur dari customer Yuli: area Distribution (glossary G18).
- Penerimaan uang kembali dan pemotongan hutang: area Finance, dari event retur.
- Retur barang yang tidak bisa ditelusuri ke penerimaan dari supplier itu.

## 4. Pengguna dan Persona

| Persona | Kebutuhan utama di fitur ini |
|---|---|
| Purchasing (`PUR`) | Membuat retur, menyepakati penyelesaian dengan supplier, memantau pengganti |
| Staf gudang (`GDG`) | Menyerahkan barang ke supplier, menerima barang pengganti |
| Owner (`OWN`) | Menyetujui retur |
| Finance (`FNC`) | Melihat nota retur dan piutang supplier |

## 5. Ringkasan Fitur

| Fitur | Deskripsi singkat | Prioritas | Fase |
|---|---|---|---|
| Buat retur dari penerimaan | Pilih baris penerimaan, jumlah, alasan | Must | 1 |
| Pilihan penyelesaian | Potong tagihan, ganti barang, uang kembali | Must | 1 |
| Approval owner | Ajukan, setujui, tolak | Must | 1 |
| Penyerahan barang | Staf gudang mencatat barang diserahkan, stok berkurang | Must | 1 |
| Penerimaan barang pengganti | Penerimaan yang merujuk retur | Must | 1 |
| Cetak surat retur | Dokumen untuk supplier | Should | 1 |

## 6. Alur Pengguna (User Flow)

```mermaid
flowchart TD
    A[Purchasing: buat retur, pilih supplier] --> B[Pilih baris penerimaan, jumlah, alasan]
    B --> C[Pilih penyelesaian sesuai kesepakatan dengan supplier]
    C --> D[Ajukan] --> E{Owner}
    E -- Tolak --> B
    E -- Setujui --> F[Staf gudang: serahkan barang ke supplier]
    F --> G[Stok berkurang]
    G --> H{Penyelesaian}
    H -- Potong tagihan --> I[Nota retur ke Finance / jumlah bisa ditagih berkurang] --> Z[Selesai]
    H -- Uang kembali --> J[Piutang supplier ke Finance] --> Z
    H -- Ganti barang --> K[Barang pengganti datang: penerimaan dari retur] --> L{Lengkap?}
    L -- Ya --> Z
    L -- Tidak, supplier tidak sanggup --> M[Tutup, sisa jadi potong tagihan] --> Z
```

## 7. Functional Requirements

| ID | Requirement | Prioritas | Catatan |
|---|---|---|---|
| FR-WRH-INV-RTN-001 | Pengguna harus bisa melihat daftar retur dengan filter supplier, status, penyelesaian, dan periode. | Must | |
| FR-WRH-INV-RTN-002 | Purchasing harus bisa membuat retur: supplier, penyelesaian, referensi eksternal (nomor persetujuan retur dari supplier, opsional), catatan. | Must | BR-CORE-PROCUREMENT-040 |
| FR-WRH-INV-RTN-003 | Purchasing harus bisa menambah baris dari penerimaan supplier itu: barang, batch (untuk barang yang dilacak), jumlah, dan alasan; jumlah maksimal = diterima − sudah diretur. | Must | BR-CORE-PROCUREMENT-039 |
| FR-WRH-INV-RTN-004 | Baris harus menampilkan harga penerimaan dan nilai retur (dengan permission harga beli), serta stok saat ini. | Must | |
| FR-WRH-INV-RTN-005 | Purchasing harus bisa menyimpan draft, mengubah, mengajukan, dan membatalkan retur yang belum diserahkan. | Must | BR-CORE-PROCUREMENT-041 |
| FR-WRH-INV-RTN-006 | Sistem harus memeriksa kecukupan stok dan pembekuan opname saat diajukan, disetujui, dan diserahkan. | Must | BR-CORE-PROCUREMENT-042 |
| FR-WRH-INV-RTN-007 | Owner harus bisa menyetujui atau menolak retur; penolakan wajib catatan. | Must | BR-WRH-INV-RTN-001 |
| FR-WRH-INV-RTN-008 | Staf gudang harus bisa mencatat penyerahan barang retur yang disetujui; sistem menerbitkan event (stok berkurang, nota retur atau piutang sesuai penyelesaian). | Must | |
| FR-WRH-INV-RTN-009 | Untuk penyelesaian ganti barang, staf gudang harus bisa membuat penerimaan yang merujuk retur, dengan jumlah maksimal sisa yang belum diganti. | Must | BR-CORE-PROCUREMENT-044 |
| FR-WRH-INV-RTN-010 | Purchasing harus bisa menutup retur ganti barang yang belum lengkap, dengan alasan; sisa diubah menjadi potong tagihan. | Must | |
| FR-WRH-INV-RTN-011 | Detail retur harus menampilkan status penyelesaian: nilai nota retur, piutang, atau barang pengganti yang sudah diterima. | Must | |
| FR-WRH-INV-RTN-012 | Pengguna sebaiknya bisa mencetak surat retur (tanpa harga atau dengan harga, sesuai permission) untuk supplier. | Should | |
| FR-WRH-INV-RTN-013 | Dari daftar batch hampir kadaluarsa (`STK`), purchasing sebaiknya bisa membuat retur yang sudah terisi batch dan penerimaannya. | Should | |

## 8. Business Rules

Aturan retur mengikuti [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 2.7 (BR-CORE-PROCUREMENT-039 sampai 045) dan BR-CORE-INVENTORY-059. Konfigurasi dan aturan khusus sistem warehouse:

| ID | Aturan | Contoh |
|---|---|---|
| BR-WRH-INV-RTN-001 | Retur **wajib disetujui owner** (INV11). Di role bawaan hanya Owner yang memegang `procurement.purchase_return.approve`. | |
| BR-WRH-INV-RTN-002 | Alasan retur dipilih dari daftar: Rusak, Salah kirim, Kadaluarsa atau hampir kadaluarsa, Kualitas tidak sesuai, Lainnya (wajib catatan). | |
| BR-WRH-INV-RTN-003 | Usulan nomor dokumen: `RTN-YYMM-NNNN`, nomor urut per bulan. | `RTN-2701-0001` |

### Contoh nilai

Retur 1 `ktn` susu UHT (12 `pcs`) dari `GR-2701-0002`, harga penerimaan Rp216.000, penyelesaian potong tagihan, tagihan sudah terposting. Stok sebelum retur 300 `pcs` senilai Rp5.550.000 (rata-rata Rp18.500).

| Dampak | Nilai |
|---|---|
| Stok | −12 `pcs`, nilai keluar 12 × 5.550.000 ÷ 300 = Rp222.000 |
| Nota retur ke Finance (pengurang hutang) | Rp216.000 |
| Selisih nilai rata-rata vs harga retur ke Finance | Rp6.000 (BR-CORE-INVENTORY-059) |

## 9. Non-Functional Requirements

Mengikuti NFR area dan [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 3. Tidak ada NFR khusus.

## 10. Role dan Permission

Permission modul `procurement`: [spek modul](../../../../../architecture/modules/procurement.md) bagian 5. Permission role bawaan sistem warehouse (BR-WRH-OFC-ROL-001) untuk fitur ini:

| Aksi | Permission | Staf gudang | Purchasing | Admin penjualan | Finance | Admin | Owner |
|---|---|---|---|---|---|---|---|
| Lihat retur | `procurement.purchase_return.view` | ✅ | ✅ | ❌ | ✅ | ❌ | ✅ |
| Buat, ubah, ajukan, batalkan, tutup | `procurement.purchase_return.manage` | ❌ | ✅ | ❌ | ❌ | ❌ | ✅ |
| Setujui atau tolak | `procurement.purchase_return.approve` | ❌ | ❌ | ❌ | ❌ | ❌ | ✅ |
| Catat penyerahan barang | `procurement.purchase_return.dispatch` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ |
| Terima barang pengganti | `procurement.goods_receipt.manage` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ |
| Lihat harga dan nilai | `procurement.purchase_price.view` | ❌ | ✅ | ❌ | ✅ | ❌ | ✅ |

## 11. Data dan Integrasi

### 11.1 Entitas Data Utama

Retur dan barisnya, serta penerimaan pengganti: [spek modul `procurement`](../../../../../architecture/modules/procurement.md) bagian 4. Berscope company + lokasi (gudang).

### 11.2 Event yang Diterbitkan dan Dikonsumsi

| Event | Arah | Modul lawan | Keterangan |
|---|---|---|---|
| `procurement.purchase_return_dispatched` | Terbit | `inventory`, `finance` | Stok − per batch; nota retur (potong tagihan) atau piutang (uang kembali) |
| `procurement.goods_received` (sumber retur) | Terbit | `inventory`, `finance` | Barang pengganti masuk stok dengan harga retur |

### 11.3 Integrasi Eksternal

Tidak ada di fase 1.

## 12. Laporan

| Laporan | Isi | Filter | Pengguna |
|---|---|---|---|
| Retur per supplier | Jumlah dan nilai retur, alasan | Periode, supplier, alasan | Purchasing, owner |
| Retur belum selesai | Retur ganti barang yang pengganti belum lengkap, umur | Supplier | Purchasing, owner |

## 13. Edge Case dan Penanganan Error

| Situasi | Perilaku yang diharapkan |
|---|---|
| Jumlah retur melebihi yang diterima dari penerimaan itu | Ditolak |
| Stok sudah terkirim ke customer saat retur akan diserahkan | Penyerahan ditolak karena stok tidak cukup |
| Barang sedang dibekukan opname | Pengajuan, persetujuan, dan penyerahan ditolak dengan nomor opname |
| Potong tagihan untuk penerimaan yang belum ditagih | Jumlah yang bisa ditagih berkurang; tidak ada nota retur (BR-CORE-PROCUREMENT-043) |
| Supplier mengirim pengganti lebih dari sisa | Kelebihan ditolak (toleransi 0%, BR-WRH-INV-RCV-002) |
| Supplier menolak retur setelah barang diserahkan | Barang kembali diterima lewat penyesuaian stok plus (`ADJ`) dengan alasan; retur ditutup dengan catatan (pertanyaan 2) |

## 14. Acceptance Criteria

- [ ] Retur hanya bisa dibuat dari penerimaan supplier yang sama, maksimal jumlah diterima − sudah diretur.
- [ ] Retur wajib disetujui owner sebelum diserahkan.
- [ ] Penyerahan mengurangi stok dan menerbitkan event sesuai penyelesaian.
- [ ] Potong tagihan sebelum ditagih mengurangi jumlah yang bisa ditagih.
- [ ] Barang pengganti diterima lewat penerimaan dari retur dan menutup retur saat lengkap.
- [ ] Retur ganti barang bisa ditutup dengan sisa menjadi potong tagihan.
- [ ] Nilai stok dan nota retur sesuai contoh di bagian 8.

## 15. Dependensi dan Risiko

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | `RCV`, `SIN`, `STK`, `OPN` | Tinggi | Ditulis bersamaan atau sudah Draft |
| Dependensi | Area Finance warehouse untuk nota retur dan piutang supplier | Tinggi | Event disepakati lebih dulu |
| Risiko | Retur ganti barang terlupa | Hak Yuli hilang | Laporan retur belum selesai |

## 16. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Seberapa sering retur ke supplier terjadi? | Manajemen Yuli | Terbuka | Menentukan prioritas fitur (saat ini Could di peta fitur) |
| 2 | Apa yang terjadi jika supplier menolak retur setelah barang dikirim balik? | Manajemen Yuli | Terbuka | Usulan: barang diterima kembali lewat penyesuaian stok |
| 3 | Apakah daftar alasan retur sudah sesuai? | Manajemen Yuli | Terbuka | |

## 17. Lampiran

Tidak ada.
