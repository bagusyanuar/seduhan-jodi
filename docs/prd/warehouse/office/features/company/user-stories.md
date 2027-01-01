# User Stories: Company dan Lokasi

| | |
|---|---|
| **Kode ID** | `WRH-OFC-CMP` |
| **PRD fitur** | [prd.md](./prd.md) |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Terakhir diperbarui** | 2027-01-01 |

## Daftar Story

| ID | Judul | Epic | Prioritas | Fase | Status |
|---|---|---|---|---|---|
| US-WRH-OFC-CMP-001 | Company dan gudang tersedia setelah setup | - | Must | 1 | Draft |
| US-WRH-OFC-CMP-002 | Ubah profil company | - | Must | 1 | Draft |
| US-WRH-OFC-CMP-003 | Isi dan ubah NPWP | - | Must | 1 | Draft |
| US-WRH-OFC-CMP-004 | Ubah status PKP | - | Must | 1 | Draft |
| US-WRH-OFC-CMP-005 | Ubah data gudang | - | Must | 1 | Draft |
| US-WRH-OFC-CMP-006 | Lihat zona waktu dan mata uang | - | Should | 1 | Draft |
| US-WRH-OFC-CMP-007 | Lihat nama company dan gudang | - | Must | 1 | Draft |
| US-WRH-OFC-CMP-008 | Dokumen memakai identitas company | - | Must | 1 | Draft |

---

## Story

### US-WRH-OFC-CMP-001: Company dan gudang tersedia setelah setup

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-CMP-001, BR-WRH-OFC-CMP-001, BR-CORE-ORG-026 |

**Sebagai** Owner (`OWN`),
**saya ingin** company dan gudang sudah ada setelah instalasi,
**agar** saya tinggal melengkapi datanya.

#### Konteks

Sistem warehouse punya tepat satu company dan satu gudang.

#### Acceptance Criteria

**Skenario 1: Tersedia setelah setup**

- **Diberikan** perintah setup sudah dijalankan
- **Ketika** owner membuka pengaturan
- **Maka** tampil satu company dan satu lokasi gudang yang bisa dilengkapi

**Skenario 2: Tidak bisa menambah atau menghapus**

- **Diberikan** owner di halaman pengaturan
- **Ketika** ia mencari cara menambah atau menghapus company atau gudang
- **Maka** tidak ada cara untuk melakukannya

#### Catatan UI/UX

- Tidak ada tombol tambah atau hapus.

#### Di Luar Scope Story Ini

- Lebih dari satu company atau gudang.

#### Dependensi

- US-WRH-OFC-AUT-011.

---

### US-WRH-OFC-CMP-002: Ubah profil company

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-CMP-002, FR-WRH-OFC-CMP-008 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** mengisi dan mengubah identitas usaha,
**agar** dokumen yang keluar memuat data yang benar.

#### Konteks

Nama tampilan, nama badan usaha, alamat, kota, kode pos, telepon, email. Siapa yang menjadi admin sistem masih terbuka (OFC2).

#### Acceptance Criteria

**Skenario 1: Simpan profil**

- **Diberikan** admin di halaman profil company
- **Ketika** ia mengubah alamat dan telepon lalu menyimpan
- **Maka** perubahan tersimpan dan tampil

**Skenario 2: Isian opsional kosong**

- **Diberikan** sebagian isian profil belum diisi
- **Ketika** admin membuka halaman profil
- **Maka** isian yang kosong ditandai

**Skenario 3: Data sudah diubah orang lain**

- **Diberikan** admin membuka halaman, lalu orang lain menyimpan perubahan
- **Ketika** admin pertama menyimpan
- **Maka** penyimpanan ditolak dan ia diminta memuat ulang

**Skenario 4: Tanpa hak akses**

- **Diberikan** user tanpa hak mengelola company
- **Ketika** ia mencoba membuka halaman profil
- **Maka** akses ditolak

#### Catatan UI/UX

- Penanda isian kosong tidak menghalangi penyimpanan.

#### Di Luar Scope Story Ini

- Logo.

#### Dependensi

- US-WRH-OFC-CMP-001.

---

### US-WRH-OFC-CMP-003: Isi dan ubah NPWP

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-CMP-003, BR-WRH-OFC-CMP-002 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** mengisi NPWP usaha,
**agar** NPWP di dokumen benar dan formatnya seragam.

#### Konteks

NPWP disimpan hanya angka. Usulan yang dipakai: 15 atau 16 digit diterima (pertanyaan terbuka 1 PRD `CMP`).

#### Acceptance Criteria

**Skenario 1: Titik dan strip dibuang**

- **Diberikan** company belum PKP
- **Ketika** admin memasukkan `01.234.567.8-901.000` dan menyimpan
- **Maka** tersimpan sebagai `012345678901000`

**Skenario 2: Format salah**

- **Diberikan** admin di halaman profil
- **Ketika** ia memasukkan huruf atau jumlah digit selain 15 atau 16
- **Maka** penyimpanan ditolak dengan keterangan format yang benar

**Skenario 3: Saat PKP aktif**

- **Diberikan** company sudah PKP
- **Ketika** Admin mencoba mengubah NPWP
- **Maka** perubahan ditolak
- **Dan** pemegang hak ubah status pajak bisa mengubahnya

#### Catatan UI/UX

- Saat PKP aktif, NPWP tampil baca saja bagi user tanpa hak status pajak.

#### Di Luar Scope Story Ini

- Validasi NPWP ke kantor pajak.

#### Dependensi

- US-WRH-OFC-CMP-002.

---

### US-WRH-OFC-CMP-004: Ubah status PKP

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-CMP-004, BR-WRH-OFC-CMP-003, BR-WRH-OFC-CMP-004, BR-CORE-ORG-024, BR-CORE-ORG-028 |

**Sebagai** Owner (`OWN`),
**saya ingin** menandai usaha sebagai PKP beserta tanggal pengukuhannya,
**agar** PPN di dokumen baru mengikuti status pajak yang benar.

#### Konteks

Apakah Yuli PKP belum terjawab (pertanyaan terbuka 2 PRD `CMP`). Selama fitur Finance `TAX` belum ada, saklar PKP terkunci.

#### Acceptance Criteria

**Skenario 1: Terkunci sebelum `TAX` tersedia**

- **Diberikan** fitur `TAX` belum tersedia
- **Ketika** owner membuka pengaturan pajak
- **Maka** saklar PKP tidak bisa diaktifkan, dengan penjelasan

**Skenario 2: NPWP atau tanggal belum diisi**

- **Diberikan** fitur `TAX` tersedia
- **Ketika** owner mengaktifkan PKP tanpa NPWP atau tanggal pengukuhan
- **Maka** ditolak dengan keterangan isian yang belum lengkap

**Skenario 3: Tanggal di masa depan**

- **Diberikan** fitur `TAX` tersedia dan NPWP terisi
- **Ketika** owner mengaktifkan PKP dengan tanggal pengukuhan bulan depan
- **Maka** tersimpan
- **Dan** dokumen sebelum tanggal itu tetap tanpa PPN

**Skenario 4: Mematikan PKP**

- **Diberikan** company berstatus PKP
- **Ketika** owner mematikannya dan menyetujui dialog konfirmasi
- **Maka** status PKP nonaktif

**Skenario 5: Dokumen lama tidak berubah**

- **Diberikan** ada dokumen yang dibuat sebelum status diubah
- **Ketika** status PKP diubah
- **Maka** dokumen lama tetap seperti saat dibuat

**Skenario 6: Admin mencoba mengubah**

- **Diberikan** pelaku adalah Admin
- **Ketika** ia mencoba mengubah status PKP
- **Maka** ditolak

#### Catatan UI/UX

- Dialog konfirmasi menjelaskan dampaknya ke dokumen baru.

#### Di Luar Scope Story Ini

- Tarif, pembulatan PPN, dan nomor seri faktur pajak.

#### Dependensi

- Fitur Finance `TAX` (skenario 2 sampai 5 baru bisa diuji setelah tersedia). Skenario 3 dan 5 juga butuh fitur dokumen.

---

### US-WRH-OFC-CMP-005: Ubah data gudang

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-CMP-005, FR-WRH-OFC-CMP-008, BR-WRH-OFC-CMP-001, BR-CORE-ORG-027 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** mengubah nama, kode, alamat, dan telepon gudang,
**agar** tujuan kirim di dokumen benar.

#### Konteks

Kode lokasi unik, 2 sampai 10 huruf besar atau angka, contoh `GDG`.

#### Acceptance Criteria

**Skenario 1: Simpan data gudang**

- **Diberikan** admin di halaman gudang
- **Ketika** ia mengubah alamat dan menyimpan
- **Maka** perubahan tersimpan

**Skenario 2: Format kode salah**

- **Diberikan** admin di halaman gudang
- **Ketika** ia mengisi kode `gdg-1`
- **Maka** penyimpanan ditolak dengan keterangan format

**Skenario 3: Data sudah diubah orang lain**

- **Diberikan** admin membuka halaman, lalu orang lain menyimpan perubahan
- **Ketika** admin pertama menyimpan
- **Maka** penyimpanan ditolak dan ia diminta memuat ulang

#### Catatan UI/UX

- Tidak ada aksi nonaktifkan atau hapus gudang.

#### Di Luar Scope Story Ini

- Menambah gudang.

#### Dependensi

- US-WRH-OFC-CMP-001.

---

### US-WRH-OFC-CMP-006: Lihat zona waktu dan mata uang

| | |
|---|---|
| **Prioritas** | Should |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-CMP-006 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** melihat zona waktu bisnis dan mata uang yang dipakai sistem,
**agar** saya tahu dasar tanggal dan nilai di dokumen.

#### Konteks

Zona waktu adalah konfigurasi server; mata uang selalu IDR.

#### Acceptance Criteria

**Skenario 1: Tampil baca saja**

- **Diberikan** admin di halaman pengaturan
- **Ketika** ia melihat info sistem
- **Maka** zona waktu dan mata uang tampil dan tidak bisa diubah

#### Catatan UI/UX

- Ditampilkan sebagai teks, bukan isian.

#### Di Luar Scope Story Ini

- Mengubah zona waktu dari layar.

#### Dependensi

- US-WRH-OFC-CMP-002.

---

### US-WRH-OFC-CMP-007: Lihat nama company dan gudang

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-CMP-009 |

**Sebagai** pengguna,
**saya ingin** melihat nama usaha dan gudang di aplikasi,
**agar** saya yakin bekerja di sistem dan lokasi yang benar.

#### Konteks

Nama ini bukan data rahasia.

#### Acceptance Criteria

**Skenario 1: Tampil di header**

- **Diberikan** user tanpa hak mengelola company sudah login
- **Ketika** ia membuka halaman mana pun
- **Maka** nama tampilan company dan nama gudang terlihat di header aplikasi

#### Catatan UI/UX

- Tidak ada catatan tambahan.

#### Di Luar Scope Story Ini

- Melihat data company selain nama.

#### Dependensi

- US-WRH-OFC-AUT-001.

---

### US-WRH-OFC-CMP-008: Dokumen memakai identitas company

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-CMP-007, BR-WRH-OFC-CMP-004, BR-CORE-ORG-028, BR-CORE-ORG-029 |

**Sebagai** Purchasing Yuli (`PUR`),
**saya ingin** dokumen otomatis memuat identitas usaha dan alamat gudang,
**agar** saya tidak mengetik ulang dan isinya selalu sama di semua dokumen.

#### Konteks

Berlaku untuk PO, surat jalan, dan invoice. Identitas yang dipakai saat cetak ulang masih terbuka (pertanyaan terbuka 3 PRD `CMP`), jadi tidak diuji di story ini.

#### Acceptance Criteria

**Skenario 1: Dokumen baru memakai profil terkini**

- **Diberikan** profil company baru saja diubah
- **Ketika** user membuat dokumen baru
- **Maka** dokumen memuat identitas yang baru
- **Dan** status pajak yang berlaku saat itu disimpan di dokumen

**Skenario 2: Profil belum lengkap**

- **Diberikan** sebagian isian profil kosong
- **Ketika** user mencetak dokumen
- **Maka** dokumen tetap tercetak dengan isian yang ada

#### Catatan UI/UX

- Tidak ada catatan tambahan.

#### Di Luar Scope Story Ini

- Desain dan isi lengkap tiap dokumen.

#### Dependensi

- Fitur PO, surat jalan, dan invoice (area Inventory dan Distribution); US-WRH-OFC-CMP-002.

---

## Ketertelusuran

| Requirement | Prioritas | Story |
|---|---|---|
| FR-WRH-OFC-CMP-001 | Must | US-WRH-OFC-CMP-001 |
| FR-WRH-OFC-CMP-002 | Must | US-WRH-OFC-CMP-002 |
| FR-WRH-OFC-CMP-003 | Must | US-WRH-OFC-CMP-003 |
| FR-WRH-OFC-CMP-004 | Must | US-WRH-OFC-CMP-004 |
| FR-WRH-OFC-CMP-005 | Must | US-WRH-OFC-CMP-005 |
| FR-WRH-OFC-CMP-006 | Should | US-WRH-OFC-CMP-006 |
| FR-WRH-OFC-CMP-007 | Must | US-WRH-OFC-CMP-008 |
| FR-WRH-OFC-CMP-008 | Must | US-WRH-OFC-CMP-002, US-WRH-OFC-CMP-005 |
| FR-WRH-OFC-CMP-009 | Must | US-WRH-OFC-CMP-007 |

## Definition of Done

Berlaku untuk semua story di file ini. Sebuah story dianggap selesai jika:

- [ ] Semua acceptance criteria terpenuhi dan sudah diverifikasi
- [ ] Kode sudah direview dan di-merge ke branch utama
- [ ] Unit test dan integration test untuk logika bisnis sudah ditulis dan lolos
- [ ] Berjalan di tablet target (Android dan iOS): Tidak berlaku (aplikasi web)
- [ ] Perilaku offline: Tidak berlaku (aplikasi web)
- [ ] Permission sesuai matriks role di PRD
- [ ] Aksi sensitif tercatat di audit log
- [ ] Spec OpenAPI diperbarui jika ada perubahan API
- [ ] Dokumentasi terkait (PRD, guides, operations) diperbarui jika perlu
