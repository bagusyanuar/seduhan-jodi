# User Stories: Barang dan Satuan

| | |
|---|---|
| **Kode ID** | `WRH-INV-ITM` |
| **PRD fitur** | [prd.md](./prd.md) |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Terakhir diperbarui** | 2027-01-02 |

Aturan `BR-CORE-INVENTORY-*` ada di [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 2. Permission per role ada di [PRD fitur](./prd.md) bagian 10 dan sebagian masih belum dikonfirmasi (INV5).

## Daftar Story

| ID | Judul | Epic | Prioritas | Fase | Status |
|---|---|---|---|---|---|
| US-WRH-INV-ITM-001 | Kelola daftar satuan | Referensi | Must | 1 | Draft |
| US-WRH-INV-ITM-002 | Kelola kategori barang | Referensi | Must | 1 | Draft |
| US-WRH-INV-ITM-003 | Lihat dan cari barang | Barang | Must | 1 | Draft |
| US-WRH-INV-ITM-004 | Daftarkan barang baru | Barang | Must | 1 | Draft |
| US-WRH-INV-ITM-005 | Atur satuan tambahan dan konversi | Barang | Must | 1 | Draft |
| US-WRH-INV-ITM-006 | Pilih satuan beli dan jual bawaan | Barang | Must | 1 | Draft |
| US-WRH-INV-ITM-007 | Ubah barang | Barang | Must | 1 | Draft |
| US-WRH-INV-ITM-008 | Nonaktifkan, aktifkan kembali, dan hapus barang | Barang | Must | 1 | Draft |
| US-WRH-INV-ITM-009 | Tandai barang yang dilacak kadaluarsa | Barang | Must | 1 | Draft |
| US-WRH-INV-ITM-010 | Atur stok minimum | Barang | Must | 1 | Draft |
| US-WRH-INV-ITM-011 | Pilih barang di dokumen lain | Barang | Must | 1 | Draft |
| US-WRH-INV-ITM-012 | Simpan barcode kemasan | Barang | Should | 1 | Draft |
| US-WRH-INV-ITM-013 | Impor barang dari file | Data | Should | 1 | Draft |
| US-WRH-INV-ITM-014 | Ekspor daftar barang | Data | Should | 1 | Draft |
| US-WRH-INV-ITM-015 | Lihat riwayat perubahan barang | Data | Should | 1 | Draft |

---

## Epic: Referensi

> Daftar satuan dan kategori, disiapkan sebelum barang didaftarkan.

### US-WRH-INV-ITM-001: Kelola daftar satuan

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-INV-ITM-011, FR-WRH-INV-ITM-012, BR-WRH-INV-ITM-003, BR-CORE-INVENTORY-008, BR-CORE-INVENTORY-016 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** mengelola daftar satuan,
**agar** setiap barang memakai satuan yang sama penulisannya.

#### Konteks

Perilaku saat penanda "boleh desimal" diubah pada satuan yang sudah dipakai belum ditetapkan di spek; diputuskan di task desain.

#### Acceptance Criteria

**Skenario 1: Satuan awal tersedia**

- **Diberikan** sistem baru dipasang
- **Ketika** admin membuka daftar satuan
- **Maka** tampil satuan awal sesuai BR-WRH-INV-ITM-003
- **Dan** hanya `gr`, `kg`, `ml`, dan `ltr` yang boleh desimal

**Skenario 2: Tambah satuan**

- **Diberikan** admin membuka daftar satuan
- **Ketika** ia membuat satuan `ktn24` yang tidak boleh desimal
- **Maka** satuan itu tersimpan dan bisa dipilih di barang

**Skenario 3: Kode satuan sudah ada**

- **Diberikan** satuan `pcs` sudah ada
- **Ketika** admin membuat satuan dengan kode `pcs`
- **Maka** penyimpanan ditolak

**Skenario 4: Satuan masih dipakai**

- **Diberikan** `ktn` dipakai barang aktif
- **Ketika** admin menonaktifkan `ktn`
- **Maka** aksi ditolak

**Skenario 5: Tanpa hak kelola**

- **Diberikan** user tanpa `inventory.uom.manage`
- **Ketika** ia mencoba membuat atau mengubah satuan
- **Maka** akses ditolak

#### Catatan UI/UX

- Satuan dikelola di Pengaturan.

#### Di Luar Scope Story Ini

- Konversi per barang (US-WRH-INV-ITM-005).

#### Dependensi

- Office: user, role, dan permission.

---

### US-WRH-INV-ITM-002: Kelola kategori barang

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-INV-ITM-010, BR-CORE-INVENTORY-006, BR-CORE-INVENTORY-007 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** mengelola kategori barang,
**agar** barang mudah dikelompokkan dan dicari.

#### Konteks

Kategori satu level, misalnya Kopi, Susu, Sirup, Kemasan (INV3).

#### Acceptance Criteria

**Skenario 1: Buat dan ubah nama**

- **Diberikan** admin membuka daftar kategori
- **Ketika** ia membuat kategori "Sirup" lalu mengubah namanya
- **Maka** nama baru tampil di kategori dan di barang yang memakainya

**Skenario 2: Nama sudah ada**

- **Diberikan** kategori "Susu" sudah ada
- **Ketika** admin membuat kategori "Susu"
- **Maka** penyimpanan ditolak

**Skenario 3: Kategori masih dipakai**

- **Diberikan** kategori dipakai barang aktif
- **Ketika** admin menonaktifkannya
- **Maka** aksi ditolak

**Skenario 4: Aktifkan kembali**

- **Diberikan** kategori nonaktif
- **Ketika** admin mengaktifkannya kembali
- **Maka** kategori bisa dipilih lagi di form barang

**Skenario 5: Tanpa hak kelola**

- **Diberikan** user tanpa `inventory.item_category.manage`
- **Ketika** ia mencoba mengubah kategori
- **Maka** akses ditolak

#### Catatan UI/UX

- Kategori dikelola di Pengaturan.

#### Di Luar Scope Story Ini

- Kategori bertingkat.

#### Dependensi

- Office: user, role, dan permission.

---

## Epic: Barang

> Master barang yang dipakai semua fitur pembelian, stok, dan penjualan.

### US-WRH-INV-ITM-003: Lihat dan cari barang

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-INV-ITM-001, FR-WRH-INV-ITM-002, NFR-WRH-INV-006 |

**Sebagai** staf gudang (`GDG`),
**saya ingin** mencari barang dan melihat satuan serta konversinya,
**agar** saya tidak salah hitung saat menerima atau menghitung barang.

#### Konteks

Barang dibuka setiap hari, jadi menunya ada di sidebar grup Inventory.

#### Acceptance Criteria

**Skenario 1: Daftar barang**

- **Diberikan** ada barang terdaftar
- **Ketika** user membuka menu Barang
- **Maka** tiap barang tampil dengan kode, nama, kategori, satuan dasar, satuan tambahan dan konversinya, penanda lacak kadaluarsa, dan status

**Skenario 2: Cari dan filter**

- **Diberikan** daftar barang lebih dari satu halaman
- **Ketika** user mencari dengan kode, nama, atau barcode, lalu memfilter kategori dan status
- **Maka** hasil dan pagination mengikuti pencarian dan filter itu, dan bisa diurutkan

**Skenario 3: Tidak ada hasil**

- **Diberikan** tidak ada barang yang cocok
- **Ketika** user mencari
- **Maka** tampil keadaan kosong, bukan pesan error

**Skenario 4: Tanpa hak lihat**

- **Diberikan** user tanpa `inventory.item.view`
- **Ketika** ia membuka halaman barang
- **Maka** akses ditolak dan menu Barang tidak tampil

#### Catatan UI/UX

- Status aktif dan nonaktif dibedakan dengan badge.

#### Di Luar Scope Story Ini

- Saldo stok (fitur `STK`).

#### Dependensi

- US-WRH-INV-ITM-004.

---

### US-WRH-INV-ITM-004: Daftarkan barang baru

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-INV-ITM-003, BR-WRH-INV-ITM-001, BR-WRH-INV-ITM-004, BR-CORE-INVENTORY-001, BR-CORE-INVENTORY-009 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** mendaftarkan barang dengan satuan dasarnya,
**agar** barang bisa dipakai di pembelian, stok, dan penjualan.

#### Konteks

Kode diisi manual dan kategori opsional, mengikuti usulan PRD (pertanyaan 1 dan 2 masih terbuka). Tipe barang selalu `merchandise`.

#### Acceptance Criteria

**Skenario 1: Barang tersimpan**

- **Diberikan** admin membuka form barang baru
- **Ketika** ia mengisi kode, nama, dan satuan dasar lalu menyimpan
- **Maka** barang tersimpan dengan status aktif
- **Dan** kategori dan deskripsi boleh kosong

**Skenario 2: Kode sudah dipakai**

- **Diberikan** barang nonaktif berkode `KPI-001`
- **Ketika** admin menyimpan barang berkode ` kpi-001 `
- **Maka** penyimpanan ditolak dengan "Kode barang sudah terdaftar" dan tautan ke barang itu

**Skenario 3: Nama sama dengan barang lain**

- **Diberikan** sudah ada barang bernama "Gula pasir"
- **Ketika** admin mengisi nama yang sama
- **Maka** form menampilkan peringatan, tetapi barang tetap bisa disimpan

**Skenario 4: Koneksi putus**

- **Diberikan** admin sedang mengisi form
- **Ketika** koneksi internet putus
- **Maka** aplikasi menampilkan status koneksi dan isian form tidak hilang

**Skenario 5: Tanpa hak kelola**

- **Diberikan** user tanpa `inventory.item.manage`
- **Ketika** ia mencoba membuat barang
- **Maka** akses ditolak dan tombol tambah tidak tampil

#### Catatan UI/UX

- Form memberi panduan memilih satuan dasar: kemasan terkecil yang dijual atau dihitung (BR-WRH-INV-ITM-004).
- Tipe barang tidak ditampilkan.

#### Di Luar Scope Story Ini

- Harga jual (Distribution) dan harga beli (`SUP`).

#### Dependensi

- US-WRH-INV-ITM-001, US-WRH-INV-ITM-002.

---

### US-WRH-INV-ITM-005: Atur satuan tambahan dan konversi

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-INV-ITM-004, FR-WRH-INV-ITM-005, BR-CORE-INVENTORY-010, BR-CORE-INVENTORY-011, BR-CORE-INVENTORY-012, BR-CORE-INVENTORY-014 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** menambahkan kemasan lain beserta isinya,
**agar** barang bisa dibeli per karton dan dijual per pcs tanpa salah hitung.

#### Konteks

Stok disimpan hanya dalam satuan dasar. Satuan tambahan hanya konversi.

#### Acceptance Criteria

**Skenario 1: Tambah satuan**

- **Diberikan** barang bersatuan dasar `pcs`
- **Ketika** admin menambah `ktn` dengan faktor 12
- **Maka** form menampilkan "1 ktn = 12 pcs" dan satuan tersimpan

**Skenario 2: Faktor tidak valid**

- **Diberikan** admin menambah satuan
- **Ketika** faktor diisi 0, negatif, atau lebih dari 4 angka desimal
- **Maka** penyimpanan ditolak dengan pesan di field faktor

**Skenario 3: Satuan ganda**

- **Diberikan** barang sudah punya `ktn`
- **Ketika** admin menambah `ktn` lagi
- **Maka** penyimpanan ditolak

**Skenario 4: Isi kemasan berubah**

- **Diberikan** `ktn` faktor 12 sudah dipakai di dokumen barang itu
- **Ketika** admin membuka form barang
- **Maka** faktor `ktn` terkunci dengan saran menambah satuan baru
- **Dan** admin bisa menambah `ktn24` faktor 24 lalu menonaktifkan `ktn`

**Skenario 5: Satuan belum dipakai**

- **Diberikan** satuan tambahan belum dipakai di dokumen
- **Ketika** admin mengubah faktornya atau menghapusnya
- **Maka** perubahan tersimpan

#### Catatan UI/UX

- Kalimat konversi diperbarui saat faktor diketik.

#### Di Luar Scope Story Ini

- Satuan beli per supplier (`SUP`).

#### Dependensi

- US-WRH-INV-ITM-004.
- Skenario 4 baru bisa diuji penuh setelah ada fitur yang memakai satuan di dokumen.

---

### US-WRH-INV-ITM-006: Pilih satuan beli dan jual bawaan

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-INV-ITM-006, BR-CORE-INVENTORY-015 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** menandai satuan beli dan satuan jual bawaan,
**agar** dokumen pembelian dan penjualan langsung terisi satuan yang biasa dipakai.

#### Konteks

Hanya isian awal; pengguna dokumen boleh menggantinya.

#### Acceptance Criteria

**Skenario 1: Simpan pilihan**

- **Diberikan** barang punya `pcs` dan `ktn`
- **Ketika** admin memilih beli `ktn` dan jual `pcs`
- **Maka** pilihan tersimpan

**Skenario 2: Pilihan terbatas**

- **Diberikan** barang hanya punya `pcs` dan `ktn`
- **Ketika** admin membuka pilihan satuan bawaan
- **Maka** hanya `pcs` dan `ktn` yang bisa dipilih

**Skenario 3: Menonaktifkan satuan bawaan**

- **Diberikan** `ktn` adalah satuan beli bawaan
- **Ketika** admin menonaktifkan `ktn` di barang itu
- **Maka** aksi ditolak sampai satuan beli bawaan diganti

#### Catatan UI/UX

- Tidak ada catatan tambahan.

#### Di Luar Scope Story Ini

- Pemakaian nilai bawaan di PO dan pesanan.

#### Dependensi

- US-WRH-INV-ITM-005.

---

### US-WRH-INV-ITM-007: Ubah barang

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-INV-ITM-007, BR-CORE-INVENTORY-001, BR-CORE-INVENTORY-013, BR-CORE-INVENTORY-014 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** memperbaiki data barang,
**agar** master barang tetap benar tanpa merusak dokumen lama.

#### Konteks

Satuan dasar dan faktor yang sudah dipakai dikunci.

#### Acceptance Criteria

**Skenario 1: Ubah data**

- **Diberikan** barang aktif
- **Ketika** admin mengubah nama atau kategori lalu menyimpan
- **Maka** perubahan tersimpan dan tercatat di riwayat

**Skenario 2: Satuan dasar terkunci**

- **Diberikan** barang sudah dipakai di dokumen atau punya mutasi stok
- **Ketika** admin membuka form ubah
- **Maka** satuan dasar terkunci dengan keterangan alasannya

**Skenario 3: Diubah bersamaan**

- **Diberikan** dua admin membuka barang yang sama
- **Ketika** admin kedua menyimpan setelah admin pertama
- **Maka** simpan kedua ditolak karena data sudah berubah, dan admin diminta memuat ulang

#### Catatan UI/UX

- Field terkunci tetap terlihat, dengan alasan di bawahnya.

#### Di Luar Scope Story Ini

- Satuan tambahan (US-WRH-INV-ITM-005) dan lacak kadaluarsa (US-WRH-INV-ITM-009).

#### Dependensi

- US-WRH-INV-ITM-004.
- Skenario 2 baru bisa diuji penuh setelah ada fitur yang memakai barang.

---

### US-WRH-INV-ITM-008: Nonaktifkan, aktifkan kembali, dan hapus barang

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-INV-ITM-008, FR-WRH-INV-ITM-009, BR-CORE-INVENTORY-003, BR-CORE-INVENTORY-004, BR-CORE-INVENTORY-005 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** menonaktifkan barang yang tidak dijual lagi dan menghapus salah input,
**agar** daftar pilihan hanya berisi barang yang masih dipakai.

#### Konteks

Barang yang sudah punya jejak tidak pernah dihapus.

#### Acceptance Criteria

**Skenario 1: Nonaktifkan**

- **Diberikan** barang aktif tanpa stok
- **Ketika** admin menonaktifkannya
- **Maka** barang tidak muncul di lookup dan tidak bisa dipakai di dokumen baru
- **Dan** dokumen yang sudah ada tetap bisa diproses sampai selesai

**Skenario 2: Masih ada stok**

- **Diberikan** barang masih punya stok
- **Ketika** admin menonaktifkannya
- **Maka** aksi ditolak dan saldo stok saat ini ditampilkan

**Skenario 3: Aktifkan kembali**

- **Diberikan** barang nonaktif
- **Ketika** admin mengaktifkannya kembali
- **Maka** barang muncul lagi di lookup

**Skenario 4: Hapus barang yang belum dipakai**

- **Diberikan** barang belum pernah dipakai di dokumen atau mutasi
- **Ketika** admin menghapusnya dan mengonfirmasi
- **Maka** barang terhapus

**Skenario 5: Barang sudah dipakai**

- **Diberikan** barang sudah dipakai
- **Ketika** admin membuka barang itu
- **Maka** tidak ada tombol hapus, hanya nonaktifkan

#### Catatan UI/UX

- Nonaktifkan dan hapus memakai dialog konfirmasi.

#### Di Luar Scope Story Ini

- Penyesuaian stok menjadi nol (fitur `ADJ`).

#### Dependensi

- US-WRH-INV-ITM-004.
- Skenario 2 dan 5 baru bisa diuji penuh setelah ada `STK` dan fitur dokumen.

---

### US-WRH-INV-ITM-009: Tandai barang yang dilacak kadaluarsa

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-INV-ITM-014, BR-CORE-INVENTORY-019, BR-CORE-INVENTORY-020 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** menandai barang yang punya tanggal kadaluarsa,
**agar** stoknya dicatat per batch sejak barang masuk.

#### Konteks

Contoh: susu UHT dilacak, gula pasir tidak.

#### Acceptance Criteria

**Skenario 1: Bawaan tidak dilacak**

- **Diberikan** admin membuka form barang baru
- **Ketika** ia belum mengubah apa pun
- **Maka** penanda lacak kadaluarsa mati

**Skenario 2: Ubah saat stok nol**

- **Diberikan** stok barang nol di semua lokasi
- **Ketika** admin mengaktifkan penanda
- **Maka** perubahan tersimpan

**Skenario 3: Stok tidak nol**

- **Diberikan** barang punya stok
- **Ketika** admin mengubah penanda
- **Maka** aksi ditolak dan saldo stok saat ini ditampilkan

#### Catatan UI/UX

- Tidak ada catatan tambahan.

#### Di Luar Scope Story Ini

- Pencatatan batch dan FEFO (fitur `RCV`, `STK`, Distribution).

#### Dependensi

- US-WRH-INV-ITM-004.
- Skenario 3 baru bisa diuji penuh setelah ada `STK`.

---

### US-WRH-INV-ITM-010: Atur stok minimum

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-INV-ITM-015, BR-WRH-INV-ITM-002, BR-CORE-INVENTORY-012, BR-CORE-INVENTORY-021 |

**Sebagai** Purchasing (`PUR`),
**saya ingin** mengisi stok minimum per barang,
**agar** saya tahu kapan harus memesan lagi.

#### Konteks

Satu angka per barang karena gudang hanya satu. Purchasing boleh mengatur stok minimum (`inventory.min_stock.manage`) walaupun hak mengelola barang belum dikonfirmasi (INV5), jadi angka ini harus bisa diubah tanpa hak kelola barang.

#### Acceptance Criteria

**Skenario 1: Isi dalam satuan tambahan**

- **Diberikan** susu UHT dengan `ktn` = 12 `pcs`
- **Ketika** purchasing mengisi stok minimum 10 `ktn`
- **Maka** tersimpan 120 `pcs`

**Skenario 2: Desimal pada satuan bulat**

- **Diberikan** `ktn` tidak boleh desimal
- **Ketika** stok minimum diisi 2,5 `ktn`
- **Maka** penyimpanan ditolak

**Skenario 3: Dikosongkan**

- **Diberikan** barang punya stok minimum
- **Ketika** angkanya dikosongkan
- **Maka** barang tidak memicu peringatan stok minimum

**Skenario 4: Purchasing tanpa hak kelola barang**

- **Diberikan** user punya `inventory.min_stock.manage` tanpa `inventory.item.manage`
- **Ketika** ia membuka barang
- **Maka** hanya stok minimum yang bisa ia ubah

#### Catatan UI/UX

- Tampilkan nilai tersimpan dalam satuan dasar.

#### Di Luar Scope Story Ini

- Peringatan stok minimum (fitur `STK`).

#### Dependensi

- US-WRH-INV-ITM-005.

---

### US-WRH-INV-ITM-011: Pilih barang di dokumen lain

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-INV-ITM-018, NFR-CORE-INVENTORY-004, BR-CORE-INVENTORY-004 |

**Sebagai** Purchasing (`PUR`),
**saya ingin** mencari barang saat mengisi dokumen,
**agar** saya bisa memilih barang dan satuannya dengan cepat.

#### Konteks

Dipakai PO, penerimaan, pesanan, opname, dan penyesuaian. Terbuka untuk semua user yang sudah login.

#### Acceptance Criteria

**Skenario 1: Cari barang**

- **Diberikan** ada barang aktif
- **Ketika** user mencari dengan kode, nama, atau barcode
- **Maka** hasil menampilkan barang yang cocok beserta satuan dasar dan satuan tambahannya

**Skenario 2: Barang nonaktif**

- **Diberikan** barang nonaktif
- **Ketika** user mencarinya
- **Maka** barang itu tidak muncul

**Skenario 3: Belum login**

- **Diberikan** sesi sudah berakhir
- **Ketika** lookup dipanggil
- **Maka** permintaan ditolak

#### Catatan UI/UX

- Pencarian dijalankan di server.

#### Di Luar Scope Story Ini

- Layar dokumen yang memakainya.

#### Dependensi

- US-WRH-INV-ITM-004, US-WRH-INV-ITM-005.

---

### US-WRH-INV-ITM-012: Simpan barcode kemasan

| | |
|---|---|
| **Prioritas** | Should |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-INV-ITM-013, BR-CORE-INVENTORY-017, BR-CORE-INVENTORY-018 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** menyimpan barcode tiap kemasan,
**agar** pemindaian bisa ditambahkan nanti tanpa input ulang.

#### Konteks

Gudang belum memakai scanner (INV2). Barcode disimpan sebagai teks.

#### Acceptance Criteria

**Skenario 1: Tambah barcode**

- **Diberikan** barang punya `pcs` dan `ktn`
- **Ketika** admin menambah satu barcode untuk tiap satuan
- **Maka** keduanya tersimpan terikat ke satuannya

**Skenario 2: Barcode dipakai barang lain**

- **Diberikan** barcode sudah dipakai barang lain
- **Ketika** admin menyimpannya
- **Maka** penyimpanan ditolak dengan nama barang pemiliknya

**Skenario 3: Hapus barcode**

- **Diberikan** barang punya barcode
- **Ketika** admin menghapusnya
- **Maka** barang tidak lagi ditemukan lewat barcode itu

#### Catatan UI/UX

- Tidak ada catatan tambahan.

#### Di Luar Scope Story Ini

- Pemindaian dengan scanner atau kamera.

#### Dependensi

- US-WRH-INV-ITM-005.

---

## Epic: Data

> Data awal, ekspor, dan jejak perubahan.

### US-WRH-INV-ITM-013: Impor barang dari file

| | |
|---|---|
| **Prioritas** | Should |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-INV-ITM-016, NFR-WRH-INV-007, NFR-WRH-INV-ITM-001, NFR-WRH-INV-ITM-002 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** mengimpor barang dari template,
**agar** data awal tidak diketik satu per satu.

#### Konteks

Perlu tidaknya impor di fase 1 bergantung jumlah barang (pertanyaan 6, belum terjawab).

#### Acceptance Criteria

**Skenario 1: Impor valid**

- **Diberikan** admin mengisi template dengan barang, satuan tambahan, kategori, barcode, dan stok minimum
- **Ketika** ia mengunggah, memeriksa pratinjau, dan mengonfirmasi
- **Maka** semua barang tersimpan

**Skenario 2: Ada baris tidak valid**

- **Diberikan** file berisi satu baris tidak valid
- **Ketika** admin mengunggahnya
- **Maka** tidak ada yang disimpan dan error ditampilkan per baris

**Skenario 3: Kode duplikat di dalam file**

- **Diberikan** dua baris memakai kode yang sama
- **Ketika** admin mengunggahnya
- **Maka** semua baris duplikat ditandai error

**Skenario 4: File ditolak**

- **Diberikan** file lebih dari 5 MB atau bukan `.xlsx` dan `.csv`
- **Ketika** admin mengunggahnya
- **Maka** file ditolak

**Skenario 5: Tanpa hak impor**

- **Diberikan** user tanpa `inventory.item.import`
- **Ketika** ia mencoba mengimpor
- **Maka** akses ditolak

#### Catatan UI/UX

- Template bisa diunduh dari layar impor.

#### Di Luar Scope Story Ini

- Saldo awal stok (opname awal, fitur `OPN`).

#### Dependensi

- US-WRH-INV-ITM-004, 005, 010, 012.

---

### US-WRH-INV-ITM-014: Ekspor daftar barang

| | |
|---|---|
| **Prioritas** | Should |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-INV-ITM-017 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** mengekspor daftar barang,
**agar** bisa diperiksa bersama di Excel.

#### Konteks

Permission untuk ekspor belum ditetapkan PRD; diputuskan di task desain.

#### Acceptance Criteria

**Skenario 1: Ekspor**

- **Diberikan** ada barang terdaftar
- **Ketika** admin mengekspor daftar barang
- **Maka** file terunduh dengan format yang sama dengan template impor

**Skenario 2: Belum ada barang**

- **Diberikan** belum ada barang
- **Ketika** admin mengekspor
- **Maka** file berisi judul kolom saja

#### Catatan UI/UX

- Tidak ada catatan tambahan.

#### Di Luar Scope Story Ini

- Ekspor nilai dan saldo stok.

#### Dependensi

- US-WRH-INV-ITM-013.

---

### US-WRH-INV-ITM-015: Lihat riwayat perubahan barang

| | |
|---|---|
| **Prioritas** | Should |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-INV-ITM-019, NFR-CORE-INVENTORY-002, NFR-WRH-INV-004 |

**Sebagai** Owner (`OWN`),
**saya ingin** melihat siapa mengubah data barang,
**agar** kesalahan konversi bisa ditelusuri.

#### Konteks

Pencatatan audit wajib walaupun tampilan riwayat berprioritas Should.

#### Acceptance Criteria

**Skenario 1: Riwayat perubahan**

- **Diberikan** faktor konversi barang pernah diubah
- **Ketika** owner membuka riwayat di detail barang
- **Maka** tampil pelaku, waktu, serta nilai sebelum dan sesudah

**Skenario 2: Perubahan gagal**

- **Diberikan** penyimpanan ditolak karena tidak valid
- **Ketika** owner membuka riwayat
- **Maka** tidak ada entri untuk percobaan itu

#### Catatan UI/UX

- Urutan terbaru di atas.

#### Di Luar Scope Story Ini

- Riwayat mutasi stok (fitur `STK`).

#### Dependensi

- US-WRH-INV-ITM-007.

---

## Definition of Done

Berlaku untuk semua story di file ini. Sebuah story dianggap selesai jika:

- [ ] Semua acceptance criteria terpenuhi dan sudah diverifikasi
- [ ] Kode sudah direview dan di-merge ke branch utama
- [ ] Unit test dan integration test untuk logika bisnis sudah ditulis dan lolos
- [ ] Permission sesuai matriks role di PRD
- [ ] Perubahan barang, satuan, konversi, dan kategori tercatat di audit log
- [ ] Spec OpenAPI diperbarui jika ada perubahan API
- [ ] Dokumentasi terkait diperbarui jika perlu
