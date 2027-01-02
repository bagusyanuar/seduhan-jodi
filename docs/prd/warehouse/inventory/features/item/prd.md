# PRD Fitur: Barang dan Satuan

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Inventory |
| **Kode ID** | `WRH-INV-ITM` |
| **PRD global area** | [../../prd.md](../../prd.md) |
| **Status** | Draft |
| **Versi** | 0.3 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Approver (client)** | Owner, manajemen Yuli |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2027-01-02 |
| **Fase rilis** | Fase 1 |
| **Dokumen terkait** | [spek modul `inventory`](../../../../../architecture/modules/inventory.md), [Glossary bagian 7](../../../../glossary.md#7-inventory-stok-dan-resep), [Role dan permission](../../../office/features/role/prd.md), [user stories](./user-stories.md) |

> PRD ini mewarisi aturan lintas fitur dari [PRD Inventory](../../prd.md) dan perilaku modul dari [spek modul `inventory`](../../../../../architecture/modules/inventory.md). Di sini hanya yang spesifik untuk sistem warehouse.

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal, dari jawaban INV2, INV3, INV4, dan G8 (kadaluarsa) |
| 0.2 | 2027-01-02 | Developer sistem warehouse | Tautan ke user stories |
| 0.3 | 2027-01-02 | Developer sistem warehouse | Keputusan desain: satuan awal diisi perintah setup, permission bawaan barang dan kategori, permission ekspor, stok minimum dan barcode diisi setelah barang tersimpan |

---

## 1. Latar Belakang dan Masalah

Semua fitur Yuli (PO, penerimaan, stok, pengiriman ke customer) bergantung pada master barang yang benar. Yuli membeli dari supplier dalam kemasan besar (misalnya karton) dan menjual ke customer dalam kemasan yang sama atau lebih kecil (misalnya per pcs). Tanpa satuan dan konversi yang tepat, stok dan nilai stok salah sejak awal.

Beberapa barang Yuli (susu, sirup) punya tanggal kadaluarsa yang perlu dilacak, sementara barang lain (gula, kemasan) tidak. Gudang belum memakai scanner, tapi kode barcode kemasan perlu disimpan supaya pemindaian bisa ditambahkan nanti tanpa input ulang.

Cara Yuli mencatat barang saat ini (Excel, buku, atau belum ada) belum diketahui (pertanyaan INV14).

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| Master barang siap sebelum go-live | Barang aktif Yuli yang sudah terdaftar lengkap dengan satuan dan konversi | 100% sebelum opname awal |
| Konversi satuan benar | Selisih stok akibat konversi salah di opname pertama | 0 kejadian |
| Input cepat | Waktu mendaftarkan satu barang dengan 2 satuan | < 2 menit |

## 3. Di Luar Scope (Non-Goals)

- **Harga jual dan daftar harga customer** (termasuk harga khusus untuk Seduhan Jodi): area Distribution.
- **Harga beli, satuan beli per supplier, dan kode barang di supplier**: fitur `SUP`.
- **Saldo stok, mutasi, kartu stok, dan peringatan stok minimum**: fitur `STK`. Fitur ini hanya menyimpan angka stok minimum.
- **Pencatatan batch dan kadaluarsa saat barang masuk dan keluar**: fitur `RCV`, `STK`, dan Distribution. Fitur ini hanya menyimpan penanda lacak kadaluarsa.
- **Pemindaian barcode** dengan scanner atau kamera: fase berikutnya (INV2).
- **Resep dan barang setengah jadi**: hanya sistem cafe.
- Foto barang dan atribut tambahan (merek, ukuran): belum dibutuhkan (pertanyaan 4).
- Kategori bertingkat: Yuli memakai kategori satu level (INV3).

## 4. Pengguna dan Persona

| Persona | Kebutuhan utama di fitur ini |
|---|---|
| Admin sistem (`ADM`) | Mendaftarkan dan merapikan barang, satuan, kategori; impor data awal |
| Purchasing (`PUR`) | Mencari barang dan satuannya saat membuat PO; mungkin juga mengelola barang (INV5) |
| Staf gudang (`GDG`) | Melihat satuan dan konversi saat menerima dan menghitung barang |
| Admin penjualan | Melihat barang dan satuan jual saat membuat pesanan customer |
| Finance (`FNC`), Owner (`OWN`) | Melihat daftar barang |

## 5. Ringkasan Fitur

| Fitur | Deskripsi singkat | Prioritas | Fase |
|---|---|---|---|
| Daftar dan detail barang | Cari, filter kategori dan status, pagination | Must | 1 |
| Buat dan ubah barang | Kode, nama, kategori, satuan dasar, satuan tambahan dan konversi, satuan beli dan jual bawaan | Must | 1 |
| Nonaktifkan, aktifkan kembali, hapus | Sesuai pemakaian barang | Must | 1 |
| Kategori barang | Daftar satu level | Must | 1 |
| Daftar satuan | Satuan milik company, penanda boleh desimal | Must | 1 |
| Barcode | Beberapa barcode per barang, terikat satuan | Should | 1 |
| Lacak kadaluarsa | Penanda per barang | Must | 1 |
| Stok minimum | Angka per barang untuk gudang | Must | 1 |
| Impor barang dari file | Template Excel/CSV untuk data awal | Should | 1 |
| Lookup barang | Pilihan barang di dokumen lain | Must | 1 |

## 6. Alur Pengguna (User Flow)

### 6.1 Mendaftarkan barang

```mermaid
flowchart TD
    A[Admin: Tambah barang] --> B[Isi kode, nama, kategori]
    B --> C[Pilih satuan dasar]
    C --> D{Ada kemasan lain?}
    D -- Ya --> E[Tambah satuan + faktor konversi]
    E --> D
    D -- Tidak --> F[Pilih satuan beli dan jual bawaan]
    F --> G[Atur lacak kadaluarsa]
    G --> H[Simpan]
    H --> I{Valid?}
    I -- Tidak --> B
    I -- Ya --> J[Barang aktif, bisa dipakai di PO dan pesanan]
    J -.-> K[Isi stok minimum dan barcode di halaman barang]
```

### 6.2 Isi kemasan dari supplier berubah

```mermaid
flowchart LR
    A[Karton isi 12 berubah jadi isi 24] --> B{Satuan ktn sudah dipakai di dokumen?}
    B -- Belum --> C[Ubah faktor konversi]
    B -- Sudah --> D[Tambah satuan baru faktor 24]
    D --> E[Nonaktifkan satuan lama]
    E --> F[Perbarui satuan beli bawaan]
```

### 6.3 Data awal

```mermaid
flowchart LR
    A[Unduh template] --> B[Isi di Excel]
    B --> C[Unggah file]
    C --> D[Sistem validasi semua baris]
    D -- Ada error --> E[Tampilkan error per baris, tidak ada yang disimpan]
    E --> B
    D -- Semua valid --> F[Pratinjau] --> G[Konfirmasi: semua barang disimpan]
```

## 7. Functional Requirements

| ID | Requirement | Prioritas | Catatan |
|---|---|---|---|
| FR-WRH-INV-ITM-001 | Pengguna harus bisa melihat daftar barang dengan pencarian (kode, nama, barcode), filter kategori dan status (aktif, nonaktif), sort, dan pagination dari server. | Must | NFR-WRH-INV-006 |
| FR-WRH-INV-ITM-002 | Daftar barang harus menampilkan kode, nama, kategori, satuan dasar, satuan tambahan beserta konversinya, penanda lacak kadaluarsa, dan status. | Must | |
| FR-WRH-INV-ITM-003 | Admin harus bisa membuat barang dengan kode, nama, kategori (opsional), satuan dasar, dan deskripsi (opsional). Tipe barang otomatis `merchandise`. | Must | BR-WRH-INV-ITM-001 |
| FR-WRH-INV-ITM-004 | Admin harus bisa menambah, mengubah, menonaktifkan, dan menghapus satuan tambahan barang dengan faktor konversi ke satuan dasar, sesuai BR-CORE-INVENTORY-010 sampai 014. | Must | |
| FR-WRH-INV-ITM-005 | Form barang harus menampilkan arti konversi dalam kalimat saat faktor diisi, misalnya "1 ktn = 12 pcs". | Must | Mencegah salah arah konversi |
| FR-WRH-INV-ITM-006 | Admin harus bisa memilih satuan beli bawaan dan satuan jual bawaan dari satuan barang itu. | Must | BR-CORE-INVENTORY-015 |
| FR-WRH-INV-ITM-007 | Admin harus bisa mengubah data barang. Satuan dasar dan faktor konversi yang sudah dipakai dikunci, dengan keterangan alasannya di form. | Must | BR-CORE-INVENTORY-013, 014 |
| FR-WRH-INV-ITM-008 | Admin harus bisa menonaktifkan dan mengaktifkan kembali barang. | Must | BR-CORE-INVENTORY-004, 005 |
| FR-WRH-INV-ITM-009 | Admin harus bisa menghapus barang yang belum pernah dipakai di dokumen atau mutasi. Untuk barang yang sudah dipakai, tombol hapus diganti nonaktifkan. | Must | BR-CORE-INVENTORY-003 |
| FR-WRH-INV-ITM-010 | Admin harus bisa mengelola kategori barang: buat, ubah nama, nonaktifkan, aktifkan kembali. | Must | BR-CORE-INVENTORY-006, 007 |
| FR-WRH-INV-ITM-011 | Admin harus bisa mengelola daftar satuan: buat, ubah nama, atur penanda boleh desimal, nonaktifkan, aktifkan kembali. | Must | BR-CORE-INVENTORY-008, 016 |
| FR-WRH-INV-ITM-012 | Sistem harus menyediakan daftar satuan awal saat instalasi (BR-WRH-INV-ITM-003), yang bisa ditambah admin. | Must | Diisi perintah setup |
| FR-WRH-INV-ITM-013 | Admin sebaiknya bisa menambah dan menghapus barcode barang, masing-masing terikat ke satu satuan barang itu. | Should | BR-CORE-INVENTORY-017 |
| FR-WRH-INV-ITM-014 | Admin harus bisa mengatur penanda lacak kadaluarsa per barang, selama stok barang itu nol. | Must | BR-CORE-INVENTORY-019, 020 |
| FR-WRH-INV-ITM-015 | Admin harus bisa mengisi stok minimum barang untuk gudang Yuli, dalam satuan dasar atau satuan tambahan yang dikonversi ke satuan dasar saat disimpan. | Must | BR-CORE-INVENTORY-021, BR-WRH-INV-ITM-002 |
| FR-WRH-INV-ITM-016 | Admin sebaiknya bisa mengimpor barang (termasuk satuan tambahan, kategori, barcode, stok minimum) dari file template. Impor bersifat semua-atau-tidak: jika ada baris tidak valid, tidak ada yang disimpan dan error ditampilkan per baris. | Should | NFR-WRH-INV-007 |
| FR-WRH-INV-ITM-017 | Admin sebaiknya bisa mengekspor daftar barang ke file dengan format yang sama dengan template impor. | Should | |
| FR-WRH-INV-ITM-018 | Sistem harus menyediakan lookup barang aktif untuk dokumen lain, dengan pencarian kode, nama, atau barcode. | Must | NFR-CORE-INVENTORY-004 |
| FR-WRH-INV-ITM-019 | Halaman detail barang harus menampilkan riwayat perubahan (siapa, kapan, nilai sebelum dan sesudah). | Should | NFR-CORE-INVENTORY-002 |

## 8. Business Rules

Aturan barang, kategori, satuan, barcode, kadaluarsa, dan stok minimum mengikuti [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 2 (BR-CORE-INVENTORY-001 sampai 021), dan aturan area BR-WRH-INV-001, 005, dan 007. Aturan khusus sistem warehouse:

| ID | Aturan | Contoh |
|---|---|---|
| BR-WRH-INV-ITM-001 | Sistem warehouse hanya mengizinkan tipe barang `merchandise` (konfigurasi BR-CORE-INVENTORY-002), karena Yuli membeli dan menjual tanpa mengolah. Pilihan tipe tidak ditampilkan di form. | |
| BR-WRH-INV-ITM-002 | Sistem warehouse punya satu lokasi (gudang, BR-WRH-INV-004), sehingga stok minimum diisi sebagai satu angka per barang di form barang. | Susu UHT: stok minimum 10 `ktn` disimpan sebagai 120 `pcs`. |
| BR-WRH-INV-ITM-003 | Satuan awal saat instalasi: `pcs` (pcs), `ktn` (karton), `pak` (pak), `dus` (dus), `bks` (bungkus), `btl` (botol), `klg` (kaleng), `sak` (sak), `gr` (gram, boleh desimal), `kg` (kilogram, boleh desimal), `ml` (mililiter, boleh desimal), `ltr` (liter, boleh desimal). Satuan tanpa keterangan tidak boleh desimal. | |
| BR-WRH-INV-ITM-004 | Usulan: satuan dasar barang adalah **kemasan terkecil yang dijual atau dihitung** di gudang, bukan satuan isi. Ini panduan di form dan template impor, tidak dipaksa sistem. | Susu UHT 1 liter: satuan dasar `pcs` (kotak), bukan `ml`. Gula curah dijual per kg: satuan dasar `kg`. |

## 9. Non-Functional Requirements

Mengikuti NFR area (NFR-WRH-INV-001 sampai 007) dan [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 3.

| ID | Kategori | Requirement |
|---|---|---|
| NFR-WRH-INV-ITM-001 | Performa | Impor file sampai 2.000 baris selesai divalidasi dalam 30 detik. Angka disesuaikan setelah INV1 dan INV14 terjawab. |
| NFR-WRH-INV-ITM-002 | Keamanan | File impor dibatasi ukuran (maksimal 5 MB) dan tipe (`.xlsx`, `.csv`), tidak disimpan setelah impor selesai. |

## 10. Role dan Permission

Permission modul `inventory`: [spek modul](../../../../../architecture/modules/inventory.md) bagian 5. Permission role bawaan sistem warehouse (BR-WRH-OFC-ROL-001) untuk fitur ini, ❓ belum dikonfirmasi (INV5). Bawaan sementara: barang dan kategori hanya dikelola Owner dan Admin; role lain bisa diberi lewat role custom.

| Aksi | Permission | Staf gudang | Purchasing | Admin penjualan | Finance | Admin | Owner |
|---|---|---|---|---|---|---|---|
| Lihat barang, kategori, satuan | `inventory.item.view` | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| Buat, ubah, nonaktifkan, hapus barang | `inventory.item.manage` | ❌ | ❌ | ❌ | ❌ | ✅ | ✅ |
| Impor barang | `inventory.item.import` | ❌ | ❌ | ❌ | ❌ | ✅ | ✅ |
| Kelola kategori | `inventory.item_category.manage` | ❌ | ❌ | ❌ | ❌ | ✅ | ✅ |
| Kelola daftar satuan | `inventory.uom.manage` | ❌ | ❌ | ❌ | ❌ | ✅ | ✅ |
| Atur stok minimum | `inventory.min_stock.manage` | ❌ | ✅ | ❌ | ❌ | ✅ | ✅ |
| Ekspor daftar barang | `inventory.item.view` | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| Lookup barang | (login) | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |

## 11. Data dan Integrasi

### 11.1 Entitas Data Utama

Satuan, kategori, barang, satuan barang, barcode, dan pengaturan per lokasi: [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 4. Semua berscope company. Pengaturan per lokasi di sistem warehouse hanya punya satu baris per barang (gudang).

### 11.2 Event yang Diterbitkan dan Dikonsumsi

Tidak ada. Fitur `SUP`, `PRC`, `RCV`, `STK`, dan Distribution memakai barang lewat lookup dan interface modul `inventory`.

### 11.3 Integrasi Eksternal

Tidak ada di fase 1. Di fase 2, barang Yuli dihubungkan ke barang Seduhan Jodi lewat mapping barang supplier di sistem cafe, bukan lewat master bersama (ADR-0010).

## 12. Laporan

| Laporan | Isi | Filter | Pengguna |
|---|---|---|---|
| Daftar barang | Kode, nama, kategori, satuan dan konversi, barcode, stok minimum, lacak kadaluarsa, status | Kategori, status | Admin, purchasing, owner |

## 13. Edge Case dan Penanganan Error

| Situasi | Perilaku yang diharapkan |
|---|---|
| Kode barang sudah dipakai, termasuk oleh barang nonaktif | Ditolak: "Kode barang sudah terdaftar", dengan tautan ke barang itu |
| Nama barang sama dengan barang lain | Boleh, tapi form menampilkan peringatan |
| Faktor konversi 0, negatif, atau lebih dari 4 desimal | Ditolak dengan pesan di field |
| Satuan yang sama ditambahkan dua kali di satu barang | Ditolak |
| Barcode sudah dipakai barang lain | Ditolak dengan nama barang pemiliknya |
| Mengubah faktor konversi satuan yang sudah dipakai | Field terkunci, dengan saran menambah satuan baru (alur 6.2) |
| Menonaktifkan satuan yang menjadi satuan beli atau jual bawaan | Ditolak sampai satuan bawaan diganti |
| Menonaktifkan barang yang masih punya stok | Ditolak dengan saldo stok saat ini (BR-CORE-INVENTORY-005) |
| Mengubah lacak kadaluarsa saat stok tidak nol | Ditolak dengan saldo stok saat ini (BR-CORE-INVENTORY-020) |
| Stok minimum diisi 2,5 dalam satuan `ktn` | Ditolak karena `ktn` tidak boleh desimal (BR-CORE-INVENTORY-012) |
| File impor berisi kode duplikat di dalam file | Semua baris duplikat ditandai error, tidak ada yang disimpan |
| Dua admin mengubah barang yang sama bersamaan | Simpan kedua ditolak karena data sudah berubah; admin memuat ulang dan mengulang perubahannya |

## 14. Acceptance Criteria

- [ ] Admin bisa membuat barang dengan satuan dasar dan satuan tambahan, dan form menampilkan arti konversinya.
- [ ] Kode barang dan barcode duplikat ditolak.
- [ ] Satuan dasar dan faktor konversi terkunci setelah dipakai di dokumen.
- [ ] Barang yang sudah dipakai tidak bisa dihapus, hanya dinonaktifkan, dan barang nonaktif tidak muncul di lookup.
- [ ] Jumlah desimal ditolak untuk satuan yang tidak boleh desimal.
- [ ] Penanda lacak kadaluarsa hanya bisa diubah saat stok nol.
- [ ] Stok minimum yang diisi dalam satuan tambahan tersimpan dalam satuan dasar.
- [ ] Impor dengan satu baris tidak valid tidak menyimpan apa pun dan menampilkan error per baris.
- [ ] Semua perubahan barang, satuan, dan konversi tercatat di audit.

## 15. Dependensi dan Risiko

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | Office: company, lokasi gudang, user, dan role (`WRH-OFC-*`) | Tinggi | Dikerjakan di fase 0 |
| Dependensi | `SUP`, `PRC`, `RCV`, `STK`, dan Distribution bergantung pada fitur ini | Tinggi | `ITM` dikerjakan paling awal di area Inventory |
| Risiko | Admin salah memilih satuan dasar (misalnya `ml` untuk barang yang dihitung per kotak) | Sedang: jumlah di layar sulit dibaca, satuan dasar terkunci setelah dipakai | Panduan BR-WRH-INV-ITM-004 di form dan template, cek data awal bersama Yuli sebelum opname awal |
| Risiko | Konversi terbalik (1 pcs = 12 ktn) | Tinggi: stok salah | Kalimat konversi di form (FR-WRH-INV-ITM-005) dan pratinjau impor |

## 16. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Format kode barang: diisi manual, atau dibuat otomatis (misalnya awalan kategori + nomor urut)? Apakah Yuli sudah punya kode barang? | Manajemen Yuli | Terbuka | Usulan: manual, dengan saran nomor berikutnya |
| 2 | Apakah kategori wajib diisi untuk setiap barang? | Manajemen Yuli | Terbuka | Usulan: opsional |
| 3 | Siapa yang mengelola master barang: admin saja, atau purchasing juga? (bagian dari INV5) | Owner, manajemen Yuli | Terbuka | |
| 4 | Apakah perlu foto barang atau atribut tambahan (merek, ukuran kemasan)? | Manajemen Yuli | Terbuka | Usulan: belum di fase 1 |
| 5 | Apakah status pajak barang (kena PPN atau tidak) disimpan di barang? Bergantung G10. | Owner, finance | Terbuka | |
| 6 | Berapa jumlah barang Yuli dan apakah sudah ada di Excel? (INV1, INV14) | Manajemen Yuli | Terbuka | Menentukan perlu tidaknya impor di fase 1 |
| 7 | Apakah perlu stok maksimum atau jumlah pesan ulang (reorder qty) selain stok minimum? | Manajemen Yuli | Terbuka | Usulan: belum di fase 1 |

## 17. Lampiran

### Contoh data barang

| Kode | Nama | Kategori | Satuan dasar | Satuan tambahan | Beli / jual bawaan | Lacak kadaluarsa |
|---|---|---|---|---|---|---|
| SUS-001 | Susu UHT Full Cream 1 L | Susu | `pcs` | `ktn` = 12 `pcs` | `ktn` / `pcs` | Ya |
| GUL-001 | Gula pasir | Gula | `kg` | `sak` = 50 `kg` | `sak` / `kg` | Tidak |
| KMS-001 | Cup plastik 16 oz | Kemasan | `pcs` | `pak` = 50 `pcs`, `dus` = 1.000 `pcs` | `dus` / `pak` | Tidak |

Contoh data ini ilustrasi, bukan data client.
