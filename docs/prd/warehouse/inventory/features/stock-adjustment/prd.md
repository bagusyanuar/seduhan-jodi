# PRD Fitur: Penyesuaian Stok dan Waste

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Inventory |
| **Kode ID** | `WRH-INV-ADJ` |
| **PRD global area** | [../../prd.md](../../prd.md) |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Approver (client)** | Owner, manajemen Yuli |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2026-12-25 |
| **Fase rilis** | Fase 1 |
| **Dokumen terkait** | [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 2.13, [Stok dan kartu stok](../stock/prd.md), [Stock opname](../stock-count/prd.md), [Integrasi](../../../../integrations.md) alur 5.3, user stories (menyusul) |

> PRD ini mewarisi aturan lintas fitur dari [PRD Inventory](../../prd.md) dan perilaku modul dari [spek modul `inventory`](../../../../../architecture/modules/inventory.md). Di sini hanya yang spesifik untuk sistem warehouse.

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal, dari jawaban INV6 (approval owner) dan daftar alasan + catatan |

---

## 1. Latar Belakang dan Masalah

Di antara dua opname, stok bisa berubah tanpa dokumen pembelian atau penjualan: barang rusak, kadaluarsa, pecah, dipakai sebagai sampel, atau salah input yang baru ketahuan. Tanpa pencatatan yang rapi, perubahan ini baru terlihat sebagai selisih besar saat opname, tanpa penjelasan.

Yuli butuh dua hal: **penyesuaian** untuk mengoreksi stok (plus atau minus), dan **waste** untuk mencatat barang terbuang yang menjadi biaya. Keduanya harus beralasan dan disetujui owner, karena langsung mengubah nilai stok.

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| Perubahan stok di luar transaksi beralasan | Penyesuaian dan waste dengan alasan dan approval | 100% |
| Kerugian terlihat | Nilai waste per bulan per alasan tersedia di laporan | Ya |
| Selisih opname mengecil | Nilai selisih opname setelah waste rutin dicatat | Ditetapkan owner |

## 3. Di Luar Scope (Non-Goals)

- Selisih dari opname: fitur `OPN` (mutasi `count_adjustment`).
- Koreksi nilai stok tanpa mengubah jumlah: belum di fase 1 (pertanyaan 4 PRD `OPN`).
- Barang rusak saat diterima dari supplier: ditolak di penerimaan (`RCV`) atau diretur (`RTN`).
- Barang rusak atau kurang saat dikirim ke customer: area Distribution (glossary G18).
- Jurnal beban waste dan selisih persediaan: area Finance, dari event `inventory.stock_moved`.

## 4. Pengguna dan Persona

| Persona | Kebutuhan utama di fitur ini |
|---|---|
| Staf gudang (`GDG`) | Mencatat barang rusak atau kadaluarsa segera saat ditemukan |
| Purchasing (`PUR`) | Mengoreksi stok akibat salah input |
| Owner (`OWN`) | Menyetujui atau menolak, memantau nilai waste |
| Finance (`FNC`) | Melihat nilai penyesuaian dan waste |

## 5. Ringkasan Fitur

| Fitur | Deskripsi singkat | Prioritas | Fase |
|---|---|---|---|
| Penyesuaian stok | Koreksi plus atau minus per barang, dengan alasan | Must | 1 |
| Waste | Pencatatan barang terbuang (minus), dengan alasan | Must | 1 |
| Approval owner | Ajukan, setujui, tolak | Must | 1 |
| Daftar alasan | Dikelola admin per jenis | Must | 1 |
| Waste dari batch kadaluarsa | Isian cepat dari daftar batch kadaluarsa | Should | 1 |
| Lampiran foto | Foto barang rusak | Could | 1 |

## 6. Alur Pengguna (User Flow)

```mermaid
flowchart TD
    A[Staf gudang / purchasing: buat penyesuaian atau waste] --> B[Pilih barang, jumlah, batch, alasan]
    B --> C[Ajukan]
    C --> D{Stok cukup dan barang tidak dibekukan?}
    D -- Tidak --> B
    D -- Ya --> E[Owner review]
    E --> F{Setuju?}
    F -- Tolak + catatan --> G[Ditolak, pembuat bisa membuat dokumen baru]
    F -- Setuju --> H{Stok masih cukup?}
    H -- Tidak --> I[Persetujuan ditolak sistem, owner diberi info stok]
    H -- Ya --> J[Mutasi dibuat, stok dan nilai berubah]
    J --> K[Event: stok bergerak ke Finance]
```

## 7. Functional Requirements

| ID | Requirement | Prioritas | Catatan |
|---|---|---|---|
| FR-WRH-INV-ADJ-001 | Pengguna harus bisa melihat daftar penyesuaian dan waste dengan filter jenis, status, alasan, pembuat, dan periode. | Must | |
| FR-WRH-INV-ADJ-002 | Pengguna harus bisa membuat dokumen penyesuaian dengan satu atau lebih baris: barang, jumlah plus atau minus, satuan, alasan, dan catatan. | Must | BR-CORE-INVENTORY-053, 054 |
| FR-WRH-INV-ADJ-003 | Pengguna harus bisa membuat dokumen waste dengan baris minus saja: barang, jumlah, satuan, alasan, dan catatan. | Must | |
| FR-WRH-INV-ADJ-004 | Baris barang yang dilacak kadaluarsa harus memilih batch. Baris plus boleh membuat batch baru dengan nomor batch dan tanggal kadaluarsa. | Must | BR-CORE-INVENTORY-057 |
| FR-WRH-INV-ADJ-005 | Form harus menampilkan stok sistem saat ini dan stok setelah penyesuaian per baris, dalam satuan dasar dan satuan campuran. | Must | Berbeda dengan opname, form ini tidak memakai hitung buta |
| FR-WRH-INV-ADJ-006 | Pembuat harus bisa menyimpan draft, mengubahnya, mengajukan, dan membatalkan dokumen yang belum disetujui. | Must | BR-CORE-INVENTORY-055 |
| FR-WRH-INV-ADJ-007 | Sistem harus memeriksa kecukupan stok dan pembekuan opname saat dokumen diajukan dan saat disetujui. | Must | BR-CORE-INVENTORY-056, BR-WRH-INV-STK-001 |
| FR-WRH-INV-ADJ-008 | Owner harus bisa menyetujui atau menolak dokumen yang diajukan. Penolakan wajib berisi catatan. | Must | BR-WRH-INV-ADJ-001 |
| FR-WRH-INV-ADJ-009 | Saat disetujui, sistem harus membuat mutasi `adjustment` atau `waste` per baris dengan nilainya, dan menerbitkan event, dalam satu transaksi. | Must | BR-CORE-INVENTORY-057 |
| FR-WRH-INV-ADJ-010 | Owner harus melihat daftar dokumen yang menunggu persetujuan beserta total nilainya di dashboard. | Must | |
| FR-WRH-INV-ADJ-011 | Admin harus bisa mengelola daftar alasan per jenis: tambah, ubah nama, nonaktifkan, aktifkan kembali. Alasan sistem tidak bisa diubah. | Must | BR-CORE-INVENTORY-054 |
| FR-WRH-INV-ADJ-012 | Sistem harus menyediakan daftar alasan awal saat instalasi (BR-WRH-INV-ADJ-002). | Must | Di-seed migration |
| FR-WRH-INV-ADJ-013 | Dari daftar batch kadaluarsa (`STK`), pengguna sebaiknya bisa membuat dokumen waste yang sudah terisi batch dan jumlahnya, dengan alasan Kadaluarsa. | Should | |
| FR-WRH-INV-ADJ-014 | Pengguna sebaiknya bisa melampirkan foto ke dokumen, misalnya foto barang rusak. | Could | Batas ukuran dan tipe file |

## 8. Business Rules

Aturan penyesuaian dan waste mengikuti [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 2.13 (BR-CORE-INVENTORY-053 sampai 057), dan aturan area BR-WRH-INV-002, 003, 008, 010, dan 011. Konfigurasi dan aturan khusus sistem warehouse:

| ID | Aturan | Contoh |
|---|---|---|
| BR-WRH-INV-ADJ-001 | Penyesuaian dan waste **wajib disetujui owner** (INV6, BR-WRH-INV-010). Di role bawaan hanya Owner yang memegang `inventory.stock_adjustment.approve`. Dokumen yang dibuat owner sendiri tetap melalui langkah persetujuan dan tercatat di audit. | |
| BR-WRH-INV-ADJ-002 | Alasan awal saat instalasi. **Penyesuaian:** Salah input, Barang ditemukan, Barang hilang, Lainnya. **Waste:** Rusak, Kadaluarsa, Pecah atau tumpah, Sampel atau promosi, Lainnya. Alasan "Lainnya" wajib disertai catatan. | |
| BR-WRH-INV-ADJ-003 | Usulan nomor dokumen: `ADJ-YYMM-NNNN` untuk penyesuaian dan `WST-YYMM-NNNN` untuk waste, nomor urut per bulan. | `WST-2701-0003` |

### Contoh nilai

Susu UHT: stok 26 `pcs`, nilai Rp476.667 (rata-rata Rp18.333,35). Waste 2 `pcs` alasan Rusak disetujui: nilai keluar = 2 × 476.667 ÷ 26 = 36.666,69, dibulatkan **Rp36.667**. Stok menjadi 24 `pcs`, nilai Rp440.000 (BR-CORE-INVENTORY-033).

## 9. Non-Functional Requirements

Mengikuti NFR area (NFR-WRH-INV-001 sampai 007) dan [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 3.

| ID | Kategori | Requirement |
|---|---|---|
| NFR-WRH-INV-ADJ-001 | Audit | Pengajuan, persetujuan, penolakan (dengan catatan), dan pembatalan tercatat dengan pelaku dan waktu (NFR-WRH-INV-004). |
| NFR-WRH-INV-ADJ-002 | Keamanan | Lampiran foto maksimal 5 MB per file, tipe gambar saja, disimpan di penyimpanan yang hanya bisa diakses pengguna dengan permission lihat. |

## 10. Role dan Permission

Permission modul `inventory`: [spek modul](../../../../../architecture/modules/inventory.md) bagian 5. Permission role bawaan sistem warehouse (BR-WRH-OFC-ROL-001) untuk fitur ini:

| Aksi | Permission | Staf gudang | Purchasing | Admin penjualan | Finance | Admin | Owner |
|---|---|---|---|---|---|---|---|
| Lihat penyesuaian dan waste | `inventory.stock_adjustment.view` | ✅ | ✅ | ❌ | ✅ | ❌ | ✅ |
| Buat, ubah, ajukan, batalkan | `inventory.stock_adjustment.manage` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ |
| Setujui atau tolak | `inventory.stock_adjustment.approve` | ❌ | ❌ | ❌ | ❌ | ❌ | ✅ |
| Lihat nilai | `inventory.stock_value.view` | ❌ | ✅ | ❌ | ✅ | ❌ | ✅ |
| Kelola daftar alasan | `inventory.adjustment_reason.manage` | ❌ | ❌ | ❌ | ❌ | ✅ | ✅ |

## 11. Data dan Integrasi

### 11.1 Entitas Data Utama

Penyesuaian, baris, dan alasan: [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 4. Dokumen berscope company + lokasi (gudang); alasan berscope company.

### 11.2 Event yang Diterbitkan dan Dikonsumsi

| Event | Arah | Modul lawan | Keterangan |
|---|---|---|---|
| `inventory.stock_moved` | Terbit | `finance` | Mutasi `adjustment` (selisih persediaan) atau `waste` (beban waste) dan nilainya saat disetujui |

### 11.3 Integrasi Eksternal

Tidak ada.

## 12. Laporan

| Laporan | Isi | Filter | Pengguna |
|---|---|---|---|
| Rekap waste | Jumlah dan nilai waste per barang, kategori, dan alasan | Periode, alasan, kategori | Owner, finance |
| Rekap penyesuaian | Penyesuaian plus dan minus per barang dan alasan | Periode, alasan | Owner, finance |
| Dokumen menunggu persetujuan | Dokumen `submitted`, umur, nilai | - | Owner |

## 13. Edge Case dan Penanganan Error

| Situasi | Perilaku yang diharapkan |
|---|---|
| Waste melebihi stok saat diajukan | Ditolak dengan stok tersedia saat ini |
| Stok berkurang antara pengajuan dan persetujuan | Persetujuan ditolak sistem (BR-CORE-INVENTORY-056); pembuat membuat dokumen baru atau membatalkan |
| Barang sedang dibekukan opname | Pengajuan dan persetujuan ditolak dengan nomor opname |
| Penyesuaian plus untuk barang yang belum pernah punya nilai | Nilai Rp0 dan ditandai di laporan (BR-CORE-INVENTORY-034) |
| Barang yang sama muncul di dua baris | Boleh, jika batch atau alasan berbeda; diperiksa sebagai total terhadap stok |
| Penyesuaian minus pada stok yang direservasi pesanan | Diperbolehkan selama stok fisik cukup; stok tersedia bisa menjadi negatif dan barang masuk daftar tindak lanjut (`STK`) |
| Dokumen yang sudah disetujui ternyata salah | Tidak bisa diubah; dibuat penyesuaian baru yang membalik dengan alasan Salah input |

## 14. Acceptance Criteria

- [ ] Penyesuaian plus dan minus serta waste minus bisa dibuat dengan alasan dari daftar.
- [ ] Alasan "Lainnya" tanpa catatan ditolak.
- [ ] Hanya owner yang bisa menyetujui atau menolak; penolakan wajib berisi catatan.
- [ ] Kecukupan stok dan pembekuan diperiksa saat pengajuan dan persetujuan.
- [ ] Persetujuan membuat mutasi dengan nilai sesuai contoh di bagian 8.
- [ ] Dokumen yang disetujui tidak bisa diubah atau dihapus.
- [ ] Rekap waste per alasan tersedia.

## 15. Dependensi dan Risiko

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | `ITM`, `STK`, dan `OPN` (pembekuan) | Tinggi | Sudah Draft |
| Risiko | Owner terlambat menyetujui, stok sistem tidak mencerminkan barang rusak | Stok tersedia terlalu tinggi | Dashboard dokumen menunggu persetujuan; pertanyaan 1 |
| Risiko | Penyesuaian dipakai untuk menutupi selisih tanpa penyelidikan | Kehilangan tidak terdeteksi | Alasan wajib, rekap per alasan dan pembuat, approval owner |

## 16. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Jika owner tidak sempat menyetujui, apakah perlu wakil (misalnya kepala gudang) atau batas nilai kecil yang tidak butuh approval? | Owner | Terbuka | Usulan: tidak di fase 1; bisa diatur lewat permission jika dibutuhkan |
| 2 | Apakah daftar alasan awal sudah sesuai kebiasaan Yuli? | Manajemen Yuli | Terbuka | |
| 3 | Apakah penyesuaian plus perlu bisa diisi harga pokok sendiri (misalnya barang ditemukan yang belum pernah punya nilai)? | Owner, finance | Terbuka | Usulan: tidak; memakai harga rata-rata |
| 4 | Apakah foto wajib untuk waste di atas nilai tertentu? | Owner | Terbuka | |

## 17. Lampiran

### Contoh dokumen waste

| Barang | Batch | Jumlah | Alasan | Catatan |
|---|---|---|---|---|
| SUS-001 Susu UHT 1 L | B07 | −2 `pcs` | Rusak | Kotak penyok saat dipindah |
| SIR-003 Sirup karamel 750 ml | C21 | −1 `btl` | Pecah atau tumpah | Jatuh dari rak |

Contoh data bukan data client.
