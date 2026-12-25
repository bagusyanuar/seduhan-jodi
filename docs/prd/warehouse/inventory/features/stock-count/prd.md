# PRD Fitur: Stock Opname

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Inventory |
| **Kode ID** | `WRH-INV-OPN` |
| **PRD global area** | [../../prd.md](../../prd.md) |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Approver (client)** | Owner, manajemen Yuli |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2026-12-25 |
| **Fase rilis** | Fase 1 (opname awal wajib sebelum go-live) |
| **Dokumen terkait** | [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 2.12, [Stok dan kartu stok](../stock/prd.md), [Penyesuaian stok dan waste](../stock-adjustment/prd.md), [Integrasi](../../../../integrations.md) alur 5.3, user stories (menyusul) |

> PRD ini mewarisi aturan lintas fitur dari [PRD Inventory](../../prd.md) dan perilaku modul dari [spek modul `inventory`](../../../../../architecture/modules/inventory.md). Di sini hanya yang spesifik untuk sistem warehouse.

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal, dari jawaban INV9 (opname penuh dan parsial dengan pembekuan), hitung buta, dan INV6 (approval owner) |

---

## 1. Latar Belakang dan Masalah

Stok sistem hanya bisa dipercaya jika rutin dicocokkan dengan stok fisik. Selisih muncul karena barang rusak yang tidak dicatat, salah hitung saat penerimaan atau pengiriman, atau kehilangan. Yuli perlu menghitung semua barang secara berkala dan sebagian barang (misalnya kategori bernilai tinggi atau sering selisih) kapan saja, tanpa menghentikan seluruh gudang.

Saat go-live, sistem belum punya stok. Saldo awal setiap barang, beserta nilainya, berasal dari **opname awal** yang dilakukan tepat sebelum sistem dipakai.

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| Saldo awal akurat | Opname awal selesai dan difinalkan sebelum transaksi pertama | Ya |
| Selisih terkendali | Nilai selisih opname dibanding nilai stok | Ditetapkan owner |
| Hasil hitung jujur | Opname yang memakai hitung buta | 100% |
| Opname tidak mengganggu operasional | Lama barang dibekukan per opname parsial | Ditetapkan owner |

## 3. Di Luar Scope (Non-Goals)

- Penghitungan dengan scanner atau aplikasi ponsel khusus: fase berikutnya (INV2). Layar hitung tetap bisa dipakai di tablet (NFR-WRH-INV-001).
- Opname bergilir otomatis (cycle count terjadwal): belum di fase 1, opname parsial dibuat manual.
- Jurnal selisih persediaan: area Finance, dari event `inventory.stock_moved`.
- Penyesuaian di luar opname: fitur `ADJ`.

## 4. Pengguna dan Persona

| Persona | Kebutuhan utama di fitur ini |
|---|---|
| Staf gudang (`GDG`) | Daftar barang yang harus dihitung, input hasil hitung cepat di tablet |
| Finance (`FNC`) | Mereview selisih dan nilainya |
| Owner (`OWN`) | Menyetujui finalisasi opname dan saldo awal |
| Purchasing (`PUR`) | Melihat hasil opname |

## 5. Ringkasan Fitur

| Fitur | Deskripsi singkat | Prioritas | Fase |
|---|---|---|---|
| Opname penuh | Semua barang aktif di gudang | Must | 1 |
| Opname parsial | Barang per kategori atau dipilih satu per satu | Must | 1 |
| Pembekuan barang | Barang yang sedang diopname tidak bisa keluar-masuk | Must | 1 |
| Hitung buta | Staf hanya mengisi hasil hitung | Must | 1 |
| Review selisih dan hitung ulang | Reviewer melihat selisih, meminta hitung ulang | Must | 1 |
| Finalisasi dengan approval owner | Selisih menjadi mutasi stok | Must | 1 |
| Opname awal | Saldo awal jumlah dan nilai saat go-live | Must | 1 |
| Lembar hitung cetak | Daftar barang untuk dihitung di kertas | Should | 1 |
| Impor hasil hitung | Hasil hitung dari file | Could | 1 |

## 6. Alur Pengguna (User Flow)

### 6.1 Opname rutin

```mermaid
flowchart TD
    A[Staf gudang: buat opname penuh atau parsial] --> B[Mulai hitung]
    B --> C[Sistem simpan snapshot dan bekukan barang]
    C --> D[Staf isi hasil hitung tanpa melihat stok sistem]
    D --> E[Ajukan]
    E --> F[Finance/owner review selisih]
    F --> G{Selisih wajar?}
    G -- Tidak --> H[Minta hitung ulang baris tertentu] --> D
    G -- Ya --> I[Owner: finalisasi]
    I --> J[Mutasi selisih opname dibuat, pembekuan dilepas]
    J --> K[Event: stok bergerak ke Finance]
```

### 6.2 Opname awal sebelum go-live

```mermaid
flowchart LR
    A[Master barang siap ITM] --> B[Buat opname awal]
    B --> C[Hitung fisik + isi harga pokok per satuan]
    C --> D[Owner review jumlah dan nilai]
    D --> E[Finalisasi: saldo awal dan nilai stok terbentuk]
    E --> F[Transaksi pertama boleh dibuat]
```

## 7. Functional Requirements

| ID | Requirement | Prioritas | Catatan |
|---|---|---|---|
| FR-WRH-INV-OPN-001 | Pengguna harus bisa melihat daftar opname dengan filter status, jenis (penuh, parsial, awal), dan periode. | Must | |
| FR-WRH-INV-OPN-002 | Staf gudang harus bisa membuat opname penuh (semua barang aktif) atau parsial (pilih kategori dan/atau barang), dengan catatan. | Must | BR-CORE-INVENTORY-043 |
| FR-WRH-INV-OPN-003 | Sistem harus menolak barang yang sedang ada di opname lain yang belum selesai, dengan nomor opname tersebut. | Must | BR-CORE-INVENTORY-043 |
| FR-WRH-INV-OPN-004 | Saat opname dimulai, sistem harus menyimpan snapshot stok sistem per barang dan batch, dan membekukan barang itu. | Must | BR-CORE-INVENTORY-044, 045 |
| FR-WRH-INV-OPN-005 | Selama dibekukan, dokumen yang mengubah stok barang itu (penerimaan, pengiriman, penyesuaian, waste, retur) harus ditolak saat dibuat, dengan nomor opname yang membekukannya. | Must | BR-WRH-INV-OPN-001 |
| FR-WRH-INV-OPN-006 | Layar hitung harus menampilkan barang, satuan, dan batch (untuk barang yang dilacak kadaluarsa), tanpa stok sistem atau selisih. | Must | Hitung buta, BR-CORE-INVENTORY-047 |
| FR-WRH-INV-OPN-007 | Staf harus bisa mengisi hasil hitung dalam satuan mana pun milik barang, dalam beberapa entri yang dijumlahkan. | Must | BR-CORE-INVENTORY-048 |
| FR-WRH-INV-OPN-008 | Staf harus bisa menambah batch yang ditemukan tapi tidak ada di sistem, dengan nomor batch dan tanggal kadaluarsa. | Must | BR-CORE-INVENTORY-049 |
| FR-WRH-INV-OPN-009 | Layar hitung harus bisa mencari barang (kode, nama, barcode), menandai baris yang sudah dan belum dihitung, dan menyimpan hasil per baris tanpa menunggu seluruh opname selesai. | Must | Beberapa staf menghitung bersamaan |
| FR-WRH-INV-OPN-010 | Sistem harus menolak pengajuan jika masih ada baris yang belum diisi. | Must | |
| FR-WRH-INV-OPN-011 | Reviewer harus melihat per baris: snapshot, hasil hitung, selisih jumlah (satuan dasar dan satuan campuran), dan nilai selisih (dengan permission nilai stok), serta total nilai selisih plus dan minus. | Must | |
| FR-WRH-INV-OPN-012 | Reviewer harus bisa meminta hitung ulang baris tertentu dengan catatan. Opname kembali ke status `counting` untuk baris itu saja. | Must | BR-CORE-INVENTORY-050 |
| FR-WRH-INV-OPN-013 | Owner harus bisa memfinalkan opname yang diajukan. Sistem membuat mutasi selisih opname, melepas pembekuan, dan menerbitkan event, dalam satu transaksi. | Must | BR-CORE-INVENTORY-051 |
| FR-WRH-INV-OPN-014 | Pembuat atau owner harus bisa membatalkan opname yang belum difinalkan, dengan alasan. Pembekuan dilepas dan tidak ada mutasi. | Must | |
| FR-WRH-INV-OPN-015 | Owner harus bisa membuat opname awal untuk barang yang belum pernah punya mutasi. Setiap baris wajib berisi hasil hitung dan harga pokok per satuan. | Must | BR-CORE-INVENTORY-052 |
| FR-WRH-INV-OPN-016 | Opname awal sebaiknya bisa diisi dari file template (barang, batch, kadaluarsa, jumlah, harga pokok). | Should | NFR-WRH-INV-007 |
| FR-WRH-INV-OPN-017 | Pengguna sebaiknya bisa mencetak lembar hitung (tanpa stok sistem) untuk opname yang sedang berjalan. | Should | |
| FR-WRH-INV-OPN-018 | Hasil hitung sebaiknya bisa diimpor dari file dengan format lembar hitung. | Could | |
| FR-WRH-INV-OPN-019 | Opname yang sudah difinalkan harus menampilkan siapa menghitung, siapa mereview, siapa memfinalkan, dan riwayat hitung ulang per baris. | Must | NFR-WRH-INV-004 |

## 8. Business Rules

Aturan opname mengikuti [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 2.12 (BR-CORE-INVENTORY-043 sampai 052), dan aturan area BR-WRH-INV-002, 003, dan 008. Konfigurasi dan aturan khusus sistem warehouse:

| ID | Aturan | Contoh |
|---|---|---|
| BR-WRH-INV-OPN-001 | Sistem warehouse **membekukan** barang selama opname (konfigurasi BR-CORE-INVENTORY-045, INV9). | Opname parsial kategori Susu berjalan: pengiriman berisi susu UHT ditolak, pengiriman berisi gula tetap bisa. |
| BR-WRH-INV-OPN-002 | Sistem warehouse memakai **hitung buta** (konfigurasi BR-CORE-INVENTORY-047). | |
| BR-WRH-INV-OPN-003 | Finalisasi opname, termasuk opname awal, **wajib disetujui owner** (INV6). Di role bawaan hanya Owner yang memegang `inventory.stock_count.approve`. | |
| BR-WRH-INV-OPN-004 | Opname awal boleh dibuat lebih dari sekali (susulan) untuk barang yang terlewat, selama barang itu belum punya mutasi. Barang yang terlewat tapi sudah punya mutasi (misalnya sudah diterima lewat `RCV`) dikoreksi lewat opname biasa. | Kategori Kemasan terlewat di opname awal: dibuat opname awal kedua khusus kategori itu. |
| BR-WRH-INV-OPN-005 | Usulan nomor dokumen: `OPN-YYMM-NNNN`, nomor urut per bulan. | `OPN-2701-0001` |

## 9. Non-Functional Requirements

Mengikuti NFR area (NFR-WRH-INV-001 sampai 007) dan [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 3.

| ID | Kategori | Requirement |
|---|---|---|
| NFR-WRH-INV-OPN-001 | Kegunaan | Layar hitung dirancang untuk tablet landscape: target sentuh besar, pencarian di atas, satu baris per barang atau batch. |
| NFR-WRH-INV-OPN-002 | Konkurensi | Beberapa staf bisa mengisi baris berbeda di opname yang sama bersamaan. Jika dua staf mengisi baris yang sama, isian kedua ditolak dan staf melihat isian pertama. |
| NFR-WRH-INV-OPN-003 | Data | Hasil hitung tersimpan per baris saat diisi, sehingga koneksi putus tidak menghilangkan baris yang sudah tersimpan (NFR-WRH-INV-002). |
| NFR-WRH-INV-OPN-004 | Performa | Finalisasi opname penuh dengan jumlah barang sesuai INV1 selesai dalam < 30 detik. |

## 10. Role dan Permission

Permission modul `inventory`: [spek modul](../../../../../architecture/modules/inventory.md) bagian 5. Permission role bawaan sistem warehouse (BR-WRH-OFC-ROL-001) untuk fitur ini:

| Aksi | Permission | Staf gudang | Purchasing | Admin penjualan | Finance | Admin | Owner |
|---|---|---|---|---|---|---|---|
| Lihat opname | `inventory.stock_count.view` | ✅ | ✅ | ❌ | ✅ | ❌ | ✅ |
| Buat, isi hasil hitung, ajukan, batalkan | `inventory.stock_count.manage` | ✅ | ❌ | ❌ | ❌ | ❌ | ✅ |
| Lihat stok sistem dan selisih, minta hitung ulang | `inventory.stock_count.review` | ❌ | ❌ | ❌ | ✅ | ❌ | ✅ |
| Lihat nilai selisih | `inventory.stock_value.view` | ❌ | ✅ | ❌ | ✅ | ❌ | ✅ |
| Finalisasi opname dan opname awal | `inventory.stock_count.approve` | ❌ | ❌ | ❌ | ❌ | ❌ | ✅ |

Staf gudang tidak memegang permission review, sehingga hitung buta tetap berlaku untuk mereka.

## 11. Data dan Integrasi

### 11.1 Entitas Data Utama

Stock opname, baris, dan riwayat hitung: [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 4. Berscope company + lokasi (gudang).

### 11.2 Event yang Diterbitkan dan Dikonsumsi

| Event | Arah | Modul lawan | Keterangan |
|---|---|---|---|
| `inventory.stock_moved` | Terbit | `finance` | Mutasi `count_adjustment` dan nilainya saat opname difinalkan; untuk opname awal, saldo awal persediaan |

Pembekuan dibaca `procurement` dan `distribution` lewat interface baca modul `inventory` (BR-CORE-INVENTORY-045), bukan lewat event.

### 11.3 Integrasi Eksternal

Tidak ada.

## 12. Laporan

| Laporan | Isi | Filter | Pengguna |
|---|---|---|---|
| Hasil opname | Per baris: snapshot, hitung, selisih jumlah dan nilai; total | Opname | Finance, owner |
| Rekap selisih opname | Selisih per barang dan kategori dari beberapa opname | Periode, kategori | Owner, finance |
| Barang sering selisih | Barang dengan selisih di beberapa opname terakhir | Periode | Owner |

## 13. Edge Case dan Penanganan Error

| Situasi | Perilaku yang diharapkan |
|---|---|
| Penerimaan barang datang saat barangnya dibekukan | Penerimaan ditolak; staf menunda pencatatan sampai opname difinalkan, atau barang dihitung terpisah dan dicatat setelahnya (pertanyaan 2) |
| Event pengiriman yang dibuat sebelum pembekuan baru diproses setelah snapshot | Mutasi tetap dicatat; selisih dihitung sesuai BR-CORE-INVENTORY-046 sehingga tidak dihitung dua kali |
| Barang tidak ditemukan sama sekali saat dihitung | Diisi 0 secara eksplisit |
| Batch di sistem tidak ditemukan secara fisik | Baris batch diisi 0 |
| Barang dinonaktifkan selama opname | Tidak bisa, karena barang masih punya stok (BR-CORE-INVENTORY-005) atau sedang dibekukan |
| Opname dibiarkan lama di status `counting` | Dashboard menampilkan opname yang berjalan lebih dari batas hari (pertanyaan 3) |
| Opname awal untuk barang yang sudah punya mutasi | Baris ditolak; barang itu masuk opname biasa |
| Harga pokok opname awal tidak diisi | Pengajuan ditolak |
| Finalisasi gagal di tengah | Seluruh finalisasi dibatalkan (satu transaksi), status tetap `submitted` |

## 14. Acceptance Criteria

- [ ] Opname penuh dan parsial bisa dibuat; barang yang sedang diopname tidak bisa masuk opname lain.
- [ ] Barang yang dibekukan tidak bisa dipakai di dokumen baru yang mengubah stok.
- [ ] Staf gudang tidak melihat stok sistem atau selisih di layar hitung, lembar cetak, maupun API.
- [ ] Hasil hitung bisa diisi dalam beberapa satuan dan dijumlahkan dengan benar.
- [ ] Reviewer bisa meminta hitung ulang, dan riwayat hitung tersimpan.
- [ ] Finalisasi hanya bisa dilakukan owner, membuat mutasi sebesar selisih, dan melepas pembekuan.
- [ ] Opname awal membentuk saldo dan nilai stok sesuai contoh BR-CORE-INVENTORY-052.
- [ ] Pembatalan melepas pembekuan tanpa membuat mutasi.

## 15. Dependensi dan Risiko

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | `ITM` dan `STK` | Tinggi | Sudah Draft |
| Dependensi | Pemeriksaan pembekuan di `RCV`, `RTN`, dan Distribution | Tinggi | Dicantumkan sebagai requirement di PRD fitur itu |
| Risiko | Opname penuh membekukan semua barang terlalu lama | Operasional gudang berhenti | Opname penuh dijadwalkan di luar jam kirim; opname parsial untuk pengecekan rutin |
| Risiko | Harga pokok opname awal tidak akurat | Nilai stok dan HPP awal salah | Harga pokok diambil dari harga beli terakhir dan direview owner; nilai awal bisa dikoreksi lewat penyesuaian nilai (pertanyaan 4) |
| Risiko | Hitung buta memperlambat opname | Opname lebih lama | Pencarian dan barcode di layar hitung; hitung ulang hanya baris yang diminta |

## 16. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Seberapa sering opname penuh dilakukan (bulanan, triwulan, tahunan)? | Manajemen Yuli | Terbuka | Tidak mengubah desain; untuk jadwal operasional |
| 2 | Jika barang datang saat barangnya sedang diopname, apa prosedurnya: ditahan dulu, atau dicatat setelah finalisasi? | Manajemen Yuli | Terbuka | |
| 3 | Berapa lama opname boleh berjalan sebelum diingatkan? | Owner | Terbuka | Usulan: 2 hari |
| 4 | Jika harga pokok di opname awal ternyata salah setelah difinalkan, apakah perlu fitur koreksi nilai tanpa mengubah jumlah? | Owner, finance | Terbuka | |
| 5 | Kapan opname awal dilakukan relatif terhadap go-live, dan siapa yang menghitung? | Owner, manajemen Yuli | Terbuka | Usulan: hari terakhir sebelum go-live, setelah semua pengiriman hari itu |

## 17. Lampiran

### Contoh hasil opname parsial (kategori Susu, tampilan reviewer)

| Barang | Batch | Snapshot | Hitung | Selisih | Satuan campuran | Nilai selisih |
|---|---|---|---|---|---|---|
| SUS-001 Susu UHT 1 L | A12 | 48 | 48 | 0 | 0 | Rp0 |
| SUS-001 Susu UHT 1 L | B07 | 72 | 69 | −3 | −3 pcs | −Rp55.000 |
| SUS-002 Susu kental manis | - | 240 | 241 | +1 | +1 pcs | Rp9.500 |

Nilai selisih memakai harga rata-rata saat finalisasi. Contoh data bukan data client.
