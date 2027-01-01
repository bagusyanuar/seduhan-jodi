# User Stories: Login dan Sesi

| | |
|---|---|
| **Kode ID** | `WRH-OFC-AUT` |
| **PRD fitur** | [prd.md](./prd.md) |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Terakhir diperbarui** | 2027-01-01 |

## Daftar Story

| ID | Judul | Epic | Prioritas | Fase | Status |
|---|---|---|---|---|---|
| US-WRH-OFC-AUT-001 | Login dengan username atau email | Login | Must | 1 | Draft |
| US-WRH-OFC-AUT-002 | Pesan gagal login yang seragam | Login | Must | 1 | Draft |
| US-WRH-OFC-AUT-003 | Penguncian setelah gagal berulang | Login | Must | 1 | Draft |
| US-WRH-OFC-AUT-004 | Tetap login selama sesi berlaku | Sesi | Must | 1 | Draft |
| US-WRH-OFC-AUT-005 | Logout | Sesi | Must | 1 | Draft |
| US-WRH-OFC-AUT-006 | Keluar dari semua perangkat | Sesi | Must | 1 | Draft |
| US-WRH-OFC-AUT-007 | Wajib ganti password sementara | Login | Must | 1 | Draft |
| US-WRH-OFC-AUT-008 | Ganti password sendiri | Password | Must | 1 | Draft |
| US-WRH-OFC-AUT-009 | Lihat dan putus sesi sendiri | Sesi | Should | 1 | Draft |
| US-WRH-OFC-AUT-010 | Lihat riwayat login | Riwayat dan setup | Must | 1 | Draft |
| US-WRH-OFC-AUT-011 | Setup akun owner pertama | Riwayat dan setup | Must | 1 | Draft |
| US-WRH-OFC-AUT-012 | Akun dan sesi hanya berlaku di sistem warehouse | Login | Must | 1 | Draft |
| US-WRH-OFC-AUT-013 | Menu sesuai hak akses | Login | Must | 1 | Draft |

---

## Epic: Login

Masuk ke aplikasi, penolakan dan penguncian, serta akses awal setelah login.

### US-WRH-OFC-AUT-001: Login dengan username atau email

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-AUT-001, FR-WRH-OFC-AUT-003, BR-CORE-ORG-001, BR-CORE-ORG-005 |

**Sebagai** pengguna,
**saya ingin** masuk dengan username atau email dan password lewat satu isian,
**agar** bisa mulai bekerja tanpa harus mengingat isian mana yang didaftarkan.

#### Konteks

Setiap user punya username, email opsional. Staf gudang tanpa email tetap bisa login. Satu user boleh login di beberapa perangkat.

#### Acceptance Criteria

**Skenario 1: Login dengan username**

- **Diberikan** user aktif `andi.gudang` sudah punya password sendiri
- **Ketika** ia memasukkan username dan password yang benar
- **Maka** ia masuk ke aplikasi dan melihat dashboard

**Skenario 2: Email dengan huruf besar dan spasi di awal atau akhir**

- **Diberikan** user aktif dengan email `budi@yuli.id`
- **Ketika** ia memasukkan ` Budi@Yuli.id ` dan password yang benar
- **Maka** login berhasil, sama seperti memasukkan `budi@yuli.id`

**Skenario 3: Login di perangkat kedua**

- **Diberikan** user sudah login di komputer kantor
- **Ketika** ia login di tablet gudang
- **Maka** login berhasil
- **Dan** sesi di komputer kantor tetap bisa dipakai

#### Catatan UI/UX

- Halaman login berisi satu isian "Username atau email" dan satu isian password.
- Semua pesan berbahasa Indonesia (NFR-WRH-OFC-001).

#### Di Luar Scope Story Ini

- Reset password mandiri, SSO, MFA, dan "ingat saya".

#### Dependensi

- US-WRH-OFC-AUT-011 (akun pertama harus sudah ada).

---

### US-WRH-OFC-AUT-002: Pesan gagal login yang seragam

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-AUT-002, BR-CORE-ORG-007 |

**Sebagai** pengguna,
**saya ingin** mendapat pesan yang sama apa pun penyebab gagalnya login,
**agar** orang luar tidak bisa menebak akun mana yang terdaftar atau nonaktif.

#### Konteks

Pengecualian hanya untuk akun yang terkunci (US-WRH-OFC-AUT-003), yang menampilkan waktu buka kunci.

#### Acceptance Criteria

**Skenario 1: Username atau email tidak terdaftar**

- **Diberikan** tidak ada user dengan username `tidak.ada`
- **Ketika** seseorang mencoba login dengan `tidak.ada`
- **Maka** tampil pesan "Email/username atau password salah"

**Skenario 2: Password salah**

- **Diberikan** user aktif `andi.gudang`
- **Ketika** ia memasukkan password yang salah
- **Maka** tampil pesan "Email/username atau password salah"

**Skenario 3: User nonaktif dengan password benar**

- **Diberikan** user `sari.lama` sudah dinonaktifkan
- **Ketika** ia login dengan password yang benar
- **Maka** ia tidak bisa masuk
- **Dan** tampil pesan "Email/username atau password salah"

**Skenario 4: Login yang berhasil**

- **Diberikan** user aktif dengan password yang benar
- **Ketika** ia login
- **Maka** ia masuk tanpa pesan kesalahan

#### Catatan UI/UX

- Pesan tampil di halaman login tanpa menandai isian mana yang salah.

#### Di Luar Scope Story Ini

- Penguncian setelah gagal berulang (US-WRH-OFC-AUT-003).

#### Dependensi

- US-WRH-OFC-AUT-001.

---

### US-WRH-OFC-AUT-003: Penguncian setelah gagal berulang

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-AUT-013, BR-CORE-ORG-004, BR-CORE-ORG-007 |

**Sebagai** pengguna,
**saya ingin** akun saya terkunci sementara setelah gagal login berulang,
**agar** password saya tidak bisa ditebak terus-menerus.

#### Konteks

Bawaan: terkunci 15 menit setelah 5 kali gagal berturut-turut. Angka ini konfigurasi server; apakah perlu diatur lewat menu masih terbuka (spek `org` pertanyaan 1).

#### Acceptance Criteria

**Skenario 1: Gagal kelima mengunci akun**

- **Diberikan** user `andi.gudang` sudah gagal 4 kali berturut-turut
- **Ketika** ia gagal sekali lagi pada pukul 10.00
- **Maka** pada percobaan berikutnya akunnya terkunci sampai pukul 10.15
- **Dan** waktu buka kunci ditampilkan

**Skenario 2: Username dan email berbagi hitungan**

- **Diberikan** user punya username `budi` dan email `budi@yuli.id`
- **Dan** ia sudah gagal 3 kali memakai username
- **Ketika** ia gagal 2 kali memakai email
- **Maka** akunnya terkunci, baik untuk username maupun email

**Skenario 3: Password benar saat terkunci**

- **Diberikan** akun terkunci sampai pukul 10.15
- **Ketika** pukul 10.05 user memasukkan password yang benar
- **Maka** login ditolak dengan waktu buka kunci yang sama
- **Dan** kunci tidak diperpanjang

**Skenario 4: Login berhasil mereset hitungan**

- **Diberikan** user sudah gagal 4 kali
- **Ketika** ia login dengan benar, logout, lalu gagal sekali
- **Maka** akunnya tidak terkunci

**Skenario 5: Isian yang tidak dikenal juga dikunci**

- **Diberikan** tidak ada user `tidak.ada`
- **Ketika** seseorang gagal 5 kali berturut-turut memakai `tidak.ada`
- **Maka** percobaan berikutnya dengan isian itu ditolak sebagai terkunci, sama seperti akun yang ada

#### Catatan UI/UX

- Pesan terkunci menyebut jam buka kunci.

#### Di Luar Scope Story Ini

- Membuka kunci secara manual oleh admin.

#### Dependensi

- US-WRH-OFC-AUT-001, US-WRH-OFC-AUT-002.

---

### US-WRH-OFC-AUT-007: Wajib ganti password sementara

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-AUT-010, BR-CORE-ORG-002, BR-CORE-ORG-013, BR-CORE-ORG-014 |

**Sebagai** pengguna,
**saya ingin** diminta mengganti password sementara saat pertama login,
**agar** hanya saya yang mengetahui password akun saya.

#### Konteks

Password sementara dibuat sistem saat akun dibuat atau direset admin.

#### Acceptance Criteria

**Skenario 1: Diarahkan setelah login**

- **Diberikan** user dengan password sementara
- **Ketika** ia login
- **Maka** ia diarahkan ke halaman ganti password

**Skenario 2: Membuka halaman lain lewat alamat**

- **Diberikan** user belum mengganti password sementara
- **Ketika** ia mengetik alamat halaman lain di browser
- **Maka** halaman itu tidak terbuka dan ia tetap diminta mengganti password

**Skenario 3: Password baru terlalu lemah**

- **Diberikan** user di halaman ganti password
- **Ketika** ia memasukkan `gudang2026`
- **Maka** password ditolak
- **Dan** ditampilkan aturan yang belum dipenuhi: huruf besar dan karakter spesial

**Skenario 4: Bekerja setelah mengganti**

- **Diberikan** user di halaman ganti password
- **Ketika** ia memasukkan password baru yang memenuhi aturan
- **Maka** password tersimpan dan ia bisa memakai fitur sesuai hak aksesnya

#### Catatan UI/UX

- Aturan password (minimal 8 karakter, huruf besar, angka, karakter spesial) terlihat sebelum user mengetik.

#### Di Luar Scope Story Ini

- Ganti password biasa (US-WRH-OFC-AUT-008).

#### Dependensi

- US-WRH-OFC-AUT-001; US-WRH-OFC-AUT-011 atau US-WRH-OFC-USR-002.

---

### US-WRH-OFC-AUT-012: Akun dan sesi hanya berlaku di sistem warehouse

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-AUT-017, BR-CORE-ORG-010 |

**Sebagai** Owner (`OWN`),
**saya ingin** akun dan sesi sistem warehouse terpisah dari sistem cafe,
**agar** akses ke satu bisnis tidak otomatis membuka bisnis lain.

#### Konteks

Sistem warehouse punya kunci pengaman sesinya sendiri. Owner punya akun terpisah di setiap sistem.

#### Acceptance Criteria

**Skenario 1: Sesi cafe dipakai di warehouse**

- **Diberikan** seseorang hanya login di sistem cafe
- **Ketika** sesi cafe itu dipakai untuk membuka data warehouse
- **Maka** akses ditolak

**Skenario 2: Akses di sistem cafe tidak terpengaruh**

- **Diberikan** owner punya akun di kedua sistem
- **Ketika** akun warehouse-nya dikunci atau sesinya diakhiri
- **Maka** akses owner di sistem cafe tetap berjalan

#### Catatan UI/UX

- Tidak berlaku.

#### Di Luar Scope Story Ini

- Single sign-on antar sistem.

#### Dependensi

- US-WRH-OFC-AUT-001; sistem cafe untuk pengujian silang.

---

### US-WRH-OFC-AUT-013: Menu sesuai hak akses

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-AUT-018, BR-CORE-ORG-019, BR-CORE-ORG-025 |

**Sebagai** pengguna,
**saya ingin** hanya melihat menu yang boleh saya pakai,
**agar** saya tidak bingung dan tidak masuk ke fitur di luar tugas saya.

#### Konteks

Hak akses user adalah gabungan permission semua role aktifnya.

#### Acceptance Criteria

**Skenario 1: Menu sesuai permission**

- **Diberikan** user hanya memegang role Staf gudang
- **Ketika** ia login
- **Maka** menu hanya berisi fitur yang diizinkan role itu

**Skenario 2: Beberapa role**

- **Diberikan** user memegang dua role
- **Ketika** ia login
- **Maka** menu berisi gabungan fitur dari kedua role

**Skenario 3: Membuka halaman terlarang lewat alamat**

- **Diberikan** user tanpa hak mengelola user
- **Ketika** ia mengetik alamat halaman daftar user
- **Maka** halaman tidak terbuka dan tidak ada data yang tampil

#### Catatan UI/UX

- Menu yang tidak diizinkan disembunyikan, bukan ditampilkan dalam keadaan nonaktif.

#### Di Luar Scope Story Ini

- Mengatur permission (fitur `ROL`).

#### Dependensi

- US-WRH-OFC-AUT-001; role bawaan (US-WRH-OFC-ROL-001).

---

## Epic: Sesi

Lama sesi, logout, dan pengelolaan sesi sendiri.

### US-WRH-OFC-AUT-004: Tetap login selama sesi berlaku

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-AUT-004, FR-WRH-OFC-AUT-005, FR-WRH-OFC-AUT-006, BR-CORE-ORG-003, BR-CORE-ORG-008 |

**Sebagai** pengguna,
**saya ingin** tetap login selama saya masih memakai aplikasi,
**agar** pekerjaan tidak terputus, tetapi sesi yang terlantar atau disalin tidak bisa dipakai selamanya.

#### Konteks

Bawaan: sesi berakhir jika tidak dipakai 7 hari, atau 30 hari sejak login. Perpanjangan berjalan di belakang layar kira-kira setiap 15 menit.

#### Acceptance Criteria

**Skenario 1: Perpanjangan tanpa terasa**

- **Diberikan** user sudah login dan sedang mengisi halaman
- **Ketika** masa berlaku akses 15 menitnya habis lalu ia melakukan aksi
- **Maka** aksi berhasil tanpa diminta login ulang
- **Dan** ia tetap berada di halaman yang sama

**Skenario 2: Dua tab memperpanjang bersamaan**

- **Diberikan** aplikasi terbuka di dua tab pada browser yang sama
- **Ketika** kedua tab memperpanjang sesi pada saat yang hampir sama
- **Maka** kedua tab tetap login

**Skenario 3: Data sesi lama dipakai lagi**

- **Diberikan** data sesi user disalin, lalu sesi aslinya sudah diperpanjang lebih dari 30 detik yang lalu
- **Ketika** salinan lama itu dipakai untuk memperpanjang sesi
- **Maka** permintaan ditolak
- **Dan** sesi itu dicabut seluruhnya, sehingga user harus login ulang

**Skenario 4: Tidak dipakai 7 hari**

- **Diberikan** user login lalu tidak membuka aplikasi selama 8 hari
- **Ketika** ia membuka aplikasi lagi
- **Maka** ia diarahkan ke halaman login

**Skenario 5: Sudah 30 hari sejak login**

- **Diberikan** user memakai aplikasi setiap hari sejak login 30 hari yang lalu
- **Ketika** ia melakukan aksi setelah batas 30 hari lewat
- **Maka** ia diarahkan ke halaman login

#### Catatan UI/UX

- Saat sesi berakhir, tampil halaman login tanpa pesan teknis.

#### Di Luar Scope Story Ini

- Pilihan "ingat saya".

#### Dependensi

- US-WRH-OFC-AUT-001.

---

### US-WRH-OFC-AUT-005: Logout

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-AUT-007 |

**Sebagai** pengguna,
**saya ingin** keluar dari aplikasi di perangkat ini,
**agar** orang berikutnya yang memakai perangkat tidak bisa memakai akun saya.

#### Konteks

Perangkat gudang dan kantor sering dipakai bergantian.

#### Acceptance Criteria

**Skenario 1: Logout**

- **Diberikan** user sudah login
- **Ketika** ia memilih logout
- **Maka** ia kembali ke halaman login

**Skenario 2: Tombol Back setelah logout**

- **Diberikan** user baru saja logout
- **Ketika** seseorang menekan tombol Back di browser
- **Maka** tidak ada data aplikasi yang tampil
- **Dan** halaman login yang ditampilkan

**Skenario 3: Perangkat lain tetap login**

- **Diberikan** user login di komputer dan tablet
- **Ketika** ia logout di komputer
- **Maka** sesi di tablet tetap bisa dipakai

#### Catatan UI/UX

- Tidak ada catatan tambahan.

#### Di Luar Scope Story Ini

- Keluar dari semua perangkat (US-WRH-OFC-AUT-006).

#### Dependensi

- US-WRH-OFC-AUT-001.

---

### US-WRH-OFC-AUT-006: Keluar dari semua perangkat

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-AUT-008, BR-CORE-ORG-005 |

**Sebagai** pengguna,
**saya ingin** mengakhiri semua sesi saya sekaligus,
**agar** akun saya aman jika ada perangkat yang hilang atau lupa di-logout.

#### Konteks

Satu user boleh punya beberapa sesi aktif.

#### Acceptance Criteria

**Skenario 1: Semua sesi berakhir**

- **Diberikan** user login di komputer dan tablet
- **Ketika** di komputer ia memilih "keluar dari semua perangkat"
- **Maka** ia kembali ke halaman login di komputer

**Skenario 2: Perangkat lain ditolak pada aksi berikutnya**

- **Diberikan** user sudah memilih "keluar dari semua perangkat" dari komputer
- **Ketika** seseorang melakukan aksi di tablet
- **Maka** aksi ditolak dan tampil halaman login

#### Catatan UI/UX

- Tidak ada catatan tambahan.

#### Di Luar Scope Story Ini

- Memutus satu sesi tertentu (US-WRH-OFC-AUT-009).

#### Dependensi

- US-WRH-OFC-AUT-005.

---

### US-WRH-OFC-AUT-009: Lihat dan putus sesi sendiri

| | |
|---|---|
| **Prioritas** | Should |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-AUT-009, BR-CORE-ORG-005 |

**Sebagai** pengguna,
**saya ingin** melihat daftar sesi aktif saya dan memutus yang tidak saya kenali,
**agar** saya bisa mengamankan akun tanpa mengakhiri semua sesi.

#### Konteks

Perangkat dikenali dari browser, IP, dan waktu terakhir dipakai.

#### Acceptance Criteria

**Skenario 1: Melihat daftar sesi**

- **Diberikan** user login di komputer dan tablet
- **Ketika** ia membuka daftar sesi aktif
- **Maka** tampil dua sesi dengan perangkat atau browser, IP, dan waktu terakhir dipakai
- **Dan** sesi yang sedang dipakai diberi tanda

**Skenario 2: Memutus satu sesi**

- **Diberikan** daftar menampilkan sesi tablet
- **Ketika** user memutus sesi itu
- **Maka** sesi hilang dari daftar
- **Dan** aksi berikutnya di tablet ditolak

#### Catatan UI/UX

- Sesi yang sedang dipakai ditandai jelas supaya tidak terputus tanpa sengaja.

#### Di Luar Scope Story Ini

- Melihat atau memutus sesi user lain.

#### Dependensi

- US-WRH-OFC-AUT-001.

---

## Epic: Password

Penggantian password oleh user sendiri.

### US-WRH-OFC-AUT-008: Ganti password sendiri

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-AUT-011, FR-WRH-OFC-AUT-012, BR-CORE-ORG-002, BR-CORE-ORG-004, BR-CORE-ORG-006 |

**Sebagai** pengguna,
**saya ingin** mengganti password saya sendiri,
**agar** akun saya tetap aman jika password diketahui orang lain.

#### Konteks

Mengganti password mengakhiri sesi lain milik user, kecuali sesi yang sedang dipakai.

#### Acceptance Criteria

**Skenario 1: Berhasil mengganti**

- **Diberikan** user login di komputer dan tablet
- **Ketika** di komputer ia memasukkan password lama yang benar dan password baru yang valid
- **Maka** password diganti
- **Dan** sesi di komputer tetap aktif, sesi di tablet berakhir

**Skenario 2: Password lama salah**

- **Diberikan** user di halaman ganti password
- **Ketika** ia memasukkan password lama yang salah
- **Maka** password tidak diganti
- **Dan** percobaan itu ikut dihitung menuju penguncian (US-WRH-OFC-AUT-003)

**Skenario 3: Password baru sama dengan yang lama**

- **Diberikan** user di halaman ganti password
- **Ketika** ia memasukkan password baru yang sama dengan password saat ini
- **Maka** password ditolak

#### Catatan UI/UX

- Pesan penolakan menyebut aturan yang belum dipenuhi.

#### Di Luar Scope Story Ini

- Reset password oleh admin (US-WRH-OFC-USR-006).

#### Dependensi

- US-WRH-OFC-AUT-001.

---

## Epic: Riwayat dan setup

Jejak percobaan login dan pembuatan akun pertama.

### US-WRH-OFC-AUT-010: Lihat riwayat login

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-AUT-014, FR-WRH-OFC-AUT-015, BR-CORE-ORG-007 |

**Sebagai** Admin sistem (`ADM`),
**saya ingin** melihat riwayat percobaan login semua user,
**agar** saya bisa menelusuri akses yang mencurigakan dan membantu user yang gagal login.

#### Konteks

Setiap percobaan dicatat. Masa simpan yang diusulkan 1 tahun (spek `org` pertanyaan 2, terbuka). Siapa yang menjadi admin sistem masih terbuka (OFC2).

#### Acceptance Criteria

**Skenario 1: Menyaring riwayat**

- **Diberikan** ada percobaan berhasil dan gagal dari beberapa user
- **Ketika** admin menyaring menurut user, hasil, dan rentang tanggal
- **Maka** hanya percobaan yang cocok yang tampil, dengan waktu, user, hasil, IP, dan perangkat

**Skenario 2: Isian yang tidak dikenal**

- **Diberikan** seseorang mencoba login dengan `tidak.ada`
- **Ketika** admin membuka riwayat
- **Maka** percobaan itu tampil dengan isian `tidak.ada` apa adanya, tanpa user

**Skenario 3: Alasan gagal hanya terlihat di sini**

- **Diberikan** user nonaktif mencoba login
- **Ketika** admin membuka riwayat
- **Maka** alasan sebenarnya terlihat di riwayat
- **Dan** user itu sendiri hanya melihat pesan umum di halaman login

**Skenario 4: Tanpa hak akses**

- **Diberikan** user tanpa hak melihat riwayat login
- **Ketika** ia mencoba membuka halaman riwayat
- **Maka** akses ditolak

#### Catatan UI/UX

- Urutan terbaru di atas, dengan pagination.

#### Di Luar Scope Story Ini

- Mengunduh riwayat dan menghapus data lama.

#### Dependensi

- US-WRH-OFC-AUT-001.

---

### US-WRH-OFC-AUT-011: Setup akun owner pertama

| | |
|---|---|
| **Prioritas** | Must |
| **Fase** | 1 |
| **Estimasi** | Ditentukan saat breakdown FE |
| **Status** | Draft |
| **Requirement terkait** | FR-WRH-OFC-AUT-016, BR-CORE-ORG-013, BR-CORE-ORG-018 |

**Sebagai** Owner (`OWN`),
**saya ingin** company, gudang, dan akun owner pertama dibuat saat instalasi,
**agar** sistem bisa langsung dipakai tanpa mengisi data awal secara manual.

#### Konteks

Setup dijalankan di server oleh tim teknis atas nama owner. Hanya berjalan jika belum ada user.

#### Acceptance Criteria

**Skenario 1: Setup pada sistem kosong**

- **Diberikan** sistem belum punya user
- **Ketika** perintah setup dijalankan
- **Maka** company, lokasi gudang, dan akun owner dibuat
- **Dan** password sementara ditampilkan satu kali

**Skenario 2: Setup dijalankan lagi**

- **Diberikan** sistem sudah punya user
- **Ketika** perintah setup dijalankan
- **Maka** perintah ditolak
- **Dan** tidak ada data yang berubah

#### Catatan UI/UX

- Tidak ada layar web; setup lewat perintah di server.

#### Di Luar Scope Story Ini

- Wizard pengaturan awal di web.

#### Dependensi

- Tidak ada.

---

## Ketertelusuran

| Requirement | Prioritas | Story |
|---|---|---|
| FR-WRH-OFC-AUT-001 | Must | US-WRH-OFC-AUT-001 |
| FR-WRH-OFC-AUT-002 | Must | US-WRH-OFC-AUT-002 |
| FR-WRH-OFC-AUT-003 | Must | US-WRH-OFC-AUT-001 |
| FR-WRH-OFC-AUT-004 | Must | US-WRH-OFC-AUT-004 |
| FR-WRH-OFC-AUT-005 | Must | US-WRH-OFC-AUT-004 |
| FR-WRH-OFC-AUT-006 | Must | US-WRH-OFC-AUT-004 |
| FR-WRH-OFC-AUT-007 | Must | US-WRH-OFC-AUT-005 |
| FR-WRH-OFC-AUT-008 | Must | US-WRH-OFC-AUT-006 |
| FR-WRH-OFC-AUT-009 | Should | US-WRH-OFC-AUT-009 |
| FR-WRH-OFC-AUT-010 | Must | US-WRH-OFC-AUT-007 |
| FR-WRH-OFC-AUT-011 | Must | US-WRH-OFC-AUT-008 |
| FR-WRH-OFC-AUT-012 | Must | US-WRH-OFC-AUT-008 |
| FR-WRH-OFC-AUT-013 | Must | US-WRH-OFC-AUT-003 |
| FR-WRH-OFC-AUT-014 | Must | US-WRH-OFC-AUT-010 |
| FR-WRH-OFC-AUT-015 | Must | US-WRH-OFC-AUT-010 |
| FR-WRH-OFC-AUT-016 | Must | US-WRH-OFC-AUT-011 |
| FR-WRH-OFC-AUT-017 | Must | US-WRH-OFC-AUT-012 |
| FR-WRH-OFC-AUT-018 | Must | US-WRH-OFC-AUT-013 |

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
