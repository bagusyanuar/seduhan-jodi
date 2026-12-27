# PRD Global: Office (Sistem Warehouse)

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Office |
| **Kode ID** | `WRH-OFC` (sistem `WRH`, area `OFC`) |
| **Permukaan (app)** | `warehouse` (web) |
| **Modul backend** | `org` |
| **Status** | Draft |
| **Versi** | 0.2 |
| **Pemilik area** | Developer sistem warehouse. Perilaku modul `org` yang sama di kedua sistem ada di spek bersama |
| **Approver (client)** | Owner |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2026-12-27 |
| **Dokumen terkait** | [Index sistem warehouse](../README.md), [spek modul `org`](../../../architecture/modules/org.md), [Overview produk](../../overview.md), [Persona](../../personas.md), [ADR-0010](../../../architecture/adr/0010-separate-systems-per-management.md), [ADR-0013](../../../architecture/adr/0013-docs-per-system.md), rule `go-authentication.md` |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal: login, user, role untuk sistem warehouse. Aturan bersama di spek modul `org` (ADR-0013) |
| 0.2 | 2026-12-27 | Tech lead project | PRD fitur `CMP` (Draft); baris status pajak di matriks role; aturan BR-CORE-ORG-001 sampai 029 |

---

## 1. Latar Belakang dan Masalah

Area Office di sistem warehouse berisi hal yang dibutuhkan sebelum fitur bisnis bisa dipakai: **login, user, role dan permission, serta pengaturan company dan lokasi gudang**.

Sistem warehouse punya halaman login, data user, dan role sendiri, disimpan di database sistem warehouse (ADR-0010). Modul `org` yang menjalankannya dipakai juga oleh sistem cafe, sehingga aturan yang sama di kedua sistem ditulis sekali di [spek modul `org`](../../../architecture/modules/org.md). PRD ini berisi kebutuhan pengguna sistem warehouse dan merujuk spek itu.

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| Hanya orang yang berhak yang bisa masuk | Login tanpa akun yang valid | 0 |
| Akses sesuai tugas | Aksi yang dilakukan tanpa permission yang sesuai | 0 (ditolak server) |
| Staf keluar tidak bisa masuk lagi | Waktu dari user dinonaktifkan sampai semua sesinya terputus | Seketika (paling lambat saat access token berakhir, 15 menit) |
| Admin mandiri mengelola akun | Pembuatan user dan reset password tanpa bantuan tim developer | 100% |

## 3. Scope dan Non-Goals

**Dalam scope (fase 1):**
- Login dengan username atau email dan password, sesi, logout, logout dari semua perangkat.
- Ganti password sendiri, wajib ganti password saat login pertama, reset password oleh admin.
- Penguncian sementara setelah gagal login berulang.
- Manajemen user: buat, ubah, nonaktifkan, aktifkan kembali.
- Role bawaan dan role buatan admin dari daftar permission.
- Riwayat login.
- Akun pertama lewat perintah setup.
- Pengaturan company dan lokasi gudang.

**Di luar scope (non-goals):**
- Reset password mandiri lewat email: menyusul setelah layanan email tersedia.
- Undangan user lewat email: menyusul bersama layanan email.
- SSO dan MFA: menyusul lewat ADR tersendiri (rule `go-authentication.md` bagian 6).
- Akses lintas sistem: user warehouse tidak bisa masuk sistem cafe, dan sebaliknya (BR-CORE-ORG-010).
- Outlet, perangkat POS, dan PIN staff: kebutuhan sistem cafe, ditulis di PRD sistem cafe.

## 4. Persona

| Persona | Peran di area ini | Permukaan yang dipakai |
|---|---|---|
| Admin sistem (`ADM`) | Membuat dan mengelola user, role, reset password, pengaturan | `warehouse` |
| Owner (`OWN`) | Akses penuh, akun pertama, menyetujui role | `warehouse` |
| Semua pengguna | Login, logout, ganti password sendiri, melihat sesi aktif sendiri | `warehouse` |

## 5. Peta Fitur

| Kode fitur | Fitur | Deskripsi singkat | Modul | Prioritas | Fase | PRD fitur | Pemilik | Status |
|---|---|---|---|---|---|---|---|---|
| `AUT` | Login dan sesi | Login, logout, sesi, lockout, ganti password, riwayat login, akun setup | `org` | Must | 1 | [features/auth](./features/auth/prd.md) | - | Draft |
| `USR` | User | Buat, ubah, nonaktifkan user, reset password oleh admin, penugasan role | `org` | Must | 1 | [features/user](./features/user/prd.md) | - | Draft |
| `ROL` | Role dan permission | Role bawaan, role buatan admin, daftar permission | `org` | Must | 1 | [features/role](./features/role/prd.md) | - | Draft |
| `CMP` | Company dan lokasi | Profil company, lokasi gudang, pengaturan umum | `org` | Must | 1 | [features/company](./features/company/prd.md) | - | Draft |

Kode fitur dipakai di ID requirement `FR-WRH-OFC-<FITUR>-NNN`.

## 6. Alur Utama Area

```mermaid
flowchart LR
    S[Perintah setup: akun owner pertama] --> L[Login]
    L --> R[Admin menyiapkan role]
    R --> U[Admin membuat user + password sementara]
    U --> F[User login pertama: wajib ganti password]
    F --> A[User bekerja sesuai permission role-nya]
    A --> D[User keluar: dinonaktifkan, sesi diputus]
```

## 7. Aturan Lintas Fitur

### 7.1 Business Rules Area

Aturan login, user, role, dan permission mengikuti [spek modul `org`](../../../architecture/modules/org.md) (BR-CORE-ORG-001 sampai 029). Tidak ada aturan area khusus sistem warehouse.

### 7.2 Non-Functional Requirements Area

NFR keamanan, audit, privasi, dan performa mengikuti [spek modul `org`](../../../architecture/modules/org.md) bagian 3. Tambahan untuk sistem warehouse:

| ID | Kategori | Requirement |
|---|---|---|
| NFR-WRH-OFC-001 | Bahasa | Semua pesan di aplikasi `warehouse` dalam bahasa Indonesia. |
| NFR-WRH-OFC-002 | Offline | Tidak berlaku: aplikasi web, butuh koneksi. |

### 7.3 Matriks Role (Ringkas)

✅ boleh, ❌ tidak. Detail per aksi ada di PRD fitur.

| Fitur | Owner | Admin | Staf gudang | Purchasing | Admin penjualan | Finance |
|---|---|---|---|---|---|---|
| Login, ganti password sendiri, lihat dan putus sesi sendiri | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| Kelola user | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |
| Kelola role | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |
| Lihat riwayat login semua user | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |
| Pengaturan company dan lokasi | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |
| Ubah status pajak (PKP) | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |

## 8. Data dan Integrasi

### 8.1 Entitas Utama Area

Company, lokasi, user, identitas login, sesi, riwayat login, role, dan permission: [spek modul `org`](../../../architecture/modules/org.md) bagian 4. Sistem warehouse punya satu lokasi bertipe `warehouse`.

### 8.2 Integrasi dengan Area Lain

Event `org.user_deactivated` (spek bagian 6). Semua modul membaca identitas dan scope dari token dan `pkg/contextutil`, serta memeriksa permission lewat middleware.

### 8.3 Integrasi Eksternal

Tidak ada di fase 1. SSO (IdP) dan layanan email menyusul.

## 9. Fase Rilis

| Fase | Fitur | Target | Catatan |
|---|---|---|---|
| 0–1 | `AUT`, `USR`, `ROL`, `CMP` | Bagian dari fase 0 sistem warehouse (ADR-0014) | Inti modul `org` dibangun developer warehouse dan dipakai juga oleh sistem cafe |
| Menyusul | Reset password dan undangan lewat email | Belum ditentukan | Butuh layanan email |
| Menyusul | SSO, MFA | Belum ditentukan | ADR tersendiri |

## 10. Dependensi dan Risiko Area

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | `pkg/jwt`, `pkg/password`, `pkg/limiter`, `pkg/contextutil` (sudah ada) dan `platform/middleware` | Login tidak bisa dibuat tanpanya | Fondasi fase 0 |
| Dependensi | Setiap modul harus men-seed permission-nya | Role tidak bisa diberi akses ke fitur baru | Aturan di skill `db-migration` dan `rbac-lookup` |
| Risiko | Admin salah memberi permission | Data terlihat atau berubah oleh orang yang tidak berhak | Role bawaan sebagai titik awal, perubahan role tercatat di audit |
| Risiko | Limiter in-memory tidak berlaku jika API jalan lebih dari satu instance | Lockout bisa dilewati | Ganti implementasi sebelum skala horizontal (rule `go-architecture.md` bagian 4) |

## 11. Pertanyaan Terbuka Tingkat Area

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| OFC1 | Apakah role bawaan sistem warehouse (owner, admin, staf gudang, purchasing, admin penjualan, finance) sudah sesuai jabatan di Yuli? | Manajemen Yuli | Terbuka | |
| OFC2 | Siapa yang menjadi admin sistem di Yuli? | Owner, manajemen Yuli | Terbuka | |
| OFC3 | Apakah ada pengguna yang perlu dibatasi jam atau lokasi login? | Manajemen Yuli | Terbuka | |
