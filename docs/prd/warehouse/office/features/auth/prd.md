# PRD Fitur: Login dan Sesi

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Office |
| **Kode ID** | `WRH-OFC-AUT` |
| **PRD global area** | [../../prd.md](../../prd.md) |
| **Status** | Draft |
| **Versi** | 0.4 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Approver (client)** | Owner |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2027-01-01 |
| **Fase rilis** | Fase 0–1 |
| **Dokumen terkait** | [User stories](./user-stories.md), [spek modul `org`](../../../../../architecture/modules/org.md), [User](../user/prd.md), [Role dan permission](../role/prd.md), rule `go-authentication.md` |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal. Aturan bersama dipindah ke spek modul `org` (ADR-0013) |
| 0.2 | 2026-12-27 | Developer warehouse | Login dengan email atau username (BR-CORE-ORG-001, keputusan epic #64); masa toleransi refresh 30 detik (FR-005) |
| 0.3 | 2026-12-29 | Developer warehouse | Ganti nama `packages/backoffice-core` menjadi `packages/web-core` (ADR-0015) |
| 0.4 | 2027-01-01 | Developer warehouse | Tautan ke user stories; bagian 13 disesuaikan dengan kontrak `org-contract.md` (ORG-T-06, ORG-T-08, bagian 8.3) |

---

## 1. Latar Belakang dan Masalah

Aplikasi `warehouse` butuh cara masuk yang aman. Pengguna gudang dan kantor sering bergantian memakai perangkat, ada staf yang keluar-masuk, dan sistem menyimpan data harga beli dan keuangan yang tidak boleh terlihat orang lain.

Fitur ini mengatur login dengan username atau email dan password, sesi, logout, penguncian setelah gagal berulang, ganti password, dan riwayat login. Keputusan produk diambil bersama owner pada 2026-12-25. Aturan yang sama di kedua sistem ada di [spek modul `org`](../../../../../architecture/modules/org.md); PRD ini berisi kebutuhan pengguna sistem warehouse.

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| Login cepat | Waktu respons login | < 1 detik (di luar jaringan) |
| Tahan tebak password | Percobaan login per akun sebelum dikunci | 5 |
| Sesi bisa diputus | Waktu sesi yang dicabut masih bisa memperbarui token | 0 (refresh langsung ditolak) |

## 3. Di Luar Scope (Non-Goals)

- Reset password mandiri lewat email (menyusul bersama layanan email). Fase 1: admin yang mereset (fitur `USR`).
- SSO dan MFA (menyusul, rule `go-authentication.md` bagian 6).
- Login perangkat POS dan PIN staff (area POS).
- "Ingat saya" yang berbeda dari aturan sesi standar.

## 4. Pengguna dan Persona

| Persona | Kebutuhan utama di fitur ini |
|---|---|
| Semua pengguna | Login cepat, tetap login selama bekerja, aman saat memakai perangkat bersama |
| Admin sistem | Melihat riwayat login, memutus sesi user yang dinonaktifkan |
| Owner | Akun pertama untuk menyiapkan sistem, akses darurat |

## 5. Ringkasan Fitur

| Fitur | Deskripsi singkat | Prioritas | Fase |
|---|---|---|---|
| Login | Username atau email, dan password; pesan gagal yang tidak membocorkan informasi | Must | 1 |
| Wajib ganti password pertama | User dengan password sementara harus mengganti sebelum memakai fitur lain | Must | 1 |
| Sesi | Access token pendek, refresh token di cookie, batas sesi | Must | 1 |
| Logout dan logout semua perangkat | Mengakhiri sesi saat ini atau semua sesi | Must | 1 |
| Penguncian sementara | Dikunci setelah gagal berulang | Must | 1 |
| Ganti password sendiri | Dengan password lama | Must | 1 |
| Daftar sesi aktif sendiri | Melihat dan memutus sesi tertentu | Should | 1 |
| Riwayat login | Catatan berhasil dan gagal, dilihat admin | Must | 1 |
| Akun setup | Owner pertama dibuat lewat perintah saat instalasi | Must | 1 |

## 6. Alur Pengguna (User Flow)

### 6.1 Login

```mermaid
flowchart TD
    A[Buka aplikasi] --> B{Masih punya sesi?}
    B -- Ya --> H[Masuk ke dashboard]
    B -- Tidak --> C[Halaman login: username atau email + password]
    C --> D{Akun terkunci?}
    D -- Ya --> E[Pesan: coba lagi setelah waktu tertentu]
    D -- Tidak --> F{Username/email dan password benar, user aktif?}
    F -- Tidak --> G[Pesan umum: email/username atau password salah. Hitung gagal]
    F -- Ya --> I{Wajib ganti password?}
    I -- Ya --> J[Halaman ganti password]
    J --> H
    I -- Tidak --> H
```

### 6.2 Sesi berjalan

```mermaid
sequenceDiagram
    participant W as Aplikasi web
    participant A as API sistem
    W->>A: Request dengan access token (15 menit)
    A-->>W: 401 token kedaluwarsa
    W->>A: POST /auth/refresh (cookie refresh token)
    A->>A: Cek sesi aktif, belum lewat 7 hari tidak dipakai dan 30 hari sejak login
    A-->>W: Access token baru + refresh token baru (rotasi)
    W->>A: Ulangi request
```

## 7. Functional Requirements

| ID | Requirement | Prioritas | Catatan |
|---|---|---|---|
| FR-WRH-OFC-AUT-001 | Sistem harus menyediakan login dengan username atau email (satu isian) dan password di halaman login aplikasi `warehouse`. | Must | BR-CORE-ORG-001 |
| FR-WRH-OFC-AUT-002 | Sistem harus menolak login untuk user yang dinonaktifkan, dengan pesan yang sama seperti kredensial salah. | Must | BR-CORE-ORG-007 |
| FR-WRH-OFC-AUT-003 | Setelah login berhasil, sistem harus menerbitkan access token dan membuat sesi baru dengan refresh token di cookie. | Must | |
| FR-WRH-OFC-AUT-004 | Aplikasi web harus memperbarui access token secara otomatis lewat refresh token tanpa meminta login ulang selama sesi masih berlaku. | Must | |
| FR-WRH-OFC-AUT-005 | Setiap refresh harus mengganti refresh token, dan pemakaian ulang token lama harus mencabut sesi itu. | Must | BR-CORE-ORG-008; token yang dirotasi request lain kurang dari 30 detik sebelumnya ditolak tanpa mencabut sesi |
| FR-WRH-OFC-AUT-006 | Sistem harus mengakhiri sesi yang tidak dipakai selama 7 hari, dan sesi yang sudah berumur 30 hari sejak login, apa pun aktivitasnya. | Must | BR-CORE-ORG-003 |
| FR-WRH-OFC-AUT-007 | User harus bisa logout, yang mencabut sesi saat ini dan menghapus cookie refresh token. | Must | |
| FR-WRH-OFC-AUT-008 | User harus bisa "keluar dari semua perangkat", yang mencabut semua sesinya. | Must | |
| FR-WRH-OFC-AUT-009 | User sebaiknya bisa melihat daftar sesi aktifnya (perangkat atau browser, IP, waktu terakhir dipakai) dan memutus sesi tertentu. | Should | |
| FR-WRH-OFC-AUT-010 | User yang ditandai wajib ganti password harus diarahkan ke halaman ganti password setelah login. | Must | BR-CORE-ORG-014 |
| FR-WRH-OFC-AUT-011 | User harus bisa mengganti password sendiri dengan memasukkan password lama dan password baru. | Must | |
| FR-WRH-OFC-AUT-012 | Setelah ganti password, sistem harus mencabut semua sesi lain milik user itu, kecuali sesi yang sedang dipakai. | Must | BR-CORE-ORG-006 |
| FR-WRH-OFC-AUT-013 | Sistem harus mengunci login untuk satu user (atau satu isian yang tidak dikenali) selama 15 menit setelah 5 kali gagal berturut-turut. | Must | BR-CORE-ORG-004 |
| FR-WRH-OFC-AUT-014 | Sistem harus mencatat setiap percobaan login (berhasil atau gagal, alasan gagal untuk internal, username atau email yang dicoba, IP, user agent, waktu). | Must | NFR-CORE-ORG-005 |
| FR-WRH-OFC-AUT-015 | Admin harus bisa melihat riwayat login semua user, dengan filter user, hasil, dan rentang tanggal. | Must | |
| FR-WRH-OFC-AUT-016 | Sistem harus menyediakan perintah setup di server untuk membuat company pertama, lokasi gudang, dan akun owner pertama. | Must | BR-CORE-ORG-018 |
| FR-WRH-OFC-AUT-017 | Endpoint `/.well-known/jwks.json` harus menyajikan kunci publik sistem warehouse. | Must | |
| FR-WRH-OFC-AUT-018 | Sistem harus menyediakan endpoint profil (`GET /auth/me`) yang mengembalikan user, company, dan daftar permission user, untuk membangun menu aplikasi. | Must | |

## 8. Business Rules

Semua aturan login dan sesi mengikuti [spek modul `org`](../../../../../architecture/modules/org.md) bagian 2.1 (BR-CORE-ORG-001 sampai 009). Tidak ada aturan khusus sistem warehouse.

## 9. Non-Functional Requirements

NFR keamanan, audit, dan performa mengikuti [spek modul `org`](../../../../../architecture/modules/org.md) bagian 3.

| ID | Kategori | Requirement |
|---|---|---|
| NFR-WRH-OFC-AUT-001 | Offline | Tidak berlaku: aplikasi `warehouse` adalah aplikasi web dan butuh koneksi. |

## 10. Role dan Permission

| Aksi | Semua user | Admin | Owner |
|---|---|---|---|
| Login, logout, logout semua perangkat, ganti password sendiri | ✅ | ✅ | ✅ |
| Lihat dan putus sesi sendiri | ✅ | ✅ | ✅ |
| Lihat riwayat login semua user (`org.login_history.view`) | ❌ | ✅ | ✅ |

## 11. Data dan Integrasi

### 11.1 Entitas Data Utama

Identitas login, sesi, dan percobaan login: [spek modul `org`](../../../../../architecture/modules/org.md) bagian 4.

### 11.2 Event yang Diterbitkan dan Dikonsumsi

Tidak ada event lintas modul. Semua modul memakai token dan `pkg/contextutil` untuk identitas.

### 11.3 Integrasi Eksternal

Tidak ada di fase 1.

## 12. Laporan

| Laporan | Isi | Filter | Pengguna |
|---|---|---|---|
| Riwayat login | Waktu, user atau username/email yang dicoba, hasil, IP, perangkat | User, hasil, tanggal | Admin, owner |

## 13. Edge Case dan Penanganan Error

| Situasi | Perilaku yang diharapkan |
|---|---|
| Dua tab browser memperbarui token bersamaan | Satu perpanjangan per tab; tab yang kalah cepat mengulang perpanjangan sekali, dan sesi tidak dicabut (BR-CORE-ORG-008) |
| Refresh token lama dipakai lagi | Sesi itu dicabut seluruhnya, user harus login ulang (FR-WRH-OFC-AUT-005) |
| User dinonaktifkan saat sedang login | Semua sesinya dicabut dan request berikutnya langsung ditolak |
| Admin mereset password user yang sedang login | Semua sesi user dicabut, login berikutnya wajib ganti password |
| Perintah setup dijalankan saat sudah ada user | Ditolak tanpa mengubah data |
| Jam server dan perangkat berbeda sedikit | Toleransi waktu kecil saat verifikasi token (rule `go-authentication.md`) |
| API dijalankan lebih dari satu instance | Penguncian harus memakai penyimpanan bersama, bukan memori (rule `go-architecture.md` bagian 4) |

## 14. Acceptance Criteria

- [ ] User aktif bisa login dengan username atau email, dan password yang benar, dan tetap login saat access token berakhir.
- [ ] Username atau email tidak terdaftar, password salah, dan user nonaktif menghasilkan pesan yang sama.
- [ ] Gagal 5 kali berturut-turut mengunci user itu 15 menit, baik lewat username maupun email.
- [ ] User dengan password sementara tidak bisa membuka fitur lain sebelum mengganti password.
- [ ] Logout semua perangkat mencabut semua sesi, dan sesi yang dicabut tidak bisa refresh.
- [ ] Refresh token yang sudah dirotasi tidak bisa dipakai ulang, dan pemakaian ulang mencabut sesi itu.
- [ ] Sesi berakhir setelah 7 hari tidak dipakai atau 30 hari sejak login.
- [ ] Admin bisa melihat riwayat login dengan filter.
- [ ] Token dari sistem lain ditolak (sudah diuji di `pkg/jwt`).

## 15. Dependensi dan Risiko

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | `pkg/jwt`, `pkg/password`, `pkg/limiter`, `pkg/validator`, `pkg/contextutil` | Tinggi | Sudah ada di `packages/go-core` |
| Dependensi | Modul `org` di `packages/go-core` (spek bersama), `platform/middleware`, dan `packages/web-core` (sesi di aplikasi web) | Tinggi | Fase 0 (ADR-0011, ADR-0015) |
| Risiko | Limiter in-memory | Sedang | Ganti ke PostgreSQL sebelum API dijalankan lebih dari satu instance |

## 16. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Lihat pertanyaan terbuka di spek modul `org` (pengaturan angka sesi, masa simpan riwayat login). | - | - | |

## 17. Lampiran

Keputusan produk A1–A11 (2026-12-25): admin membuat user dengan password sementara dan wajib ganti saat login pertama; admin yang mereset password; aturan password; penguncian 5 kali 15 menit; sesi 7 hari tidak dipakai dan maksimal 30 hari; boleh banyak perangkat dengan logout semua perangkat; role bawaan dan role buatan admin; user dinonaktifkan, bukan dihapus; riwayat login; akun pertama lewat perintah setup; MFA menyusul bersama SSO.
