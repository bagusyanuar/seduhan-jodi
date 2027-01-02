# User Stories: User

| | |
|---|---|
| **Kode ID** | `WRH-OFC-USR` |
| **PRD fitur** | [prd.md](./prd.md) |
| **Status** | Draft |
| **Versi** | 0.2 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Terakhir diperbarui** | 2027-01-01 |

## Daftar Story

| ID | Judul | Epic | Prioritas | Fase | Status |
|---|---|---|---|---|---|
| US-WRH-OFC-USR-001 | Cari dan saring daftar user | - | Must | 1 | Draft |
| US-WRH-OFC-USR-002 | Buat user | - | Must | 1 | Draft |
| US-WRH-OFC-USR-003 | Ubah user | - | Must | 1 | Draft |
| US-WRH-OFC-USR-004 | Nonaktifkan user | - | Must | 1 | Draft |
| US-WRH-OFC-USR-005 | Aktifkan kembali user | - | Must | 1 | Draft |
| US-WRH-OFC-USR-006 | Reset password user | - | Must | 1 | Draft |
| US-WRH-OFC-USR-007 | Ubah nama tampilan sendiri | - | Should | 1 | Draft |
| US-WRH-OFC-USR-008 | Pilih user di fitur lain | - | Must | 1 | Draft |
| US-WRH-OFC-USR-009 | Lihat detail user | - | Should | 1 | Draft |

---

## Story

### US-WRH-OFC-USR-001: Cari dan saring daftar user

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-USR-001 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** mencari dan menyaring daftar user,
**agar** saya cepat menemukan akun yang perlu diurus.

#### Konteks

Daftar memuat user aktif dan nonaktif. Siapa yang menjadi admin sistem masih terbuka (OFC2).

#### Acceptance Criteria

**Skenario 1: Mencari user**

- **Diberikan** ada beberapa user
- **Ketika** admin mencari dengan potongan nama, username, atau email
- **Maka** hanya user yang cocok yang tampil

**Skenario 2: Dua saringan bersamaan**

- **Diberikan** ada user aktif dan nonaktif dengan role berbeda
- **Ketika** admin menyaring status nonaktif dan role Staf gudang
- **Maka** hanya user nonaktif dengan role itu yang tampil

**Skenario 3: Daftar lebih dari satu halaman**

- **Diberikan** jumlah user melebihi satu halaman
- **Ketika** admin pindah ke halaman berikutnya
- **Maka** tampil user berikutnya dengan pencarian dan saringan tetap berlaku

**Skenario 4: Tidak ada hasil**

- **Diberikan** tidak ada user yang cocok
- **Ketika** admin mencari
- **Maka** tampil keterangan bahwa tidak ada user yang cocok

**Skenario 5: Tanpa hak akses**

- **Diberikan** user tanpa hak melihat user
- **Ketika** ia mencoba membuka daftar user
- **Maka** akses ditolak

#### Catatan UI/UX

- Tampilkan status, role, dan login terakhir di daftar.

#### Di Luar Scope Story Ini

- Import user massal.

#### Dependensi

- US-WRH-OFC-AUT-001.

---

### US-WRH-OFC-USR-002: Buat user

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-USR-002, FR-WRH-OFC-USR-003, BR-CORE-ORG-001, BR-CORE-ORG-011, BR-CORE-ORG-013, BR-CORE-ORG-017 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** membuat akun untuk staf beserta role-nya,
**agar** staf bisa mulai bekerja tanpa bantuan developer.

#### Konteks

Username wajib (3 sampai 50 karakter: huruf kecil, angka, titik, garis bawah, strip), email opsional, minimal satu role.

#### Acceptance Criteria

**Skenario 1: User tanpa email**

- **Diberikan** admin di form tambah user
- **Ketika** ia mengisi nama, username `andi.gudang`, dan role lalu menyimpan
- **Maka** user dibuat dan wajib ganti password saat login pertama
- **Dan** password sementara ditampilkan satu kali

**Skenario 2: User dengan email**

- **Diberikan** admin di form tambah user
- **Ketika** ia mengisi nama, username, email, dan role lalu menyimpan
- **Maka** user dibuat dan bisa login dengan username maupun email

**Skenario 3: Username atau email sudah dipakai**

- **Diberikan** ada user nonaktif dengan username `sari` dan email `sari@yuli.id`
- **Ketika** admin membuat user dengan username atau email itu
- **Maka** penyimpanan ditolak dengan pesan "Username sudah digunakan user lain" atau "Email sudah digunakan user lain"

**Skenario 4: Tanpa role**

- **Diberikan** admin di form tambah user
- **Ketika** ia menyimpan tanpa memilih role
- **Maka** penyimpanan ditolak dan isian role ditandai

**Skenario 5: Admin memberi role Owner**

- **Diberikan** pelaku adalah Admin, bukan Owner
- **Ketika** ia mencoba membuat user dengan role Owner
- **Maka** penyimpanan ditolak

#### Catatan UI/UX

- Beri tahu bahwa password sementara tidak bisa dilihat lagi setelah ditutup.

#### Di Luar Scope Story Ini

- Undangan lewat email.

#### Dependensi

- US-WRH-OFC-ROL-001, US-WRH-OFC-ROL-007.

---

### US-WRH-OFC-USR-003: Ubah user

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-USR-004, BR-CORE-ORG-006, BR-CORE-ORG-011, BR-CORE-ORG-016, BR-CORE-ORG-017 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** mengubah nama, username, email, dan role user,
**agar** data akun dan hak akses sesuai dengan kondisi staf.

#### Konteks

Mengubah username atau email mengakhiri semua sesi user itu. Perubahan nama atau role tidak.

#### Acceptance Criteria

**Skenario 1: Ubah nama atau role**

- **Diberikan** user sedang login
- **Ketika** admin mengubah nama atau role-nya
- **Maka** perubahan tersimpan dan user tetap login

**Skenario 2: Ubah username atau email**

- **Diberikan** user sedang login
- **Ketika** admin mengubah username atau email-nya
- **Maka** perubahan tersimpan dan semua sesi user itu berakhir

**Skenario 3: Perubahan role langsung berlaku**

- **Diberikan** user sedang login dengan hak mengelola sesuatu
- **Ketika** admin melepas role yang memberi hak itu
- **Maka** aksi user berikutnya pada fitur itu ditolak

**Skenario 4: Admin mengubah akun Owner**

- **Diberikan** pelaku adalah Admin
- **Ketika** ia mencoba mengubah akun pemegang role Owner
- **Maka** perubahan ditolak

**Skenario 5: Melepas role Owner terakhir**

- **Diberikan** hanya ada satu user aktif dengan role Owner
- **Ketika** Owner itu mencoba melepas role Owner-nya
- **Maka** perubahan ditolak

**Skenario 6: Data sudah diubah orang lain**

- **Diberikan** admin membuka form user, lalu admin lain menyimpan perubahan pada user yang sama
- **Ketika** admin pertama menyimpan
- **Maka** penyimpanan ditolak dan ia diminta memuat ulang

#### Catatan UI/UX

- Tidak ada catatan tambahan.

#### Di Luar Scope Story Ini

- Menggabungkan data user dengan data karyawan.

#### Dependensi

- US-WRH-OFC-USR-002.

---

### US-WRH-OFC-USR-004: Nonaktifkan user

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-USR-005, BR-CORE-ORG-006, BR-CORE-ORG-012, BR-CORE-ORG-015, BR-CORE-ORG-016, BR-CORE-ORG-017 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** menonaktifkan akun staf yang keluar,
**agar** aksesnya tertutup saat itu juga tanpa menghilangkan riwayatnya.

#### Konteks

User tidak pernah dihapus, hanya dinonaktifkan.

#### Acceptance Criteria

**Skenario 1: Sesi langsung berakhir**

- **Diberikan** user sedang login
- **Ketika** admin menonaktifkannya
- **Maka** statusnya menjadi nonaktif
- **Dan** aksi berikutnya ditolak dan ia tidak bisa login lagi

**Skenario 2: Menonaktifkan diri sendiri**

- **Diberikan** admin membuka akunnya sendiri
- **Ketika** ia mencoba menonaktifkan akun itu
- **Maka** ditolak

**Skenario 3: Owner terakhir**

- **Diberikan** hanya ada satu user aktif dengan role Owner
- **Ketika** seseorang mencoba menonaktifkannya
- **Maka** ditolak

**Skenario 4: Admin menonaktifkan Owner**

- **Diberikan** pelaku adalah Admin dan ada dua Owner
- **Ketika** ia mencoba menonaktifkan salah satunya
- **Maka** ditolak

#### Catatan UI/UX

- Tidak ada catatan tambahan.

#### Di Luar Scope Story Ini

- Menghapus user.

#### Dependensi

- US-WRH-OFC-USR-002.

---

### US-WRH-OFC-USR-005: Aktifkan kembali user

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-USR-006, BR-CORE-ORG-011, BR-CORE-ORG-017 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** mengaktifkan kembali akun yang nonaktif,
**agar** staf yang kembali memakai akun lamanya beserta riwayatnya.

#### Konteks

Username dan email milik user nonaktif tidak bisa dipakai user baru.

#### Acceptance Criteria

**Skenario 1: Aktif kembali dengan password lama**

- **Diberikan** user nonaktif
- **Ketika** admin mengaktifkannya
- **Maka** user bisa login dengan password lamanya

**Skenario 2: Admin mengaktifkan akun Owner**

- **Diberikan** pelaku adalah Admin dan akun nonaktif itu memegang role Owner
- **Ketika** ia mencoba mengaktifkannya
- **Maka** ditolak

#### Catatan UI/UX

- Aksi tersedia hanya pada user nonaktif.

#### Di Luar Scope Story Ini

- Reset password (US-WRH-OFC-USR-006) jika user lupa password lamanya.

#### Dependensi

- US-WRH-OFC-USR-004.

---

### US-WRH-OFC-USR-006: Reset password user

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-USR-007, BR-CORE-ORG-006, BR-CORE-ORG-013, BR-CORE-ORG-017 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** membuat password sementara baru untuk staf yang lupa password,
**agar** staf bisa masuk lagi tanpa bantuan developer.

#### Konteks

Pengganti fitur lupa password di fase 1. Password sementara disampaikan langsung ke staf.

#### Acceptance Criteria

**Skenario 1: Reset berhasil**

- **Diberikan** user sedang login di sebuah perangkat
- **Ketika** admin mereset password-nya
- **Maka** password sementara baru ditampilkan satu kali
- **Dan** semua sesi user berakhir dan login berikutnya wajib ganti password

**Skenario 2: Dialog ditutup sebelum dicatat**

- **Diberikan** admin menutup dialog tanpa mencatat password
- **Ketika** ia membutuhkan password itu lagi
- **Maka** password lama tidak bisa ditampilkan dan ia harus mereset ulang

**Skenario 3: Admin mereset akun Owner**

- **Diberikan** pelaku adalah Admin
- **Ketika** ia mencoba mereset password pemegang role Owner
- **Maka** ditolak

#### Catatan UI/UX

- Password sementara hanya tampil sekali.

#### Di Luar Scope Story Ini

- Reset mandiri lewat email.

#### Dependensi

- US-WRH-OFC-USR-002, US-WRH-OFC-AUT-007.

---

### US-WRH-OFC-USR-007: Ubah nama tampilan sendiri

| | |
|---|---|
| **Prioritas** | Should |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-USR-008 |

**Sebagai** pengguna,
**saya ingin** mengubah nama tampilan saya,
**agar** nama saya tertulis benar di aplikasi dan dokumen.

#### Konteks

Username, email, dan role hanya bisa diubah admin.

#### Acceptance Criteria

**Skenario 1: Nama diubah**

- **Diberikan** user membuka profilnya
- **Ketika** ia mengubah nama dan menyimpan
- **Maka** nama baru tampil di aplikasi

**Skenario 2: Isian lain hanya bisa dibaca**

- **Diberikan** user membuka profilnya
- **Ketika** ia melihat username dan email
- **Maka** keduanya tampil tanpa bisa diubah

#### Catatan UI/UX

- Isian yang tidak bisa diubah ditampilkan sebagai teks baca saja.

#### Di Luar Scope Story Ini

- Foto profil.

#### Dependensi

- US-WRH-OFC-AUT-001.

---

### US-WRH-OFC-USR-008: Pilih user di fitur lain

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-USR-009, NFR-CORE-ORG-006 |

**Sebagai** pengguna,
**saya ingin** memilih user dari daftar ringkas saat mengisi fitur lain,
**agar** saya bisa menunjuk approver atau penanggung jawab tanpa hak mengelola user.

#### Konteks

Daftar pilihan hanya berisi nama; data akun lain tidak dibuka.

#### Acceptance Criteria

**Skenario 1: Hanya user aktif**

- **Diberikan** ada user aktif dan nonaktif
- **Ketika** user membuka pilihan user
- **Maka** hanya user aktif yang tampil, dengan nama saja

**Skenario 2: Pencarian hanya menurut nama**

- **Diberikan** ada user bernama "Budi Santoso" dengan username `bsantoso`
- **Ketika** user mencari `bsantoso`
- **Maka** user itu tidak ditemukan lewat username
- **Dan** mencari "Budi" menemukannya

#### Catatan UI/UX

- Komponen pilihan dengan pencarian.

#### Di Luar Scope Story Ini

- Melihat detail user (US-WRH-OFC-USR-009).

#### Dependensi

- US-WRH-OFC-USR-002. Pemakainya fitur di area lain.

---

### US-WRH-OFC-USR-009: Lihat detail user

| | |
|---|---|
| **Prioritas** | Should |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-USR-010 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** melihat status, role, login terakhir, dan jumlah sesi aktif seorang user,
**agar** saya bisa memastikan akun dipakai sebagaimana mestinya.

#### Konteks

Dipakai sebelum menonaktifkan atau mereset akun.

#### Acceptance Criteria

**Skenario 1: Melihat detail**

- **Diberikan** user pernah login dan punya satu sesi aktif
- **Ketika** admin membuka detailnya
- **Maka** tampil status, role, waktu login terakhir, dan jumlah sesi aktif

**Skenario 2: User belum pernah login**

- **Diberikan** user baru dibuat
- **Ketika** admin membuka detailnya
- **Maka** login terakhir ditandai belum pernah dan sesi aktif berjumlah nol

#### Catatan UI/UX

- Aksi ubah, nonaktifkan, dan reset password terjangkau dari halaman ini sesuai hak akses.

#### Di Luar Scope Story Ini

- Memutus sesi user lain satu per satu.

#### Dependensi

- US-WRH-OFC-USR-001.

---

## Ketertelusuran

| Requirement | Prioritas | Story |
|---|---|---|
| FR-WRH-OFC-USR-001 | Must | US-WRH-OFC-USR-001 |
| FR-WRH-OFC-USR-002 | Must | US-WRH-OFC-USR-002 |
| FR-WRH-OFC-USR-003 | Must | US-WRH-OFC-USR-002 |
| FR-WRH-OFC-USR-004 | Must | US-WRH-OFC-USR-003 |
| FR-WRH-OFC-USR-005 | Must | US-WRH-OFC-USR-004 |
| FR-WRH-OFC-USR-006 | Must | US-WRH-OFC-USR-005 |
| FR-WRH-OFC-USR-007 | Must | US-WRH-OFC-USR-006 |
| FR-WRH-OFC-USR-008 | Should | US-WRH-OFC-USR-007 |
| FR-WRH-OFC-USR-009 | Must | US-WRH-OFC-USR-008 |
| FR-WRH-OFC-USR-010 | Should | US-WRH-OFC-USR-009 |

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
