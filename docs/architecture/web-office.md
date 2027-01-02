# Rancangan Layar Office Warehouse

| | |
|---|---|
| **Kode ID** | `WRH-OFC` |
| **Status** | Draft |
| **Versi** | 0.3 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Terakhir diperbarui** | 2027-01-02 |
| **Dokumen terkait** | User stories [login](../prd/warehouse/office/features/auth/user-stories.md), [user](../prd/warehouse/office/features/user/user-stories.md), [role](../prd/warehouse/office/features/role/user-stories.md), [company](../prd/warehouse/office/features/company/user-stories.md); [`web-foundation.md`](./web-foundation.md); [`org-contract.md`](./modules/org-contract.md); [`ui-form-inputs.md`](./ui-form-inputs.md); `api-spec/modules/org/`; epic #78 |

## Daftar Isi

1. [Tujuan](#1-tujuan)
2. [Keputusan ringkas](#2-keputusan-ringkas)
3. [Route dan halaman](#3-route-dan-halaman)
4. [Aturan semua layar](#4-aturan-semua-layar)
5. [Login, password, dan sesi](#5-login-password-dan-sesi)
6. [Akun saya](#6-akun-saya)
7. [User](#7-user)
8. [Role](#8-role)
9. [Company dan gudang](#9-company-dan-gudang)
10. [Riwayat login](#10-riwayat-login)
11. [Kode bersama](#11-kode-bersama)
12. [Mock dan test](#12-mock-dan-test)
13. [Pemetaan story](#13-pemetaan-story)

## 1. Tujuan

Dokumen ini menetapkan halaman, state, dan keputusan bersama untuk layar Office di `apps/warehouse`, supaya task #170 sampai #177 tidak perlu memutuskan desain lagi. Aturan bisnis tetap di PRD dan user story; bentuk API tetap di `api-spec/`.

## 2. Keputusan ringkas

| # | Keputusan | Alasan |
|---|---|---|
| WO-1 | Satu task per layar, memuat mock, sambungan API asli, dan test | Backend (#64) sudah di `main` |
| WO-2 | Mock diaktifkan lewat `VITE_MOCK=true`, bukan konstanta `true` di kode (bagian 12) | CI web tidak menjalankan API |
| WO-3 | Profil dan sesi di satu halaman `/account`; ganti password di `/account/password` | `onPasswordChangeRequired` sudah menuju `/account/password` |
| WO-4 | Tambah dan ubah user memakai `Dialog`; detail user dan semua form role berupa halaman | Form user pendek, form role panjang |
| WO-5 | Tidak menunggu `DescriptionList` dan `Tabs` (#111): detail user memakai `<dl>` di komponen fitur, tanpa tab; `/account` sudah memakai `DescriptionList` (#171) | #111 belum dikerjakan saat #170–#172; ganti detail user ke `DescriptionList` setelah #111 selesai |
| WO-6 | Bagian PKP hanya menampilkan status terkunci | Form aktivasi dibuat bersama fitur pajak `TAX` |
| WO-7 | Nama company dan gudang tampil lewat snippet `actions` pada `Header` | Tidak perlu mengubah komponen bersama |
| WO-8 | Riwayat login menunggu `DateRangePicker` (#110) | Filter tanggal bagian dari `US-WRH-OFC-AUT-010` |

## 3. Route dan halaman

| Route | Halaman | Permission | Task |
|---|---|---|---|
| `/login` | Login | publik | #170 |
| `/account/password` | Ganti password | login (boleh wajib ganti) | #170 |
| `/account` | Akun saya: profil dan sesi | login | #171 |
| `/settings/users` | Daftar user (sudah ada), tambah user | `org.user.view` | #172 |
| `/settings/users/[id]` | Detail user dan aksinya | `org.user.view` | #176 |
| `/settings/roles` | Daftar role | `org.role.view` | #173 |
| `/settings/roles/[id]` | Detail role: permission dan pemegang | `org.role.view` | #173 |
| `/settings/roles/new` | Buat role (`?copy=<id>` untuk salin) | `org.role.manage` | #177 |
| `/settings/roles/[id]/edit` | Ubah role | `org.role.manage` | #177 |
| `/settings/company` | Company, gudang, pajak, info sistem | `org.company.manage` | #174 |
| `/settings/login-history` | Riwayat login | `org.login_history.view` | #175 |

Semua route selain `/login` ada di grup `(app)`. Task layar menyalakan kartunya sendiri di `SETTINGS_SECTIONS` (`available: true`) dan menambah judul serta breadcrumb di `PAGES` (`lib/shared/infrastructure/nav.ts`).

## 4. Aturan semua layar

| Keadaan | Tampilan |
|---|---|
| Memuat | `Skeleton` |
| Kosong | `EmptyState`; bila karena filter, ada tombol "Reset filter" |
| Gagal memuat | `EmptyState` dengan pesan error dan tombol "Coba lagi" |
| Tanpa permission | Komponen `ForbiddenState` (`@seduhan/ui` lewat `PermissionGate`). Halaman fitur **tidak di-mount**, jadi tidak ada request |
| Menyimpan | `Button isLoading` |
| Error validasi (422) | Pesan per field lewat `applyServerErrors`; sisanya di `Alert` di atas form |
| Error lain dari server | `Alert` di form atau dialog, berisi pesan server |
| Data sudah diubah orang lain (`CONFLICT_STALE`) | `Alert` dengan tombol "Muat ulang" yang memuat ulang data dan mengisi ulang form |
| Berhasil | Toast |

- Aksi yang memutus akses atau menonaktifkan (nonaktifkan user atau role, reset password, putus sesi, keluar semua perangkat) memakai `ConfirmDialog`.
- Tombol aksi yang butuh permission disembunyikan dengan `can()`. Aturan yang ditentukan data (akun Owner, permission khusus Owner) tetap diperiksa server; layar menampilkan pesan server.
- Bacaan lewat `createQuery`, perubahan lewat `createMutation` di `use-<fitur>-mutations.svelte.ts`.

## 5. Login, password, dan sesi

### 5.1 Alur

```mermaid
flowchart TD
    L[Form login] --> P[POST /auth/login]
    P -- 401 --> E[Alert: pesan server]
    P -- 423 --> K[Alert: terkunci sampai jam locked_until]
    P -- 200 --> S[session.signIn]
    S --> W{mustChangePassword?}
    W -- ya --> C["/account/password"]
    W -- tidak --> R[safeRedirectTarget dari redirectTo]
    C --> D["/"]
```

### 5.2 Halaman login

`Card` berisi `TextField` "Username atau email", `PasswordField`, dan `Button`. Selama terkunci tombol tetap aktif; server yang menolak.

### 5.3 Wajib ganti password

Selama `profile.user.mustChangePassword` bernilai benar:

- `(app)/+layout` mengarahkan semua route ke `/account/password`.
- Layout tidak merender `AppShell`: hanya `Card` form dan tombol "Keluar".

Setelah berhasil, profil dimuat ulang dan user diarahkan ke `/`.

### 5.4 Form ganti password

- Field: password saat ini, password baru, ulangi password baru. "Ulangi" hanya diperiksa di web.
- Aturan password (BR-CORE-ORG-002) tampil sebelum user mengetik. Schema Zod di `features/auth/domain/` menyebut aturan yang belum dipenuhi.
- `CURRENT_PASSWORD_WRONG` ditampilkan pada field password saat ini; `ACCOUNT_LOCKED` di `Alert`.

### 5.5 Sesi

Perpanjangan token, dua tab, dan sesi berakhir sudah ditangani `@seduhan/web-core` (`web-foundation.md` bagian 7.3 dan 7.4). #170 hanya menambah `reloadProfile()` pada `SessionStore`: memanggil `getMe()` dan mengganti `profile` tanpa menghapus token bila gagal. Dipakai setelah ganti password, ubah nama, dan ubah profil company.

## 6. Akun saya

- `Header` (`@seduhan/ui`) mendapat prop opsional `onOpenProfile` dengan label bawaan "Akun saya". Aplikasi juga mulai mengisi `onChangePassword`.
- `/account` berisi dua `Card`:
  - **Profil:** form nama; username dan email tampil sebagai teks. Role tidak ditampilkan karena `GET /auth/me` tidak mengirimnya.
  - **Sesi aktif:** `Table` berisi perangkat (browser dan sistem operasi, diringkas dari `user_agent` oleh fungsi murni), IP, terakhir dipakai, penanda "Sesi ini". Tiap sesi lain punya tombol putus. Di bawahnya tombol "Keluar dari semua perangkat".
- Setelah keluar dari semua perangkat: `session.end()`, `queryClient.clear()`, lalu ke `/login`.

## 7. User

### 7.1 Daftar (`/settings/users`)

Menambah filter role (`Select`, dari `GET /roles/lookup`, key URL `role` hanya menerima UUID), item fallback `"Role tidak tersedia"` saat ID di URL tidak ditemukan di daftar role aktif (atau `"Gagal memuat role"` bila lookup gagal), tombol `"Tambah user"` (`org.user.manage`), dan tautan nama ke detail (tautan ditambahkan #176).

### 7.2 Tambah dan ubah

- `Dialog` berisi nama, username, email (opsional), dan daftar `Checkbox` role aktif. Minimal satu role. Role `Owner` tetap bisa dipilih oleh semua user yang berhak mengelola user; server yang memutuskan dan pesan penolakan (`OWNER_ONLY`) ditampilkan di `Alert` form.
- Setelah tambah atau reset password, `TemporaryPasswordDialog` menampilkan password sekali dengan tombol salin, dan memberi tahu bahwa password tidak bisa dilihat lagi. Halaman menyimpan password di satu `$state` dan mengosongkannya ke `null` saat dialog ditutup; mutasi memakai `gcTime: 0` dan `reset()` agar password tidak bertahan di cache maupun store.
- `OWNER_ONLY`, `USERNAME_TAKEN`, `EMAIL_TAKEN`, dan `LAST_OWNER` ditampilkan dari pesan server.

### 7.3 Detail (`/settings/users/[id]`)

Status (`Badge`), username, email, role, login terakhir ("Belum pernah" bila kosong), jumlah sesi aktif. Aksi: ubah, nonaktifkan atau aktifkan (`org.user.manage`), reset password (`org.user.reset_password`). Pada akun sendiri, tombol nonaktifkan mati dengan penjelasan.

## 8. Role

- **Daftar:** `DataTable` nama, jenis (`Badge` "Bawaan"), status, jumlah user, jumlah permission; cari dan filter status.
- **Detail:** deskripsi, permission per kelompok (hanya baca), dan daftar pemegang (`GET /roles/{id}/users`, berpaginasi).
- **Form (buat, salin, ubah):** nama, deskripsi, dan permission dari `GET /permissions`: satu `Card` per kelompok, satu `Checkbox` per permission dengan label dan penjelasan. Permission `owner_only_grant` diberi `Badge` "Khusus Owner".
- Salin: form diisi dari role asal dengan nama kosong, lalu `POST /roles`.
- Ubah: field mengikuti `editable` pada detail role (`name`, `permissions`, `status`).
- Nonaktifkan: `ROLE_IN_USE` ditampilkan di dialog dengan tautan ke daftar pemegang.
- Mengaktifkan kembali role tidak dibuat (tidak ada FR).

## 9. Company dan gudang

Satu halaman, empat `Card`, masing-masing dengan tombol simpan sendiri:

| Card | Isi | API |
|---|---|---|
| Profil | Nama, nama badan usaha, alamat, kota, kode pos, telepon, email, NPWP. Field opsional kosong diberi `HelperText` "Belum diisi" | `PUT /company` (kirim semua field) |
| Gudang | Nama, kode, alamat, kota, kode pos, telepon | `GET /locations`, `PUT /locations/{id}` |
| Pajak | Status PKP dan tanggal pengukuhan (baca saja), `Switch` nonaktif dengan penjelasan selama `tax.locked` | - |
| Info sistem | Zona waktu dan mata uang sebagai teks | - |

- NPWP: titik dan strip dibuang sebelum dikirim; harus 15 atau 16 digit. Baca saja selama `tax.is_pkp` benar.
- Kode gudang: 2 sampai 10 huruf besar atau angka.
- Header menampilkan "<nama company> · <nama gudang>" di semua halaman `(app)`: nama company dari profil sesi, nama gudang dari `GET /locations/lookup?type=warehouse`. Di layar sempit disembunyikan (nama company tetap ada di menu akun). Setelah simpan, panggil `reloadProfile()` dan batalkan query lookup lokasi.
- Saat `CONFLICT_STALE`, tombol "Muat ulang" memuat ulang query terkait dan mengisi ulang form serta versinya (refetch latar tidak menimpa isian form).

## 10. Riwayat login

- `DataTable` berurutan terbaru: waktu, user (atau isian yang dicoba bila tidak dikenal), hasil (`Badge`), alasan gagal, IP, perangkat.
- Label alasan: `unknown_identifier` "Akun tidak dikenal", `wrong_password` "Password salah", `inactive` "User nonaktif", `locked` "Terkunci".
- Filter: user (`Combobox` pencarian server), hasil (`Select`), rentang tanggal (`DateRangePicker`).
- Sumber pilihan user: `GET /users?search=` bila punya `org.user.view` (termasuk user nonaktif), selain itu `GET /users/lookup` (hanya user aktif). Label memuat username bila tersedia, supaya filter bawaan `Combobox` tidak membuang hasil pencarian server.
- `from` adalah awal hari pertama dan `to` akhir hari terakhir (inklusif), dalam RFC 3339 dengan offset zona waktu browser.

## 11. Kode bersama

| Kebutuhan | Tempat | Dibuat oleh |
|---|---|---|
| `ForbiddenState` + `PermissionGate` | `@seduhan/ui` & `lib/shared/presentation/` | #212 |
| `reloadProfile()` | `packages/web-core` (`SessionStore`) | #170 |
| Seed role mock, memakai kode role bawaan (`owner`, `admin`, `warehouse_staff`, `purchasing`, `sales_admin`, `finance`); seed user disesuaikan | `features/role/infrastructure/role.seed.ts` | #170 |
| `onOpenProfile` | `packages/ui` (`Header`) | #171 |
| Lookup role (`role-lookup.*`) | `features/role/` | #172 |
| `TemporaryPasswordDialog` | `features/user/presentation/components/` | #172, dipakai #176 |
| Lookup lokasi (`location-lookup.*`) | `features/company/` | #174 |
| Lookup user (`user-lookup.*`) | `features/user/` | #175 |

Lookup memakai nama file sendiri supaya task paralel tidak menulis file yang sama. Fitur lain memakai hook lookup lewat lapisan `presentation/hooks` fitur pemiliknya.

## 12. Mock dan test

`mock-config.ts` menjadi:

```ts
const useMock = import.meta.env.VITE_MOCK === 'true';
export const MOCK_FLAGS = { auth: useMock, company: useMock, user: useMock, role: useMock } as const;
```

- Fitur baru menambah entri `useMock` yang sama. Entri bernilai `true` tetap hanya untuk fitur yang API-nya belum ada.
- Playwright menyetel `VITE_MOCK: 'true'` di `webServer.env`. Untuk development tanpa API: `VITE_MOCK=true` di `apps/warehouse/.env.local` (diabaikan git).
- `MockBadge` tetap tampil saat mock aktif, sehingga build yang salah konfigurasi terlihat.
- #170 memperbarui `web-foundation.md` bagian 9 dan 10 serta `apps/warehouse/AGENTS.md` sesuai perubahan ini.

Akun mock (palsu, hanya ada di mock), dibuat #170:

| Username | Password | Perilaku |
|---|---|---|
| `admin` | `Rahasia#2027` | Owner, semua permission |
| `kantor` | `Rahasia#2027` | Admin: semua kecuali `org.company_tax.manage`, bukan Owner |
| `staf` | `Rahasia#2027` | Staf gudang, tanpa permission `org` |
| `baru` | `Sementara#2027` | Wajib ganti password |
| `terkunci` | apa saja | `ACCOUNT_LOCKED` |

Sesi mock tetap di memori: `page.goto` membuat user keluar, sehingga test membuka halaman terlarang lewat `goto`, masuk, lalu memeriksa `ForbiddenState`.

Tiap task layar menguji: mapper dan schema (project `server`), state halaman dengan repository palsu (project `client`), dan satu alur utama plus satu penolakan (e2e). DTO baru didaftarkan ke contract check.

## 13. Pemetaan story

| Story | Halaman dan state | Task |
|---|---|---|
| AUT-001, 002, 003 | `/login`: berhasil, `Alert` gagal, `Alert` terkunci | #170 |
| AUT-004, 005 | Perpanjangan otomatis; menu "Keluar"; guard setelah tombol Back | #170 |
| AUT-007 | `/account/password` tanpa shell | #170 |
| AUT-013 | Menu tersaring dan `ForbiddenState` | #170 |
| AUT-006, 009 | `/account`, card sesi | #171 |
| AUT-008 | `/account/password` dari menu akun | #171 |
| USR-007 | `/account`, card profil | #171 |
| USR-001, 002; ROL-007 | `/settings/users`: filter, dialog tambah, password sementara | #172 |
| USR-003, 004, 005, 006, 009 | `/settings/users/[id]` | #176 |
| ROL-001, 002 | `/settings/roles` dan detail | #173 |
| ROL-003, 004, 005, 006 | Form role dan aksi nonaktifkan | #177 |
| CMP-001, 002, 003, 005, 006 | `/settings/company` | #174 |
| CMP-004 (skenario 1 dan 6) | `/settings/company`, card pajak terkunci | #174 |
| CMP-007 | Header | #174 |
| AUT-010 | `/settings/login-history` | #175 |

Tanpa layar sekarang: `US-WRH-OFC-AUT-011` (perintah setup), `AUT-012` (pemisahan sistem di backend), `USR-008` (pilihan user di fitur area lain), `CMP-008` (dokumen). Sisa skenario `CMP-004`, dan bagian skenario 3 `CMP-003` tentang mengubah NPWP saat PKP aktif, menyusul bersama form pajak.
