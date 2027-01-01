# User Stories: Role dan Permission

| | |
|---|---|
| **Kode ID** | `WRH-OFC-ROL` |
| **PRD fitur** | [prd.md](./prd.md) |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Terakhir diperbarui** | 2027-01-01 |

## Daftar Story

| ID | Judul | Epic | Prioritas | Fase | Status |
|---|---|---|---|---|---|
| US-WRH-OFC-ROL-001 | Role bawaan siap pakai | - | Must | 1 | Draft |
| US-WRH-OFC-ROL-002 | Lihat daftar role dan pemegangnya | - | Must | 1 | Draft |
| US-WRH-OFC-ROL-003 | Buat role sendiri | - | Must | 1 | Draft |
| US-WRH-OFC-ROL-004 | Salin role | - | Should | 1 | Draft |
| US-WRH-OFC-ROL-005 | Ubah role | - | Must | 1 | Draft |
| US-WRH-OFC-ROL-006 | Nonaktifkan role | - | Must | 1 | Draft |
| US-WRH-OFC-ROL-007 | Pilih role di form user | - | Must | 1 | Draft |

---

## Story

### US-WRH-OFC-ROL-001: Role bawaan siap pakai

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-ROL-001, BR-WRH-OFC-ROL-001, BR-CORE-ORG-021, BR-CORE-ORG-022 |

**Sebagai** Owner (`OWN`),
**saya ingin** role bawaan sudah tersedia sejak instalasi,
**agar** admin bisa langsung memberi akses tanpa menyusun role dari nol.

#### Konteks

Enam role: Owner, Admin, Staf gudang, Purchasing, Admin penjualan, Finance. Kecocokannya dengan jabatan di Yuli masih terbuka (OFC1).

#### Acceptance Criteria

**Skenario 1: Role tersedia setelah setup**

- **Diberikan** perintah setup sudah dijalankan
- **Ketika** owner membuka daftar role
- **Maka** tampil enam role bawaan

**Skenario 2: Role bawaan tidak bisa diganti nama atau dinonaktifkan**

- **Diberikan** owner membuka salah satu role bawaan
- **Ketika** ia mencoba mengganti nama atau menonaktifkannya
- **Maka** aksi ditolak

**Skenario 3: Owner mendapat permission baru**

- **Diberikan** fitur baru menambah permission
- **Ketika** owner memakai sistem setelah pembaruan
- **Maka** owner bisa memakai fitur baru itu tanpa diatur

#### Catatan UI/UX

- Role bawaan diberi tanda, dan aksi yang tidak berlaku disembunyikan.

#### Di Luar Scope Story Ini

- Penetapan permission fitur area lain (di PRD masing-masing).

#### Dependensi

- US-WRH-OFC-AUT-011.

---

### US-WRH-OFC-ROL-002: Lihat daftar role dan pemegangnya

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-ROL-002 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** melihat daftar role beserta permission dan pemegangnya,
**agar** saya tahu siapa bisa melakukan apa.

#### Konteks

Dipakai sebelum mengubah atau menonaktifkan role. Siapa yang menjadi admin sistem masih terbuka (OFC2).

#### Acceptance Criteria

**Skenario 1: Daftar role**

- **Diberikan** ada role bawaan dan buatan admin
- **Ketika** admin membuka daftar role
- **Maka** tiap role tampil dengan jumlah user dan jumlah permission
- **Dan** membuka satu role menampilkan daftar permission-nya

**Skenario 2: Pemegang satu role**

- **Diberikan** role Purchasing dipegang dua user
- **Ketika** admin membuka pemegang role itu
- **Maka** dua user itu tampil

**Skenario 3: Tanpa hak akses**

- **Diberikan** user tanpa hak melihat role
- **Ketika** ia mencoba membuka daftar role
- **Maka** akses ditolak

#### Catatan UI/UX

- Tidak ada catatan tambahan.

#### Di Luar Scope Story Ini

- Laporan matriks role dan permission.

#### Dependensi

- US-WRH-OFC-ROL-001.

---

### US-WRH-OFC-ROL-003: Buat role sendiri

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-ROL-003, FR-WRH-OFC-ROL-007, BR-CORE-ORG-020, BR-CORE-ORG-023, BR-CORE-ORG-024 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** membuat role baru dari daftar permission,
**agar** hak akses bisa mengikuti struktur jabatan di Yuli tanpa developer.

#### Konteks

Permission disediakan sistem; admin hanya memilih. Sebagian hanya boleh diberikan oleh Owner (kelola user, kelola role, status pajak).

#### Acceptance Criteria

**Skenario 1: Memilih permission**

- **Diberikan** admin di form role baru
- **Ketika** ia melihat daftar permission
- **Maka** permission dikelompokkan per area dan fitur, dengan nama dan penjelasan berbahasa Indonesia
- **Dan** role tersimpan dengan permission yang dipilih

**Skenario 2: Nama role sudah dipakai**

- **Diberikan** ada role "Kepala gudang"
- **Ketika** admin membuat role dengan nama yang sama
- **Maka** penyimpanan ditolak

**Skenario 3: Admin menambah permission khusus Owner**

- **Diberikan** pelaku adalah Admin
- **Ketika** ia memasukkan permission khusus Owner ke role baru
- **Maka** penyimpanan ditolak

**Skenario 4: Owner menambah permission khusus Owner**

- **Diberikan** pelaku adalah Owner
- **Ketika** ia memasukkan permission yang sama
- **Maka** role tersimpan

#### Catatan UI/UX

- Permission khusus Owner diberi tanda.

#### Di Luar Scope Story Ini

- Membuat permission baru; pembatasan data per baris.

#### Dependensi

- US-WRH-OFC-ROL-001.

---

### US-WRH-OFC-ROL-004: Salin role

| | |
|---|---|
| **Prioritas** | Should |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-ROL-004, BR-CORE-ORG-023, BR-CORE-ORG-024 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** membuat role baru dari salinan role yang ada,
**agar** saya tidak perlu mencentang permission dari awal.

#### Konteks

Role hasil salinan adalah role buatan admin biasa.

#### Acceptance Criteria

**Skenario 1: Form terisi dari role asal**

- **Diberikan** admin memilih salin pada role Staf gudang
- **Ketika** form role baru terbuka
- **Maka** permission sudah terisi sama dengan asalnya
- **Dan** nama baru wajib diisi

**Skenario 2: Role asal tidak berubah**

- **Diberikan** admin mengubah permission pada salinan lalu menyimpan
- **Ketika** ia membuka role asal
- **Maka** role asal tetap sama

**Skenario 3: Nama tidak diisi**

- **Diberikan** admin di form salinan
- **Ketika** ia menyimpan tanpa nama baru
- **Maka** penyimpanan ditolak

#### Catatan UI/UX

- Aksi salin tersedia dari daftar atau detail role.

#### Di Luar Scope Story Ini

- Menjaga salinan tetap sinkron dengan asalnya.

#### Dependensi

- US-WRH-OFC-ROL-003.

---

### US-WRH-OFC-ROL-005: Ubah role

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-ROL-005, FR-WRH-OFC-ROL-008, BR-CORE-ORG-022, BR-CORE-ORG-024, BR-CORE-ORG-025 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** mengubah nama, deskripsi, dan permission role,
**agar** hak akses semua pemegangnya ikut berubah sekaligus.

#### Konteks

Permission efektif user adalah gabungan semua role aktifnya.

#### Acceptance Criteria

**Skenario 1: Perubahan berlaku untuk semua pemegang**

- **Diberikan** role buatan admin dipegang tiga user
- **Ketika** admin menambah satu permission
- **Maka** ketiga user mendapat hak itu tanpa akunnya diubah

**Skenario 2: Admin mengubah permission role bawaan**

- **Diberikan** pelaku adalah Admin
- **Ketika** ia mencoba mengubah permission role Purchasing
- **Maka** perubahan ditolak

**Skenario 3: Owner mengubah permission role bawaan**

- **Diberikan** pelaku adalah Owner
- **Ketika** ia mengubah permission role Purchasing
- **Maka** perubahan tersimpan
- **Dan** permission role Owner dan Admin tetap tidak bisa diubah

**Skenario 4: Data sudah diubah orang lain**

- **Diberikan** admin membuka form role, lalu orang lain menyimpan perubahan pada role itu
- **Ketika** admin pertama menyimpan
- **Maka** penyimpanan ditolak dan ia diminta memuat ulang

#### Catatan UI/UX

- Tidak ada catatan tambahan.

#### Di Luar Scope Story Ini

- Mengubah permission per user.

#### Dependensi

- US-WRH-OFC-ROL-003.

---

### US-WRH-OFC-ROL-006: Nonaktifkan role

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-ROL-006, BR-CORE-ORG-022, BR-CORE-ORG-023 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** menonaktifkan role yang tidak dipakai lagi,
**agar** pilihan role tetap ringkas dan tidak salah pakai.

#### Konteks

Hanya role buatan admin yang tidak dipegang user aktif.

#### Acceptance Criteria

**Skenario 1: Role tidak dipakai**

- **Diberikan** role buatan admin tanpa pemegang aktif
- **Ketika** admin menonaktifkannya
- **Maka** role menjadi nonaktif dan tidak muncul di pilihan form user

**Skenario 2: Role masih dipegang user aktif**

- **Diberikan** role dipegang satu user aktif
- **Ketika** admin menonaktifkannya
- **Maka** ditolak
- **Dan** admin bisa membuka daftar pemegangnya

**Skenario 3: Role bawaan**

- **Diberikan** admin membuka role bawaan
- **Ketika** ia mencoba menonaktifkannya
- **Maka** ditolak

#### Catatan UI/UX

- Pesan penolakan menautkan ke daftar pemegang role.

#### Di Luar Scope Story Ini

- Menghapus role; mengaktifkan kembali role.

#### Dependensi

- US-WRH-OFC-ROL-002.

---

### US-WRH-OFC-ROL-007: Pilih role di form user

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-ROL-009, BR-CORE-ORG-025 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** memilih satu atau beberapa role saat membuat atau mengubah user,
**agar** hak akses staf sesuai tugasnya.

#### Konteks

Satu user boleh memegang lebih dari satu role.

#### Acceptance Criteria

**Skenario 1: Hanya role aktif**

- **Diberikan** ada role aktif dan nonaktif
- **Ketika** admin membuka pilihan role di form user
- **Maka** hanya role aktif yang tampil

**Skenario 2: Lebih dari satu role**

- **Diberikan** admin di form user
- **Ketika** ia memilih Staf gudang dan Purchasing lalu menyimpan
- **Maka** user mendapat gabungan hak kedua role

#### Catatan UI/UX

- Bisa memilih lebih dari satu role.

#### Di Luar Scope Story Ini

- Penugasan role per outlet (sistem cafe).

#### Dependensi

- US-WRH-OFC-ROL-001; US-WRH-OFC-USR-002.

---

## Ketertelusuran

| Requirement | Prioritas | Story |
|---|---|---|
| FR-WRH-OFC-ROL-001 | Must | US-WRH-OFC-ROL-001 |
| FR-WRH-OFC-ROL-002 | Must | US-WRH-OFC-ROL-002 |
| FR-WRH-OFC-ROL-003 | Must | US-WRH-OFC-ROL-003 |
| FR-WRH-OFC-ROL-004 | Should | US-WRH-OFC-ROL-004 |
| FR-WRH-OFC-ROL-005 | Must | US-WRH-OFC-ROL-005 |
| FR-WRH-OFC-ROL-006 | Must | US-WRH-OFC-ROL-006 |
| FR-WRH-OFC-ROL-007 | Must | US-WRH-OFC-ROL-003 |
| FR-WRH-OFC-ROL-008 | Must | US-WRH-OFC-ROL-005 |
| FR-WRH-OFC-ROL-009 | Must | US-WRH-OFC-ROL-007 |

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
