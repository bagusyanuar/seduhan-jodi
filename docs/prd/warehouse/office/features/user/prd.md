# PRD Fitur: User

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Office |
| **Kode ID** | `WRH-OFC-USR` |
| **PRD global area** | [../../prd.md](../../prd.md) |
| **Status** | Draft |
| **Versi** | 0.3 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Approver (client)** | Owner |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2027-01-01 |
| **Fase rilis** | Fase 0–1 |
| **Dokumen terkait** | [User stories](./user-stories.md), [spek modul `org`](../../../../../architecture/modules/org.md), [Login dan sesi](../auth/prd.md), [Role dan permission](../role/prd.md) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal. Aturan bersama dipindah ke spek modul `org` (ADR-0013) |
| 0.2 | 2026-12-27 | Developer warehouse | Username wajib, email opsional (BR-CORE-ORG-001, 011; keputusan epic #64); perubahan pada akun Owner khusus Owner (BR-CORE-ORG-017); lookup tanpa username |
| 0.3 | 2027-01-01 | Developer warehouse | Tautan ke user stories; bagian 13 disesuaikan dengan kontrak `org-contract.md` (ORG-T-06, ORG-T-08, bagian 8.3) |

---

## 1. Latar Belakang dan Masalah

Admin Yuli perlu membuat akun untuk staf, memberi role sesuai tugas, membantu staf yang lupa password, dan menutup akses staf yang keluar, tanpa bantuan tim developer. Data user sistem warehouse terpisah dari sistem cafe (BR-CORE-ORG-010).

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| Admin mandiri | Pembuatan akun dan reset password tanpa developer | 100% |
| Akses staf keluar tertutup | Sesi aktif setelah user dinonaktifkan | 0 |

## 3. Di Luar Scope (Non-Goals)

- Undangan user lewat email dan reset password mandiri (menyusul bersama layanan email).
- Data kepegawaian (jabatan, gaji, absensi): area HRIS. User dan karyawan adalah data berbeda; menghubungkan keduanya dibahas di PRD HRIS.
- Import user massal dari file (bisa ditambahkan jika jumlah user besar).

## 4. Pengguna dan Persona

| Persona | Kebutuhan utama di fitur ini |
|---|---|
| Admin sistem | Membuat dan mengelola user dengan cepat, mereset password |
| Owner | Mengawasi siapa punya akses apa |
| Semua pengguna | Mengubah nama tampilan sendiri |

## 5. Ringkasan Fitur

| Fitur | Deskripsi singkat | Prioritas | Fase |
|---|---|---|---|
| Daftar user | Cari, filter status dan role | Must | 1 |
| Buat user | Nama, username, email (opsional), role, password sementara | Must | 1 |
| Ubah user | Nama, username, email, role | Must | 1 |
| Nonaktifkan dan aktifkan kembali | Menutup dan membuka akses | Must | 1 |
| Reset password oleh admin | Password sementara baru, wajib ganti saat login | Must | 1 |
| Profil sendiri | Ubah nama tampilan | Should | 1 |
| Lookup user | Daftar ringkas untuk pilihan di fitur lain (misalnya approver) | Must | 1 |

## 6. Alur Pengguna (User Flow)

```mermaid
flowchart TD
    A[Admin: Tambah user] --> B[Isi nama, username, email opsional, role]
    B --> C[Sistem membuat password sementara]
    C --> D[Admin menyampaikan password sementara ke staf secara langsung]
    D --> E[Staf login: wajib ganti password]
    E --> F[Staf bekerja]
    F --> G{Staf lupa password?}
    G -- Ya --> H[Admin: Reset password] --> C
    F --> I{Staf keluar?}
    I -- Ya --> J[Admin: Nonaktifkan] --> K[Semua sesi diputus]
```

## 7. Functional Requirements

| ID | Requirement | Prioritas | Catatan |
|---|---|---|---|
| FR-WRH-OFC-USR-001 | Admin harus bisa melihat daftar user dengan pencarian (nama, username, email), filter status (aktif, nonaktif) dan role, serta pagination. | Must | |
| FR-WRH-OFC-USR-002 | Admin harus bisa membuat user dengan nama, username, email (opsional), dan minimal satu role. | Must | BR-CORE-ORG-001 |
| FR-WRH-OFC-USR-003 | Saat user dibuat, sistem harus membuat password sementara, menampilkannya **sekali** kepada admin, dan menandai user wajib ganti password. | Must | BR-CORE-ORG-013 |
| FR-WRH-OFC-USR-004 | Admin harus bisa mengubah nama, username, email, dan role user. Mengubah username atau email mencabut semua sesi user itu. | Must | BR-CORE-ORG-006 |
| FR-WRH-OFC-USR-005 | Admin harus bisa menonaktifkan user. Sistem harus mencabut semua sesi user itu saat itu juga. | Must | BR-CORE-ORG-006 |
| FR-WRH-OFC-USR-006 | Admin harus bisa mengaktifkan kembali user nonaktif. User itu login dengan password lamanya, atau admin mereset password-nya. | Must | |
| FR-WRH-OFC-USR-007 | Admin harus bisa mereset password user: sistem membuat password sementara baru, menampilkannya sekali, menandai wajib ganti password, dan mencabut semua sesi user itu. | Must | Pengganti lupa password di fase 1 |
| FR-WRH-OFC-USR-008 | User sebaiknya bisa mengubah nama tampilannya sendiri. Username, email, dan role hanya diubah admin. | Should | |
| FR-WRH-OFC-USR-009 | Sistem harus menyediakan lookup user aktif (`GET /users/lookup`) berisi ID dan nama saja. | Must | rule `rbac-lookup.md` |
| FR-WRH-OFC-USR-010 | Halaman detail user harus menampilkan status, role, waktu login terakhir, dan jumlah sesi aktif. | Should | |

## 8. Business Rules

Semua aturan user mengikuti [spek modul `org`](../../../../../architecture/modules/org.md) bagian 2.2 (BR-CORE-ORG-010 sampai 018). Tidak ada aturan khusus sistem warehouse.

## 9. Non-Functional Requirements

Mengikuti [spek modul `org`](../../../../../architecture/modules/org.md) bagian 3 (penyimpanan password sementara, audit, privasi lookup).

## 10. Role dan Permission

| Aksi | Permission | Semua user | Admin | Owner |
|---|---|---|---|---|
| Lihat daftar dan detail user | `org.user.view` | ❌ | ✅ | ✅ |
| Buat, ubah user | `org.user.manage` | ❌ | ✅ | ✅ |
| Nonaktifkan dan aktifkan kembali | `org.user.manage` | ❌ | ✅ | ✅ |
| Reset password user lain | `org.user.reset_password` | ❌ | ✅ | ✅ |
| Beri atau lepas role Owner | (khusus role Owner) | ❌ | ❌ | ✅ |
| Ubah, nonaktifkan, aktifkan kembali, atau reset password user pemegang role Owner | (khusus role Owner) | ❌ | ❌ | ✅ |
| Ubah nama tampilan sendiri | (login) | ✅ | ✅ | ✅ |
| Lookup user | (login) | ✅ | ✅ | ✅ |

## 11. Data dan Integrasi

### 11.1 Entitas Data Utama

User dan user-role: [spek modul `org`](../../../../../architecture/modules/org.md) bagian 4. Sistem warehouse tidak memakai `outlet_id` pada penugasan role.

### 11.2 Event yang Diterbitkan dan Dikonsumsi

| Event | Arah | Modul lawan | Keterangan |
|---|---|---|---|
| `org.user_deactivated` | Terbit | Semua modul | Modul yang menyimpan user sebagai approver atau penanggung jawab bisa bereaksi |

### 11.3 Integrasi Eksternal

Tidak ada.

## 12. Laporan

| Laporan | Isi | Filter | Pengguna |
|---|---|---|---|
| Daftar user dan role | User, status, role, login terakhir | Status, role | Admin, owner |

## 13. Edge Case dan Penanganan Error

| Situasi | Perilaku yang diharapkan |
|---|---|
| Username atau email sudah dipakai user lain (aktif atau nonaktif) | Ditolak dengan pesan "Username sudah digunakan user lain" atau "Email sudah digunakan user lain" |
| Admin menutup dialog password sementara sebelum mencatatnya | Admin melakukan reset password lagi; password lama tidak bisa ditampilkan ulang |
| Menonaktifkan owner terakhir | Ditolak (BR-CORE-ORG-016) |
| User dinonaktifkan saat sedang mengisi form | Simpan berikutnya langsung ditolak; data yang belum tersimpan hilang |
| Admin mengubah role user yang sedang login | Server menerapkan permission baru mulai request berikutnya; menu mengikuti saat aplikasi memuat ulang profil |

## 14. Acceptance Criteria

- [ ] Admin bisa membuat user dan melihat password sementara satu kali.
- [ ] User baru wajib ganti password saat login pertama.
- [ ] Reset password oleh admin memutus semua sesi user dan memaksa ganti password.
- [ ] User nonaktif tidak bisa login dan sesinya terputus.
- [ ] Username atau email duplikat ditolak, termasuk terhadap user nonaktif.
- [ ] Owner terakhir tidak bisa dinonaktifkan, admin tidak bisa memberi role Owner, dan admin tidak bisa mengubah atau mereset akun Owner.
- [ ] Semua perubahan user tercatat di audit.

## 15. Dependensi dan Risiko

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | Fitur `ROL` (role harus ada sebelum user dibuat) | Tinggi | Role bawaan di-seed oleh migration |
| Risiko | Password sementara disampaikan lewat saluran tidak aman (chat grup) | Sedang | Wajib ganti saat login pertama; panduan untuk admin |

## 16. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Apakah user perlu dihubungkan ke data karyawan di HRIS? | Owner | Terbuka | Dibahas di PRD HRIS |
| 2 | Kira-kira berapa user di sistem Yuli? Perlu import massal? | Manajemen Yuli | Terbuka | |

## 17. Lampiran

Tidak ada.
