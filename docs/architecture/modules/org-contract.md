# Kontrak Teknis Modul `org` dan `platform/middleware`

| | |
|---|---|
| **Modul** | `packages/go-core/modules/org`, `packages/go-core/platform/middleware` |
| **Status** | Draft |
| **Versi** | 0.7 |
| **Pemilik** | Bersama (ADR-0011): inti dibangun developer sistem warehouse (ADR-0014), direview developer sistem cafe |
| **Terakhir diperbarui** | 2026-12-31 |
| **Dokumen terkait** | [Spek modul `org`](./org.md) (perilaku bisnis), [kontrak platform](../platform.md), [`api-spec/modules/org/`](../../../api-spec/modules/org/), [`api-spec/common.yaml`](../../../api-spec/common.yaml), ADR-0008, ADR-0010, ADR-0012, ADR-0014, rule `go-authentication.md`, `rbac-lookup.md`, `multi-outlet.md`, epic #64 |

## Daftar Isi

Dokumen ini panjang. Baca per bagian: `grep -n '^##' <file>` untuk nomor baris, lalu baca rentang baris bagian yang dibutuhkan saja.

- [1. Tujuan Dokumen](#1-tujuan-dokumen)
- [2. Keputusan Ringkas](#2-keputusan-ringkas)
- [3. Struktur Paket](#3-struktur-paket)
- [4. Konfigurasi](#4-konfigurasi)
- [5. Data (schema `org`)](#5-data-schema-org): 5.1 org.companies; 5.2 org.locations; 5.3 org.users; 5.4 org.user_identities; 5.5 org.sessions; 5.6 org.login_attempts; 5.7 org.permissions dan org.builtin_roles; 5.8 org.roles; 5.9 org.role_permissions dan org.user_roles; 5.10 Migration dan seed; 5.11 Permission dan role bawaan
- [6. Identifier dan Password](#6-identifier-dan-password)
- [7. Token dan Sesi](#7-token-dan-sesi): 7.1 Access token; 7.2 Refresh token dan cookie; 7.3 Aturan sesi; 7.4 Login gagal, penguncian, dan waktu respons; 7.5 Provider login
- [8. Middleware (`platform/middleware`)](#8-middleware-platformmiddleware): 8.1 API; 8.2 Respons middleware; 8.3 AccessResolver dan cache; 8.4 Pemasangan; 8.5 Urutan org.Register
- [9. Registry Layanan dan Query Interface](#9-registry-layanan-dan-query-interface): 9.1 Registry; 9.2 Query interface publik
- [10. Perintah Setup](#10-perintah-setup)
- [11. Status Pajak](#11-status-pajak)
- [12. Event](#12-event)
- [13. API](#13-api): 13.1 Aturan konkurensi; 13.2 Kode error modul org
- [14. Audit](#14-audit)
- [15. Titik Ekstensi Sistem Cafe](#15-titik-ekstensi-sistem-cafe)
- [16. Pemetaan ke Task](#16-pemetaan-ke-task)
- [17. Test](#17-test)
- [18. Pertanyaan Terbuka](#18-pertanyaan-terbuka)

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-27 | Developer warehouse | Draft awal (issue #65): tabel, token, middleware, registry layanan, query interface, setup, API, pemetaan task #67 sampai #76 |
| 0.2 | 2026-12-27 | Developer warehouse | `AccessInvalidator` (bagian 8.3) dan pemakaiannya per task, urutan langkah `org.Register` (bagian 8.5). Perbaikan review PR #77: fondasi bersama dipindah ke #67, lock owner terakhir, generasi cache, limiter, scope audit, logout, proteksi akun Owner, `owner_only_grant`, sesi dicek resolver, rekonsiliasi role bawaan; spec dipecah per fitur di `api-spec/modules/org/` |
| 0.3 | 2026-12-29 | Developer warehouse | Hilangkan catatan "sampai codegen tersedia" untuk DTO Go; handler Go memakai DTO tulisan tangan yang divalidasi terhadap spec (ADR-0015) |
| 0.4 | 2026-12-30 | Developer warehouse | Daftar isi di awal dokumen dan petunjuk membaca per bagian (hemat konteks agent); isi kontrak tidak berubah |
| 0.5 | 2026-12-30 | Developer warehouse | Tambah aksi audit `org.system.reconcile_roles` di bagian 14 |
| 0.6 | 2026-12-31 | Developer warehouse | Bagian 8.1: catat bahwa `CORS` mengekspos header `X-Request-ID` ke klien (#115) |
| 0.7 | 2026-12-31 | Developer warehouse | Bagian 8.5 langkah 4: `domain.AccessInvalidator` juga di-`Provide` ke registry (sesuai kode sejak #70); bagian 11: `PUT /company` mengganti seluruh profil, `PUT /company/tax` dengan `is_pkp = false` mengosongkan `pkp_since` bila tidak dikirim (#143) |

---

## 1. Tujuan Dokumen

Dokumen ini adalah **kontrak teknis** inti modul `org` dan `platform/middleware`. Spek [`org.md`](./org.md) berisi aturan bisnis (BR-CORE-ORG-NNN); dokumen ini menetapkan bagaimana aturan itu dibangun: tabel, token, signature Go, endpoint, dan pembagian file per task. Task #67 sampai #76 epic CORE-ORG dibangun dari dokumen ini tanpa keputusan desain baru. Hal yang tidak tercakup ditanyakan ke tech lead, bukan diputuskan saat coding.

Endpoint dan skema request/response lengkap ada di [`api-spec/modules/org/`](../../../api-spec/modules/org/). Handler Go memakai DTO tulisan tangan yang sesuai dengan spec tersebut dan diverifikasi terhadap spec di integration test (ADR-0015).

## 2. Keputusan Ringkas

| # | Keputusan |
|---|---|
| K1 | Login backoffice memakai **email atau username** di satu field `identifier`. Username wajib, email opsional (BR-CORE-ORG-001). |
| K2 | Access token JWT RS256 tanpa daftar permission. Permission, status user, dan wajib ganti password dibaca per request lewat `AccessResolver` dengan cache, sehingga perubahan role dan penonaktifan berlaku seketika. |
| K3 | Refresh token berbentuk `<session_id>.<secret>`; database hanya menyimpan SHA-256 dari `secret`. Token lama yang dipakai lagi terdeteksi karena `session_id` ditemukan tetapi hash tidak cocok (BR-CORE-ORG-008). |
| K4 | Konfigurasi auth masuk `platform/config` (bagian `Auth`) karena dipakai middleware di `platform` dan modul `org`. |
| K5 | Modul lain mendapat query interface `org` lewat **registry layanan bertipe** di `platform.App` dan `platform.Worker` (`platform.Provide`/`platform.Resolve`), sehingga import lintas modul tetap hanya ke `modules/org/domain`. |
| K6 | Role bawaan dibuat **per company oleh perintah setup** dari katalog `org.builtin_roles`; grant bawaan disimpan per kode role di `org.builtin_role_permissions`, sehingga migration modul lain bisa menambah grant tanpa tahu `company_id`. |
| K7 | Role Owner memegang semua permission secara implisit (tanpa baris `role_permissions`), termasuk permission baru (BR-CORE-ORG-021). |
| K8 | Aturan "khusus Owner" (BR-CORE-ORG-017, 022, 024) memeriksa apakah pelaku memegang role bawaan `owner`. Ini satu-satunya pengecualian dari BR-CORE-ORG-019 dan hanya berlaku di modul `org`. |
| K9 | PIN dan sesi perangkat POS adalah ekstensi cafe (ADR-0014). Inti menyediakan titik ekstensinya (bagian 15), tidak membangunnya. |
| K10 | PostgreSQL minimal versi 15 (`NULLS NOT DISTINCT`); CI memakai versi 17. Dicatat juga di `platform.md` bagian 4. |
| K11 | Semua perubahan pada user yang memegang role Owner (ubah, nonaktifkan, aktifkan, reset password, beri atau lepas role) hanya boleh dilakukan Owner (BR-CORE-ORG-017). |
| K12 | Aplikasi web dan API berada di **site yang sama** (domain terdaftar yang sama, misalnya `app.contoh.id` dan `api.contoh.id`), karena cookie refresh `SameSite=Strict`. Di development, `localhost` beda port tetap satu site. |

## 3. Struktur Paket

```text
packages/go-core/
├── platform/
│   ├── services.go              # registry layanan bertipe (bagian 9.1)
│   ├── config/                  # + bagian Auth dan HTTP.AllowedOrigins (bagian 4)
│   ├── authkeys/                # memuat file kunci RSA menjadi *jwt.Manager (bagian 4)
│   └── middleware/              # Auth, RequirePermission, Guard, CORS, RequireOrigin (bagian 8)
├── modules/org/
│   ├── domain/                  # entitas, interface repository, query interface publik, error, event
│   │   ├── company.go  location.go  user.go  identity.go  session.go
│   │   ├── role.go  permission.go  login_attempt.go
│   │   ├── queries.go           # CompanyReader, LocationReader, UserReader (dipakai modul lain)
│   │   ├── errors.go  events.go
│   ├── usecase/
│   │   ├── auth/                # login, refresh, logout, sesi, ganti password, /auth/me
│   │   ├── user/  role/  company/  loginhistory/  setup/
│   │   └── access/              # AccessResolver + cache (implementasi middleware.AccessResolver)
│   ├── infrastructure/          # model GORM dan repository per entitas, query reader
│   ├── delivery/
│   │   ├── routes.go            # Routes(app, deps): memanggil fungsi route per fitur
│   │   ├── auth_routes.go  user_routes.go  role_routes.go
│   │   ├── company_routes.go  login_history_routes.go
│   │   └── *_handler.go  *_dto.go
│   ├── setup.go                 # RunSetup (dipanggil cmd/setup aplikasi sistem)
│   └── module.go                # Register, RegisterConsumers, Options
└── migrations/org/              # migration schema org
```

Aturan:

- `platform/middleware` tidak meng-import `modules/`. Ia mendefinisikan interface `AccessResolver`; `modules/org/usecase/access` mengimplementasikannya.
- Setiap fitur punya file route sendiri, dan `delivery/routes.go` hanya memanggil `registerAuthRoutes`, `registerUserRoutes`, dan seterusnya. Task gelombang 4 mengubah file berbeda.
- Modul lain hanya meng-import `modules/org/domain`.

## 4. Konfigurasi

Ditambahkan ke `platform/config` (dan tabel bagian 3 `platform.md`, serta `.env.example` setiap aplikasi sistem):

| Variabel | Wajib | Default | Keterangan |
|---|---|---|---|
| `AUTH_JWT_PRIVATE_KEY_FILE` | Ya untuk proses API | - | Path file PEM kunci privat RSA (minimal 2048 bit) untuk menandatangani access token. `kid` dihitung dari kunci publiknya (`jwt.KeyID`). |
| `AUTH_JWT_PREVIOUS_PUBLIC_KEY_FILES` | Tidak | kosong | Daftar path PEM kunci publik lama, dipisah koma, untuk rotasi kunci: token lama tetap terverifikasi dan tetap ada di JWKS. |
| `AUTH_ACCESS_TOKEN_TTL` | Tidak | `15m` | BR-CORE-ORG-003 |
| `AUTH_SESSION_IDLE_TTL` | Tidak | `168h` | Sesi berakhir bila tidak dipakai selama ini (7 hari) |
| `AUTH_SESSION_MAX_TTL` | Tidak | `720h` | Sesi berakhir sejak login (30 hari) |
| `AUTH_LOCKOUT_MAX_ATTEMPTS` | Tidak | `5` | BR-CORE-ORG-004 |
| `AUTH_LOCKOUT_DURATION` | Tidak | `15m` | BR-CORE-ORG-004 |
| `AUTH_IP_MAX_FAILURES` | Tidak | `50` | Login gagal dari satu IP dalam `AUTH_LOCKOUT_DURATION` sebelum IP itu ditolak sementara (bagian 7.4). Cukup longgar untuk banyak staf di belakang satu NAT kantor |
| `AUTH_COOKIE_SECURE` | Tidak | `true` | Hanya boleh `false` bila `APP_ENV=development` (HTTP lokal); selain itu ditolak saat start |
| `AUTH_ACCESS_CACHE_TTL` | Tidak | `60s` | Batas umur cache `AccessResolver` (bagian 8.3) |
| `HTTP_TRUSTED_PROXIES` | Tidak | kosong | Daftar IP atau CIDR reverse proxy, dipisah koma. Hanya dari alamat ini header `X-Forwarded-For` dipercaya untuk IP klien (sesi, `login_attempts`, limiter); kosong = alamat koneksi langsung |
| `HTTP_ALLOWED_ORIGINS` | Ya di staging dan production | `http://localhost:5173` di development | Daftar origin aplikasi web, dipisah koma. Dipakai CORS dan cek `Origin` di refresh dan logout |

```go
package config

type Auth struct {
    PrivateKeyFile         string
    PreviousPublicKeyFiles []string
    AccessTokenTTL         time.Duration
    SessionIdleTTL         time.Duration
    SessionMaxTTL          time.Duration
    LockoutMaxAttempts     int
    LockoutDuration        time.Duration
    IPMaxFailures          int
    CookieSecure           bool
    AccessCacheTTL         time.Duration
}

// Config mendapat field Auth Auth; HTTP mendapat AllowedOrigins []string dan TrustedProxies []string.
```

- Validasi saat start: `SessionIdleTTL <= SessionMaxTTL`, `AccessTokenTTL < SessionIdleTTL`, semua durasi > 0, origin berupa `scheme://host[:port]` tanpa path.
- `config.Load` hanya memvalidasi format nilai. Keberadaan dan isi file kunci diperiksa `platform/authkeys` saat proses API start, sehingga worker, migrate, dan setup tidak butuh file kunci.
- Isi file kunci tidak pernah dicatat di log atau error.

```go
package authkeys // platform/authkeys

// Load membaca AUTH_JWT_PRIVATE_KEY_FILE dan kunci publik lama, lalu membuat jwt.Manager
// dengan issuer dan audience appName. Error tidak memuat isi file.
func Load(cfg config.Auth, appName string) (*jwt.Manager, error)
```
- Issuer dan audience JWT = `APP_NAME` (misalnya `warehouse-api`), sehingga token satu sistem tidak diterima sistem lain (rule `go-authentication.md` bagian 6).
- Development: `.env.example` memuat langkah membuat kunci lokal, `openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out .secrets/jwt.pem`, dan `.secrets/` di-gitignore. Kunci tidak pernah di-commit.

## 5. Data (schema `org`)

Semua `id` berupa `UUID` v7 dari aplikasi (`pkg/idgen`). Waktu `TIMESTAMPTZ`. Status `VARCHAR(50)` dengan `CHECK`. Teks yang dibandingkan tanpa membedakan huruf besar-kecil (username, email) disimpan sudah dinormalisasi (huruf kecil, tanpa spasi di awal dan akhir), dan `CHECK` menjaganya.

Pengecualian scope `company_id` (rule `multi-outlet.md`): `org.companies` adalah akar scope; `org.permissions` dan `org.builtin_roles` adalah katalog sistem yang sama untuk semua company; `org.role_permissions` dan `org.builtin_role_permissions` adalah tabel penghubung yang mewarisi scope dari role.

### 5.1 `org.companies`

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | `UUID` PK | |
| `name` | `VARCHAR(150)` NOT NULL | Nama tampilan |
| `legal_name` | `VARCHAR(200)` NULL | Nama badan usaha |
| `address` | `TEXT` NULL | |
| `city` | `VARCHAR(100)` NULL | |
| `postal_code` | `VARCHAR(10)` NULL | |
| `phone` | `VARCHAR(30)` NULL | |
| `email` | `VARCHAR(254)` NULL | Kontak usaha, bukan login |
| `npwp` | `VARCHAR(16)` NULL | `CHECK (npwp ~ '^[0-9]{15,16}$')` (CMP pertanyaan 1: 15 dan 16 digit diterima) |
| `is_pkp` | `BOOLEAN` NOT NULL DEFAULT `false` | |
| `pkp_since` | `DATE` NULL | Tanggal pengukuhan PKP |
| `version` | `INT` NOT NULL DEFAULT 1 | Optimistic lock (FR-WRH-OFC-CMP-008) |
| `created_at`, `updated_at` | `TIMESTAMPTZ` NOT NULL | |
| `updated_by` | `UUID` NULL | |

`CHECK (NOT is_pkp OR (npwp IS NOT NULL AND pkp_since IS NOT NULL))`. Index unik `((true))` menjamin hanya ada satu baris company per sistem (BR-CORE-ORG-026), sehingga setup yang berjalan bersamaan tidak bisa membuat dua company.

### 5.2 `org.locations`

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | `UUID` PK | |
| `company_id` | `UUID` NOT NULL FK `org.companies` | |
| `type` | `VARCHAR(50)` NOT NULL | `CHECK (type IN ('warehouse','outlet'))` |
| `code` | `VARCHAR(10)` NOT NULL | `CHECK (code ~ '^[A-Z0-9]{2,10}$')` |
| `name` | `VARCHAR(150)` NOT NULL | |
| `address` | `TEXT` NULL | |
| `city`, `postal_code`, `phone` | sama dengan company | |
| `status` | `VARCHAR(50)` NOT NULL DEFAULT `'active'` | `CHECK (status IN ('active','inactive'))` |
| `version` | `INT` NOT NULL DEFAULT 1 | |
| `created_at`, `updated_at` | `TIMESTAMPTZ` NOT NULL | |
| `updated_by` | `UUID` NULL | |

Index: `UNIQUE (company_id, code)`, `(company_id, type, status)`. Lokasi tidak pernah dihapus (BR-CORE-ORG-027). Kaitan lokasi bertipe `outlet` dengan tabel outlet adalah ekstensi cafe.

### 5.3 `org.users`

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | `UUID` PK | |
| `company_id` | `UUID` NOT NULL FK `org.companies` | |
| `name` | `VARCHAR(150)` NOT NULL | |
| `username` | `VARCHAR(50)` NOT NULL | Ternormalisasi, `CHECK (username ~ '^[a-z0-9][a-z0-9._-]{2,49}$')` |
| `email` | `VARCHAR(254)` NULL | Ternormalisasi, `CHECK (email = lower(btrim(email)))` |
| `status` | `VARCHAR(50)` NOT NULL DEFAULT `'active'` | `CHECK (status IN ('active','inactive'))` |
| `must_change_password` | `BOOLEAN` NOT NULL DEFAULT `false` | |
| `last_login_at` | `TIMESTAMPTZ` NULL | Diisi saat login tanpa menaikkan `version`, supaya admin yang sedang mengedit user tidak mendapat `CONFLICT_STALE` |
| `version` | `INT` NOT NULL DEFAULT 1 | |
| `created_at`, `updated_at` | `TIMESTAMPTZ` NOT NULL | |
| `created_by`, `updated_by` | `UUID` NULL | Kosong untuk owner pertama dari setup |

Index: `UNIQUE (company_id, username)`, `UNIQUE (company_id, email)` (NULL boleh banyak), `(company_id, status, name)`. Username dan email tetap unik terhadap user nonaktif (BR-CORE-ORG-011). User tidak pernah dihapus (BR-CORE-ORG-012).

### 5.4 `org.user_identities`

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | `UUID` PK | |
| `company_id` | `UUID` NOT NULL | |
| `user_id` | `UUID` NOT NULL FK `org.users` | |
| `provider` | `VARCHAR(50)` NOT NULL | `CHECK (provider IN ('password','oidc'))` |
| `subject` | `VARCHAR(255)` NOT NULL | `password`: sama dengan `user_id` (identifier boleh berubah); `oidc`: `sub` dari IdP |
| `password_hash` | `VARCHAR(100)` NULL | bcrypt; wajib bila `provider = 'password'` (`CHECK`) |
| `password_changed_at` | `TIMESTAMPTZ` NULL | |
| `created_at`, `updated_at` | `TIMESTAMPTZ` NOT NULL | |

Index: `UNIQUE (provider, subject)`, `UNIQUE (user_id, provider)`.

### 5.5 `org.sessions`

Sesi aplikasi web saja. Sesi perangkat POS ada di tabel ekstensi cafe (bagian 15).

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | `UUID` PK | Juga claim `sid` dan bagian depan refresh token |
| `company_id` | `UUID` NOT NULL | |
| `user_id` | `UUID` NOT NULL FK `org.users` | |
| `refresh_token_hash` | `CHAR(64)` NOT NULL | SHA-256 heksadesimal dari `secret` |
| `previous_token_hash` | `CHAR(64)` NULL | Hash `secret` sebelum rotasi terakhir (ORG-T-03) |
| `rotated_at` | `TIMESTAMPTZ` NULL | Waktu rotasi terakhir |
| `user_agent` | `VARCHAR(500)` NULL | Dipotong ke 500 karakter |
| `ip` | `VARCHAR(45)` NULL | |
| `created_at` | `TIMESTAMPTZ` NOT NULL | |
| `last_used_at` | `TIMESTAMPTZ` NOT NULL | Login dan setiap refresh |
| `expires_at` | `TIMESTAMPTZ` NOT NULL | `created_at + AUTH_SESSION_MAX_TTL` |
| `revoked_at` | `TIMESTAMPTZ` NULL | |
| `revoked_reason` | `VARCHAR(50)` NULL | `CHECK` salah satu: `logout`, `logout_all`, `revoked_by_user`, `password_changed`, `password_reset`, `user_deactivated`, `identifier_changed`, `token_reuse` |

Index: `(user_id) WHERE revoked_at IS NULL`, `(company_id, user_id, created_at)`.

Sesi **aktif** = `revoked_at IS NULL AND expires_at > now() AND last_used_at > now() - AUTH_SESSION_IDLE_TTL`.

### 5.6 `org.login_attempts`

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | `UUID` PK | |
| `company_id` | `UUID` NOT NULL | |
| `identifier` | `VARCHAR(254)` NOT NULL | Seperti diketik, sudah dinormalisasi |
| `user_id` | `UUID` NULL | Bila identifier dikenali |
| `succeeded` | `BOOLEAN` NOT NULL | |
| `failure_reason` | `VARCHAR(50)` NULL | `CHECK` salah satu: `unknown_identifier`, `wrong_password`, `inactive`, `locked`; kosong bila berhasil |
| `ip` | `VARCHAR(45)` NULL | |
| `user_agent` | `VARCHAR(500)` NULL | |
| `created_at` | `TIMESTAMPTZ` NOT NULL | |

Index: `(company_id, created_at DESC)`, `(company_id, user_id, created_at DESC)`. Masa simpan 1 tahun (spek pertanyaan 2); job pembersihnya di luar epic ini.

### 5.7 `org.permissions` dan `org.builtin_roles`

`org.permissions`: `code VARCHAR(150)` PK, `module VARCHAR(50)` NOT NULL, `group_label VARCHAR(100)` NOT NULL (kelompok di editor role, misalnya `Office: User`), `label VARCHAR(150)` NOT NULL, `description TEXT` NULL, `sort_order INT` NOT NULL DEFAULT 0, `owner_only_grant BOOLEAN` NOT NULL DEFAULT `false` (BR-CORE-ORG-024). Di-seed migration setiap modul, dihapus di `.down.sql`-nya (rule `rbac-lookup.md`).

`org.builtin_roles`: `code VARCHAR(50)` PK, `name VARCHAR(100)` NOT NULL, `description TEXT` NULL, `sort_order INT` NOT NULL. Katalog semua role bawaan yang dikenal kode; sistem memilih role mana yang dibuat lewat `org.Options.BuiltinRoles` (bagian 10).

`org.builtin_role_permissions`: `role_code VARCHAR(50)` FK `org.builtin_roles` ON DELETE CASCADE, `permission_code VARCHAR(150)` FK `org.permissions` ON DELETE CASCADE, PK `(role_code, permission_code)`. Grant bawaan per kode role.

### 5.8 `org.roles`

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | `UUID` PK | |
| `company_id` | `UUID` NOT NULL FK `org.companies` | |
| `code` | `VARCHAR(50)` NULL FK `org.builtin_roles` | Terisi untuk role bawaan |
| `name` | `VARCHAR(100)` NOT NULL | |
| `description` | `TEXT` NULL | |
| `is_system` | `BOOLEAN` NOT NULL DEFAULT `false` | `true` untuk role bawaan |
| `status` | `VARCHAR(50)` NOT NULL DEFAULT `'active'` | `CHECK (status IN ('active','inactive'))` |
| `version` | `INT` NOT NULL DEFAULT 1 | |
| `created_at`, `updated_at` | `TIMESTAMPTZ` NOT NULL | |
| `created_by`, `updated_by` | `UUID` NULL | |

Index: unique index ekspresi `(company_id, lower(name))`, `UNIQUE (company_id, code)`. `CHECK (is_system = (code IS NOT NULL))`. Nama di-trim sebelum disimpan.

### 5.9 `org.role_permissions` dan `org.user_roles`

`org.role_permissions`: `role_id UUID` FK `org.roles`, `permission_code VARCHAR(150)` FK `org.permissions` ON DELETE CASCADE, PK `(role_id, permission_code)`. Role `owner` tidak punya baris (K7).

`org.user_roles`:

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | `UUID` PK | |
| `company_id` | `UUID` NOT NULL | |
| `user_id` | `UUID` NOT NULL FK `org.users` | |
| `role_id` | `UUID` NOT NULL FK `org.roles` | |
| `outlet_id` | `UUID` NULL | Kosong = berlaku di seluruh company. Diisi oleh ekstensi cafe (penugasan per outlet); inti tidak memberi FK |
| `created_at` | `TIMESTAMPTZ` NOT NULL | |
| `created_by` | `UUID` NULL | |

Index: `UNIQUE NULLS NOT DISTINCT (user_id, role_id, outlet_id)`, `(role_id)`.

### 5.10 Migration dan seed

| File (`migrations/org/`) | Isi |
|---|---|
| `<ts>_create_org_schema` | `CREATE SCHEMA IF NOT EXISTS org` (down: `DROP SCHEMA org CASCADE`) |
| `<ts>_create_org_tables` | Semua tabel 5.1 sampai 5.9 beserta index dan constraint |
| `<ts>_seed_org_permissions` | 8 permission `org.*` (bagian 5.11), katalog `org.builtin_roles` warehouse, grant bawaan `org.*` |

Migration modul lain yang menambah permission juga menambah grant bawaannya ke `org.builtin_role_permissions` **dan** ke role yang sudah ada:

```sql
INSERT INTO org.builtin_role_permissions (role_code, permission_code) VALUES ('warehouse_staff', 'inventory.goods_receipt.create');
INSERT INTO org.role_permissions (role_id, permission_code)
SELECT r.id, 'inventory.goods_receipt.create' FROM org.roles r WHERE r.code = 'warehouse_staff'
ON CONFLICT DO NOTHING;
```

### 5.11 Permission dan role bawaan (sistem warehouse)

| Kode permission | Kelompok | Label | Admin | `owner_only_grant` |
|---|---|---|---|---|
| `org.user.view` | Office: User | Lihat user | ✅ | ❌ |
| `org.user.manage` | Office: User | Kelola user (buat, ubah, nonaktifkan, aktifkan kembali) | ✅ | ✅ |
| `org.user.reset_password` | Office: User | Reset password user lain | ✅ | ❌ |
| `org.role.view` | Office: Role | Lihat role dan permission | ✅ | ❌ |
| `org.role.manage` | Office: Role | Kelola role | ✅ | ✅ |
| `org.login_history.view` | Office: User | Lihat riwayat login semua user | ✅ | ❌ |
| `org.company.manage` | Office: Pengaturan | Kelola pengaturan company dan lokasi | ✅ | ❌ |
| `org.company_tax.manage` | Office: Pengaturan | Ubah status pajak company | ❌ | ✅ |

Role bawaan warehouse (BR-WRH-OFC-ROL-001), kode dan nama: `owner` Owner, `admin` Admin, `warehouse_staff` Staf gudang, `purchasing` Purchasing, `sales_admin` Admin penjualan, `finance` Finance. Owner memegang semua permission (K7). Role selain Owner dan Admin tidak memegang permission `org.*`; grant modul lain ditambahkan migration modul itu.

## 6. Identifier dan Password

- **Username:** wajib, 3 sampai 50 karakter, huruf kecil, angka, `.`, `_`, `-`, diawali huruf atau angka, tanpa `@`. Input dinormalisasi (`strings.ToLower(strings.TrimSpace(...))`) sebelum divalidasi dan disimpan.
- **Email:** opsional; bila diisi, divalidasi format email dan dinormalisasi dengan cara yang sama.
- **Login:** `identifier` yang memuat `@` dicari sebagai email, selain itu sebagai username, selalu di company sistem itu.
- Mengubah username atau email user mencabut semua sesinya (`identifier_changed`, BR-CORE-ORG-006).
- Password mengikuti BR-CORE-ORG-002, di-hash dengan `pkg/password` (bcrypt cost 10). Password sementara: 12 karakter acak dari `crypto/rand`, memenuhi BR-CORE-ORG-002, tanpa karakter yang mirip (`0 O l 1 I`), ditampilkan sekali di response dan tidak pernah dicatat.

## 7. Token dan Sesi

### 7.1 Access token

Dibuat dengan `pkg/jwt.Manager.GenerateToken` (claim sudah ada di `pkg/jwt.Claims`):

| Claim | Isi |
|---|---|
| `sub` | ID user |
| `company_id` | ID company |
| `sid` | ID sesi (`org.sessions.id`) |
| `outlet_id` | Kosong di backoffice; dicadangkan untuk ekstensi cafe |
| `device_id` | Kosong di backoffice; dicadangkan untuk ekstensi cafe |
| `iss`, `aud` | `APP_NAME` |
| `iat`, `nbf`, `exp` | `exp = iat + AUTH_ACCESS_TOKEN_TTL` |

Header `kid` dari kunci aktif. `GET /.well-known/jwks.json` (di luar `/api/v1`, tanpa auth) menyajikan `jwt.Manager.JWKS()`, dengan `Cache-Control: public, max-age=300`.

### 7.2 Refresh token dan cookie

- Bentuk: `<session_id>.<secret>`, `secret` = 32 byte acak dari `crypto/rand` dalam base64url tanpa padding. Database menyimpan `hex(sha256(secret))`.
- Cookie: nama `refresh_token`, `HttpOnly`, `Secure` (sesuai `AUTH_COOKIE_SECURE`), `SameSite=Strict`, `Path=/api/v1/auth`, `Max-Age` = sisa umur sesi. Logout menghapusnya dengan `Max-Age=0`.
- Refresh token tidak pernah ada di body response atau log.

### 7.3 Aturan sesi

| ID | Aturan |
|---|---|
| ORG-T-01 | Login berhasil membuat baris `org.sessions`, menerbitkan access token dan cookie, mengisi `users.last_login_at`, menulis `login_attempts` (berhasil) dan audit `org.auth.login`, semua dalam satu transaksi. |
| ORG-T-02 | `POST /auth/refresh` membaca cookie, memisah `session_id` dan `secret`, lalu mengunci baris sesi (`SELECT ... FOR UPDATE`). Sesi tidak ada, dicabut, atau kedaluwarsa (bagian 5.5): 401 `SESSION_INVALID` dan cookie dihapus. |
| ORG-T-03 | Hash `secret` tidak cocok dengan `refresh_token_hash` pada sesi yang masih aktif: bila sama dengan `previous_token_hash` dan `rotated_at` belum lewat 30 detik, ini balapan wajar dua tab browser, dibalas 409 `REFRESH_SUPERSEDED` **tanpa** mencabut sesi dan **tanpa** menghapus cookie (klien mengulang refresh dengan cookie terbaru). Selain itu berarti token lama dipakai lagi: sesi dicabut dengan `token_reuse`, audit `org.auth.token_reuse`, 401 `SESSION_INVALID`. |
| ORG-T-04 | Hash cocok: `secret` baru dibuat, hash lama dipindah ke `previous_token_hash`, `refresh_token_hash`, `rotated_at`, dan `last_used_at` diperbarui, access token baru diterbitkan. User nonaktif ditolak seperti ORG-T-02. |
| ORG-T-05 | Refresh dan logout menolak request yang header `Origin`-nya tidak ada di `HTTP_ALLOWED_ORIGINS` dengan 403 `ORIGIN_NOT_ALLOWED` (NFR-CORE-ORG-004). |
| ORG-T-07 | `POST /auth/logout` mencari sesi dari `session_id` di cookie: `secret` cocok dengan hash sekarang (atau hash sebelumnya dalam masa 30 detik) mencabut sesi dengan `logout`; tidak cocok mencabut sesi dengan `token_reuse` (pemilik sah yang memegang token lama tetap mematikan sesi penyerang). Selalu 200 dan selalu menghapus cookie. |
| ORG-T-08 | Klien yang mendapat `REFRESH_SUPERSEDED` mengulang refresh **sekali**; bila mendapat `REFRESH_SUPERSEDED` lagi atau `SESSION_INVALID`, klien menampilkan halaman login. Klien web menjalankan refresh single-flight (satu refresh berjalan per tab). |
| ORG-T-06 | Mencabut sesi (logout, logout semua, ganti password, reset, nonaktif, ubah identifier) mengisi `revoked_at` dan `revoked_reason`. Access token milik sesi yang dicabut langsung ditolak, karena `AccessResolver` juga memeriksa sesi `sid` (bagian 8.3). |

### 7.4 Login gagal, penguncian, dan waktu respons

Urutan `PasswordLogin.Login`:

1. Normalisasi identifier, lalu cari user (email bila memuat `@`, selain itu username). User boleh tidak ditemukan.
2. Kunci limiter: `user:<user_id>` bila user ditemukan, selain itu `identifier:<identifier>`. Email dan username milik user yang sama berbagi hitungan.
3. Cek kunci IP (`ip:<ip>`) dan kunci identitas. Terkunci: catat `locked`, balas 423 `ACCOUNT_LOCKED` dengan `details.locked_until`, tanpa memeriksa password (BR-CORE-ORG-004).
4. Verifikasi password; user tidak ditemukan tetap menjalankan `password.Compare` terhadap hash dummy yang dibuat sekali saat start, supaya waktunya setara (NFR-CORE-ORG-003).
5. Gagal (tidak dikenal, password salah, atau nonaktif): `RecordFailedAttempt` untuk kunci identitas (`AUTH_LOCKOUT_MAX_ATTEMPTS`) dan kunci IP (`AUTH_IP_MAX_FAILURES`), catat `login_attempts`, balas 401 `INVALID_CREDENTIALS` dengan pesan "Email/username atau password salah" (BR-CORE-ORG-007).
6. Berhasil: `Reset` kunci identitas (kunci IP tidak di-reset), lalu ORG-T-01.

Limiter memori (`pkg/limiter.MemoryRateLimiter`) diperluas di #69: entri yang kuncinya sudah lewat dan tidak gagal lagi selama `AUTH_LOCKOUT_DURATION` dibersihkan berkala, dan jumlah entri dibatasi (entri tertua dibuang lebih dulu), supaya identifier acak tidak menghabiskan memori. Limiter berlaku per proses API; satu instance API di fase 1 (risiko di PRD Office area).

`PUT /auth/password` dengan password lama salah memakai kunci `user:<user_id>` yang sama: dihitung sebagai gagal, dan saat terkunci dibalas 423 `ACCOUNT_LOCKED`.

### 7.5 Provider login

```go
package auth // modules/org/usecase/auth

// ClientInfo dicatat di sesi dan login_attempts.
type ClientInfo struct {
    IP        string
    UserAgent string
}

// Tokens dikembalikan ke delivery; RefreshToken hanya untuk cookie.
type Tokens struct {
    AccessToken      string
    AccessExpiresIn  time.Duration
    RefreshToken     string
    RefreshExpiresAt time.Time
}

// SessionStarter membuat sesi dan token untuk user yang sudah terbukti identitasnya.
// Semua cara login (password sekarang, OIDC nanti) berakhir di sini, sehingga token,
// sesi, middleware, dan permission tidak berubah saat cara login bertambah.
type SessionStarter interface {
    Start(ctx context.Context, companyID, userID string, client ClientInfo) (Tokens, error)
}

// PasswordLogin adalah provider pertama: identifier + password, penguncian, catatan percobaan.
type PasswordLogin interface {
    Login(ctx context.Context, companyID, identifier, password string, client ClientInfo) (Tokens, *domain.User, error)
}
```

`companyID` untuk login diambil dari company tunggal sistem (bagian 9.2, `CompanyReader.Default`), tidak dari input klien.

## 8. Middleware (`platform/middleware`)

### 8.1 API

```go
package middleware

// Subject adalah identitas dari access token.
type Subject struct {
    UserID    string
    CompanyID string
    SessionID string
    OutletID  string // kosong di backoffice
    DeviceID  string // kosong di backoffice
}

// Access adalah hak efektif subject saat ini.
type Access struct {
    Active             bool
    MustChangePassword bool
    IsOwner            bool                // memegang role bawaan owner: semua permission
    Permissions        map[string]struct{} // gabungan role aktif (BR-CORE-ORG-025)
}

func (a Access) Has(code string) bool // IsOwner atau code ada di Permissions

// AccessResolver diimplementasikan modul org (usecase/access).
type AccessResolver interface {
    Resolve(ctx context.Context, s Subject) (Access, error)
}

type AuthOption func(*authOptions)

// AllowPasswordChangePending mengizinkan route dipakai user yang wajib ganti password.
func AllowPasswordChangePending() AuthOption

// Auth memverifikasi access token (RS256, kid, iss, aud, exp), memanggil resolver,
// menolak user nonaktif, menolak user wajib ganti password kecuali opsi di atas,
// lalu mengisi contextutil.Scope (UserID, CompanyID, OutletID, DeviceID) dan menyimpan
// Subject serta Access di fiber.Ctx.Locals.
func Auth(tokens *jwt.Manager, resolver AccessResolver, opts ...AuthOption) fiber.Handler

// RequirePermission menolak dengan 403 FORBIDDEN bila Access tidak memegang semua code.
// Dipasang setelah Auth.
func RequirePermission(codes ...string) fiber.Handler

// CORS memasang header CORS untuk origins (dengan credentials untuk cookie refresh,
// serta ExposeHeaders X-Request-ID agar klien bisa membaca ID permintaan pada error).
func CORS(origins []string) fiber.Handler

// RequireOrigin menolak request yang header Origin-nya tidak ada di origins (403 ORIGIN_NOT_ALLOWED).
func RequireOrigin(origins []string) fiber.Handler

// SubjectFrom dan AccessFrom membaca nilai yang disimpan Auth.
func SubjectFrom(c fiber.Ctx) (Subject, bool)
func AccessFrom(c fiber.Ctx) (Access, bool)

// Guard mengikat token manager dan resolver sekali, supaya modul lain tidak perlu tahu keduanya.
type Guard struct{ /* privat */ }

func NewGuard(tokens *jwt.Manager, resolver AccessResolver) *Guard
func (g *Guard) Auth(opts ...AuthOption) fiber.Handler        // sama dengan Auth(tokens, resolver, opts...)
func (g *Guard) RequirePermission(codes ...string) fiber.Handler
```

Rule `go-authentication.md` bagian 5 disesuaikan dengan signature ini.

### 8.2 Respons middleware

| Kondisi | Status | `error.code` |
|---|---|---|
| Header `Authorization` tidak ada, token rusak, algoritma bukan RS256, `kid` tidak dikenal, kedaluwarsa, `iss`/`aud` salah | 401 | `UNAUTHENTICATED` |
| User tidak ditemukan atau nonaktif | 401 | `UNAUTHENTICATED` |
| User wajib ganti password di route tanpa `AllowPasswordChangePending` | 403 | `PASSWORD_CHANGE_REQUIRED` |
| Permission kurang | 403 | `FORBIDDEN` |
| `Origin` tidak diizinkan | 403 | `ORIGIN_NOT_ALLOWED` |

### 8.3 `AccessResolver` dan cache

- Implementasi `modules/org/usecase/access` membaca: sesi `Subject.SessionID` (harus aktif, bagian 5.5), status user, `must_change_password`, role aktif user (`user_roles` dengan `outlet_id IS NULL` atau sama dengan `Subject.OutletID`, role `status = 'active'`), lalu permission role itu. Role `owner` mengisi `IsOwner = true`. Sesi tidak aktif menghasilkan `Active = false`, sehingga access token sesi yang dicabut langsung ditolak.
- Cache memori per proses, kunci `company_id:user_id:session_id:outlet_id`, umur maksimal `AUTH_ACCESS_CACHE_TTL`.
- **Generasi** mencegah data basi ditulis ulang: cache menyimpan penghitung generasi per user dan per company. `Resolve` mencatat kedua generasi sebelum membaca database, dan hanya menyimpan hasil bila keduanya belum berubah setelah membaca. Invalidasi menaikkan generasi lalu menghapus entri.
- Invalidasi per user: user diubah, dinonaktifkan, diaktifkan, direset password, ganti password, penugasan role berubah, atau sesinya dicabut. Invalidasi per company: permission atau status role berubah.
- Invalidasi dipanggil usecase **setelah** transaksi commit. Kombinasi generasi dan invalidasi setelah commit menjamin request berikutnya membaca data baru.
- Usecase memanggil invalidasi lewat interface berikut, yang dideklarasikan di `modules/org/domain` (#67):

```go
package domain

// AccessInvalidator menghapus hak akses yang di-cache setelah perubahan di-commit.
// Tidak pernah gagal; aman dipanggil berulang.
type AccessInvalidator interface {
    InvalidateUser(companyID, userID string) // user, sesinya, atau penugasan role-nya berubah
    InvalidateCompany(companyID string)      // permission atau status sebuah role berubah
}
```

- #67 mengisi `deps.Invalidator` dengan implementasi kosong (`domain.NoopAccessInvalidator`). #70 menggantinya dengan cache `usecase/access` saat membangun resolver, sehingga semua usecase yang sudah memanggilnya otomatis memakai cache yang sebenarnya. Usecase menerima `domain.AccessInvalidator` lewat constructor, tidak pernah tipe cache-nya.

| Usecase | Task | Panggilan setelah commit |
|---|---|---|
| Logout, logout lewat `token_reuse` (refresh dan logout) | #69 | `InvalidateUser` |
| Logout semua, ganti password, putus sesi sendiri | #71 | `InvalidateUser` |
| Ubah, nonaktifkan, aktifkan, reset password user, ubah penugasan role | #72 | `InvalidateUser` |
| Ubah permission, nonaktifkan, atau aktifkan role | #73 | `InvalidateCompany` |
- Satu instance API di fase 1; TTL membatasi data basi bila kelak lebih dari satu instance (sama dengan risiko limiter).

### 8.4 Pemasangan

`org.Register` memuat `*jwt.Manager` dengan `authkeys.Load`, mendaftarkannya ke `app.Services`, memasang `middleware.CORS(cfg.HTTP.AllowedOrigins)` di `app.HTTP` sekali, membuat `*middleware.Guard`, mendaftarkannya ke `app.Services` (bagian 9.1), lalu memasang route per fitur di `app.API`. Modul lain memakai guard yang sama:

```go
guard, err := platform.Resolve[*middleware.Guard](app.Services)
// ...
group := app.API.Group("/items", guard.Auth())
group.Post("", guard.RequirePermission("inventory.item.manage"), h.Create)
```

Modul lain cukup meng-import `platform` dan `platform/middleware`; tidak ada import ke paket non-`domain` milik `org`.

### 8.5 Urutan `org.Register`

`org.Register(app, opts)` menjalankan langkah berikut **berurutan**. Usecase dibangun di langkah 6 dan menyimpan dependensinya saat dibangun, jadi semua isi `deps` harus final sebelum itu; mengganti `deps.Invalidator` sesudah langkah 6 membuat usecase tetap memegang implementasi kosong.

| # | Langkah | Dibuat oleh |
|---|---|---|
| 1 | Bangun repository dan reader dari `app.DB`, muat `*jwt.Manager` dengan `authkeys.Load` | #67 |
| 2 | Isi `deps.Invalidator = domain.NoopAccessInvalidator{}` | #67 |
| 3 | Bangun cache dan resolver `usecase/access`, ganti `deps.Invalidator` dengan cache itu, bangun `*middleware.Guard`, isi `deps.Guard` | #70 (menyisipkan langkah ini di antara 2 dan 4) |
| 4 | `platform.Provide` untuk `*jwt.Manager`, reader, dan (setelah #70) `*middleware.Guard` serta `domain.AccessInvalidator` (cache yang sama dengan langkah 3, untuk modul lain yang perlu menghapus cache akses) | #67, #70 |
| 5 | Pasang `middleware.CORS` di `app.HTTP` | #67 |
| 6 | `delivery.Routes(app.API, deps)`: setiap file route membangun usecase fiturnya dari `deps` dan memasang route | #67 (kosong), #69 sampai #75 (satu baris per fitur) |

Test yang membuktikan urutan ini:

- **#70** (tanpa endpoint #69): buat sesi dan access token langsung lewat repository dan `jwt.Manager`, panggil route ber-`Auth` (200, hasil masuk cache), cabut sesi di database lalu panggil `deps.Invalidator.InvalidateUser`; request berikutnya dengan token yang sama harus langsung 401 `UNAUTHENTICATED`, tanpa menunggu `AUTH_ACCESS_CACHE_TTL`.
- **#71** (setelah #69 dan #70 merge): alur penuh lewat HTTP, yaitu login, `GET /auth/me` (200), `POST /auth/logout`, lalu `GET /auth/me` dengan access token yang sama harus langsung 401.

## 9. Registry Layanan dan Query Interface

### 9.1 Registry (`platform/services.go`)

```go
package platform

// Services adalah registry layanan bertipe, satu per proses. Modul yang didaftarkan lebih dulu
// (org pertama) menyediakan layanan untuk modul sesudahnya.
type Services struct{ /* privat, aman untuk konkuren */ }

// Provide mendaftarkan v untuk tipe T. Mendaftar tipe yang sama dua kali: error.
func Provide[T any](s *Services, v T) error

// Resolve mengambil layanan bertipe T. Belum terdaftar: ErrServiceNotFound (dengan nama tipe).
func Resolve[T any](s *Services) (T, error)

var ErrServiceNotFound = errors.New("platform: service not registered")
```

`platform.App` dan `platform.Worker` mendapat field `Services *Services`, dibuat oleh `NewApp` dan `NewWorker`. Rule `go-architecture.md` bagian 1 dan 3 mencatat registry ini sebagai cara resmi modul membaca layanan modul lain.

### 9.2 Query interface publik (`modules/org/domain/queries.go`)

```go
package domain

type CompanyProfile struct {
    ID, Name, LegalName, Address, City, PostalCode, Phone, Email, NPWP string
}

type TaxStatus struct {
    IsPKP    bool
    PKPSince *time.Time // tanggal, zona APP_TIMEZONE
}

// PPNApplies: PKP aktif dan date >= PKPSince (BR-CORE-ORG-028).
func (t TaxStatus) PPNApplies(date time.Time) bool

type CompanyReader interface {
    Default(ctx context.Context) (CompanyProfile, error) // company tunggal sistem
    Get(ctx context.Context, companyID string) (CompanyProfile, error)
    TaxStatus(ctx context.Context, companyID string) (TaxStatus, error)
}

type LocationSummary struct {
    ID, CompanyID, Type, Code, Name, Address, City, PostalCode, Phone, Status string
}

type LocationReader interface {
    Get(ctx context.Context, companyID, locationID string) (LocationSummary, error)
    GetByIDs(ctx context.Context, companyID string, ids []string) ([]LocationSummary, error)
    ListActive(ctx context.Context, companyID string, locationType string) ([]LocationSummary, error) // "" = semua tipe
}

type UserSummary struct {
    ID, Name, Username string
    Active             bool
}

type UserReader interface {
    GetByIDs(ctx context.Context, companyID string, ids []string) ([]UserSummary, error)
}

var (
    ErrCompanyNotFound  = errors.New("org: company not found")
    ErrLocationNotFound = errors.New("org: location not found")
)
```

- `org.Register` mendaftarkan `domain.CompanyReader`, `domain.LocationReader`, `domain.UserReader`, dan `*middleware.Guard` ke `app.Services`; `org.RegisterConsumers` mendaftarkan ketiga reader ke `w.Services`.
- Contoh di modul lain: `locations, err := platform.Resolve[orgdomain.LocationReader](app.Services)`.
- Semua method memfilter `company_id`; `GetByIDs` satu query (`WHERE id = ANY(?)`), tanpa N+1.

## 10. Perintah Setup

- Aplikasi sistem mendapat `cmd/setup/main.go`: memuat config, membuka database, lalu memanggil `org.RunSetup`.
- Input lewat flag: `--company-name`, `--location-code`, `--location-name`, `--owner-name`, `--owner-username`, `--owner-email` (opsional). Semua wajib kecuali email; validasi sama dengan API.

```go
package org // modules/org/setup.go

type SetupInput struct {
    CompanyName, LocationCode, LocationName string
    LocationType                            string // "warehouse" di sistem warehouse
    OwnerName, OwnerUsername, OwnerEmail    string
}

type SetupResult struct {
    CompanyID, LocationID, OwnerID string
    TemporaryPassword              string // dicetak sekali ke stdout oleh cmd/setup
}

var ErrAlreadySetUp = errors.New("org: system already has users")

// RunSetup berjalan dalam satu transaksi yang diawali pg_advisory_xact_lock(hashtext('org.setup')): menolak bila org.users sudah berisi baris
// (ErrAlreadySetUp, tanpa perubahan); membuat company, satu lokasi, role bawaan dari
// opts.BuiltinRoles beserta role_permissions dari builtin_role_permissions, dan owner
// dengan password sementara serta must_change_password = true; menulis audit org.system.setup.
func RunSetup(ctx context.Context, db *gorm.DB, opts Options, in SetupInput) (SetupResult, error)

// ReconcileBuiltinRoles membuat role bawaan di opts.BuiltinRoles yang belum ada untuk company,
// beserta grant bawaannya, tanpa mengubah role yang sudah ada. Idempoten; dijalankan
// `cmd/setup --reconcile` setelah deploy yang menambah role bawaan baru.
func ReconcileBuiltinRoles(ctx context.Context, db *gorm.DB, opts Options) (created []string, err error)
```

```go
package org // modules/org/module.go

type Options struct {
    BuiltinRoles []string // kode role bawaan yang dibuat setup, Owner wajib ada
    LocationType string   // tipe lokasi yang dibuat setup
    // TaxReady menjawab apakah fitur tarif PPN (Finance TAX) sudah tersedia.
    // nil = belum: saklar PKP terkunci (BR-WRH-OFC-CMP-003).
    TaxReady func(ctx context.Context, companyID string) (bool, error)
}

func Register(app *platform.App, opts Options) error
func RegisterConsumers(w *platform.Worker) error
```

`org.Register` menerima `Options` karena perilakunya dikonfigurasi per sistem (spek `org.md` bagian 1). Warehouse: `BuiltinRoles = {owner, admin, warehouse_staff, purchasing, sales_admin, finance}`, `LocationType = "warehouse"`, `TaxReady = nil`. `internal/bootstrap/modules.go` warehouse memanggilnya dan mendaftarkan `migrations.Module("org")` sesudah `platform`.

## 11. Status Pajak

- `PUT /company/tax` dengan `is_pkp = true` memeriksa `Options.TaxReady`; `nil` atau `false`: 409 `TAX_NOT_CONFIGURED`.
- NPWP atau `pkp_since` kosong saat mengaktifkan PKP: 422 `VALIDATION_ERROR` dengan detail field.
- Saat PKP aktif, mengubah NPWP lewat `PUT /company` ditolak 403 `FORBIDDEN`; NPWP hanya diubah lewat `PUT /company/tax` (`org.company_tax.manage`).
- `PUT /company` mengganti seluruh profil (bukan patch): field opsional yang tidak dikirim atau `null` menjadi kosong. Klien mengirim ulang semua field dari `GET /company`.
- `PUT /company/tax` dengan `is_pkp = false` menonaktifkan PKP: `pkp_since` diisi nilai yang dikirim, atau dikosongkan bila tidak dikirim. NPWP tetap bila tidak dikirim atau kosong; NPWP yang dikirim menggantinya (berlaku untuk `is_pkp` apa pun).
- Modul lain memanggil `CompanyReader.TaxStatus` saat membuat dokumen dan menyimpan salinannya (BR-CORE-ORG-028); tidak ada event perubahan status pajak.

## 12. Event

| Event | Versi | Payload (selain envelope outbox) | Diterbitkan |
|---|---|---|---|
| `org.user_deactivated` | 1 | `user_id`, `deactivated_by`, `deactivated_at` | `POST /users/{id}/deactivate`, dalam transaksi yang sama dengan perubahan status dan pencabutan sesi |

`aggregate_type = org.user`, `aggregate_id = user_id`. Katalog `docs/architecture/modules-and-events.md` bagian 4.1 diperbarui.

## 13. API

Base path `/api/v1`. Envelope, error, dan pagination mengikuti `api-spec/common.yaml` dan `pkg/response`. Detail request dan response ada di `api-spec/modules/org/` (`auth.yaml`, `users.yaml`, `roles.yaml`, `company.yaml`, `shared.yaml`).

| Method dan path | Permission | Task | FR |
|---|---|---|---|
| `GET /.well-known/jwks.json` (di luar `/api/v1`) | publik | #69 | AUT-017 |
| `POST /auth/login` | publik | #69 | AUT-001 sampai 003, 013, 014 |
| `POST /auth/refresh` | cookie + Origin | #69 | AUT-004 sampai 006 |
| `POST /auth/logout` | cookie + Origin | #69 | AUT-007 |
| `POST /auth/logout-all` | login (boleh wajib ganti password) | #71 | AUT-008 |
| `GET /auth/me` | login (boleh wajib ganti password) | #71 | AUT-018 |
| `PUT /auth/password` | login (boleh wajib ganti password) | #71 | AUT-010 sampai 012 |
| `PATCH /auth/profile` | login | #71 | USR-008 |
| `GET /auth/sessions` | login | #71 | AUT-009 |
| `DELETE /auth/sessions/{id}` | login | #71 | AUT-009 |
| `GET /login-attempts` | `org.login_history.view` | #75 | AUT-015 |
| `GET /users` | `org.user.view` | #72 | USR-001 |
| `GET /users/lookup` | login | #72 | USR-009 |
| `GET /users/{id}` | `org.user.view` | #72 | USR-010 |
| `POST /users` | `org.user.manage` | #72 | USR-002, 003 |
| `PUT /users/{id}` | `org.user.manage` | #72 | USR-004 |
| `POST /users/{id}/deactivate` | `org.user.manage` | #72 | USR-005 |
| `POST /users/{id}/activate` | `org.user.manage` | #72 | USR-006 |
| `POST /users/{id}/reset-password` | `org.user.reset_password` | #72 | USR-007 |
| `GET /roles` | `org.role.view` | #73 | ROL-002 |
| `GET /roles/lookup` | login | #73 | ROL-009 |
| `GET /roles/{id}` | `org.role.view` | #73 | ROL-002, 007 |
| `GET /roles/{id}/users` | `org.role.view` | #73 | ROL (lihat user per role) |
| `POST /roles` | `org.role.manage` | #73 | ROL-003, 004 |
| `PUT /roles/{id}` | `org.role.manage` | #73 | ROL-005, 008 |
| `POST /roles/{id}/deactivate` | `org.role.manage` | #73 | ROL-006 |
| `POST /roles/{id}/activate` | `org.role.manage` | #73 | ROL-006 |
| `GET /permissions` | `org.role.view` | #73 | ROL-007 |
| `GET /company` | `org.company.manage` | #74 | CMP-002, 006 |
| `PUT /company` | `org.company.manage` | #74 | CMP-002, 003, 008 |
| `PUT /company/tax` | `org.company_tax.manage` | #74 | CMP-003, 004 |
| `GET /locations` | `org.company.manage` | #74 | CMP-005 |
| `GET /locations/lookup` | login | #74 | CMP-009 |
| `GET /locations/{id}` | `org.company.manage` | #74 | CMP-005 |
| `PUT /locations/{id}` | `org.company.manage` | #74 | CMP-005, 008 |

Catatan:

- Menyalin role (ROL-004) dilakukan aplikasi web: memuat role sumber lalu mengirim `POST /roles` dengan permission-nya; tidak ada endpoint khusus.
- Nama company untuk header aplikasi (CMP-009) ada di `GET /auth/me`; nama gudang dari `GET /locations/lookup`.
- `PUT` memakai field `version`; versi tidak cocok: 409 `CONFLICT_STALE`.
- Route statis didaftarkan sebelum route berparameter (`/users/lookup` sebelum `/users/{id}`, rule `rbac-lookup.md`).
- Lookup hanya berisi field yang diizinkan (`id` dan `name` untuk user, NFR-CORE-ORG-006; `code` dan `type` untuk lokasi), hanya data aktif, dengan `search` dan pagination. `GET /users/lookup` hanya mencocokkan `search` pada `name` (tidak pada `username` atau `email`).
- `role_ids` dan `permission_codes` yang tidak ada atau nonaktif ditolak 422 `VALIDATION_ERROR` sebelum menulis. Pelanggaran unique constraint dipetakan lewat nama constraint ke `USERNAME_TAKEN`, `EMAIL_TAKEN`, `ROLE_NAME_TAKEN`, atau `LOCATION_CODE_TAKEN`, tidak pernah menjadi 500.
- Daftar user memuat role semua user di satu halaman dengan satu query (`WHERE user_id = ANY(?)`), tanpa N+1.

### 13.1 Aturan konkurensi

| ID | Aturan |
|---|---|
| ORG-C-01 | Setiap operasi yang bisa mengurangi jumlah owner aktif (nonaktifkan user, lepas role Owner) atau menyentuh user pemegang role Owner diawali `SELECT ... FROM org.roles WHERE company_id = ? AND code = 'owner' FOR UPDATE`, sehingga operasi seperti itu berjalan bergantian dan pengecekan "owner aktif terakhir" (BR-CORE-ORG-016) tidak bisa balapan. |
| ORG-C-02 | Menonaktifkan role mengunci baris role itu `FOR UPDATE`; menugaskan role ke user mengunci role yang ditugaskan `FOR SHARE` dan memeriksa statusnya di dalam transaksi. Dengan begitu `ROLE_IN_USE` dan penugasan role nonaktif tidak bisa lolos bersamaan. |
| ORG-C-03 | Refresh dan logout mengunci baris sesi `FOR UPDATE` (ORG-T-02, ORG-T-07). |
| ORG-C-04 | Update dengan `version` memakai `UPDATE ... WHERE id = ? AND version = ?`; 0 baris = `CONFLICT_STALE`. |

### 13.2 Kode error modul `org`

| Kode | Status | Dipakai untuk |
|---|---|---|
| `VALIDATION_ERROR` | 422 | Validasi field (`pkg/response.ValidateOrFail`), termasuk password baru tidak memenuhi BR-CORE-ORG-002 atau sama dengan password lama |
| `INVALID_BODY` | 400 | Body tidak bisa di-parse |
| `INVALID_CREDENTIALS` | 401 | Login gagal (BR-CORE-ORG-007) |
| `ACCOUNT_LOCKED` | 423 | Terkunci; `details.locked_until` |
| `SESSION_INVALID` | 401 | Refresh gagal |
| `REFRESH_SUPERSEDED` | 409 | Token baru saja dirotasi oleh request lain (ORG-T-03); ulangi refresh |
| `CURRENT_PASSWORD_WRONG` | 422 | Password lama salah saat ganti password |
| `NOT_FOUND` | 404 | Resource tidak ada di company pemanggil |
| `CONFLICT_STALE` | 409 | `version` tidak cocok |
| `USERNAME_TAKEN`, `EMAIL_TAKEN` | 409 | BR-CORE-ORG-011 |
| `ROLE_NAME_TAKEN` | 409 | BR-CORE-ORG-023 |
| `LOCATION_CODE_TAKEN` | 409 | BR-CORE-ORG-027 |
| `CANNOT_DEACTIVATE_SELF` | 409 | BR-CORE-ORG-015 |
| `LAST_OWNER` | 409 | BR-CORE-ORG-016 |
| `OWNER_ONLY` | 403 | BR-CORE-ORG-017 (semua perubahan pada user pemegang role Owner, K11), 022, 024 (kode dengan `owner_only_grant` yang ditambah atau dilepas dari role) |
| `BUILTIN_ROLE_PROTECTED` | 409 | Ubah nama, deskripsi, atau status role bawaan; ubah permission Owner atau Admin (BR-CORE-ORG-022) |
| `ROLE_IN_USE` | 409 | Nonaktifkan role yang dipegang user aktif (BR-CORE-ORG-023) |
| `TAX_NOT_CONFIGURED` | 409 | Bagian 11 |
| `UNAUTHENTICATED`, `PASSWORD_CHANGE_REQUIRED`, `FORBIDDEN`, `ORIGIN_NOT_ALLOWED` | 401, 403 | Bagian 8.2 |

Sentinel error di `modules/org/domain/errors.go` dipetakan ke kode di atas oleh handler (rule `go-error-handling.md`).

## 14. Audit

Semua lewat `platform/audit.Recorder` dalam transaksi yang sama. Field sensitif (hash, password sementara, token) tidak pernah masuk `Before`/`After`.

`Recorder` mengambil company dan pelaku dari context (`platform.md` bagian 7.2). Operasi yang tidak lewat middleware `Auth` memasang scope sendiri dengan `contextutil.WithScope` sebelum menulis audit:

| Operasi | `CompanyID` | `UserID` (pelaku) |
|---|---|---|
| Login berhasil | Company sistem | User yang login |
| Refresh: `token_reuse` | Company sesi | Pemilik sesi |
| Logout lewat cookie | Company sesi | Pemilik sesi |
| Setup dan rekonsiliasi role | Company yang dibuat atau yang ada | Kosong (proses sistem) |

| `action` | `entity_type` | Kapan |
|---|---|---|
| `org.system.setup` | `org.company` | Setup |
| `org.system.reconcile_roles` | `org.company` | Reconcile role bawaan |
| `org.auth.login`, `org.auth.logout`, `org.auth.logout_all`, `org.auth.token_reuse` | `org.session` | Bagian 7 |
| `org.auth.password_changed` | `org.user` | Ganti password sendiri |
| `org.session.revoke` | `org.session` | Putus sesi sendiri |
| `org.user.create`, `org.user.update`, `org.user.deactivate`, `org.user.activate`, `org.user.reset_password`, `org.user.update_profile` | `org.user` | Bagian 13 |
| `org.role.create`, `org.role.update`, `org.role.deactivate`, `org.role.activate` | `org.role` | Bagian 13; `Before`/`After` memuat daftar permission |
| `org.company.update`, `org.company_tax.update` | `org.company` | Bagian 13 |
| `org.location.update` | `org.location` | Bagian 13 |

Login gagal tidak masuk audit karena sudah ada di `org.login_attempts`.

## 15. Titik Ekstensi Sistem Cafe

Dibangun developer cafe (ADR-0014) tanpa mengubah perilaku sistem warehouse:

| Kebutuhan cafe | Titik ekstensi di inti |
|---|---|
| Penugasan role per outlet | `org.user_roles.outlet_id` (5.9); `AccessResolver` sudah menggabungkan role company dan role outlet `Subject.OutletID` (8.3) |
| Scope outlet di request | Claim `outlet_id` dan `Subject.OutletID`; middleware tambahan cafe memeriksa akses outlet setelah `Auth` |
| Sesi perangkat POS | Claim `device_id`; tabel `org.device_sessions` dan endpoint pendaftaran perangkat ditambah migration dan usecase cafe; `org.sessions` tidak diubah |
| Login staf dengan PIN di perangkat | Provider baru yang berakhir di `SessionStarter.Start` atau penerbit token perangkat sendiri; PIN bukan provider login backoffice; `pin_hash` di tabel cafe, bukan `user_identities` |
| Staf tanpa akses backoffice | Opsi tambahan di `Options` (misalnya izin membuat user tanpa identitas `password`); default inti tetap membuat password sementara (BR-CORE-ORG-013) |
| Role bawaan cafe | Baris baru di `org.builtin_roles` lewat migration cafe, dipilih lewat `Options.BuiltinRoles` di `apps/cafe-api` |
| Lokasi bertipe `outlet` | `org.locations.type = 'outlet'`; kaitannya dengan tabel outlet ditambah cafe |

## 16. Pemetaan ke Task

| Task | File utama (relatif `packages/go-core/` kecuali disebut lain) | Isi |
|---|---|---|
| #67 kerangka | `migrations/org/*` (3 file), `modules/org/domain/*` (termasuk `queries.go`), `modules/org/infrastructure/*` (model, repository semua tabel, dan reader `CompanyReader`, `LocationReader`, `UserReader`), `platform/services.go` (+ field `Services` di App dan Worker), `platform/config` (bagian 4), `platform/authkeys`, `platform/middleware` bagian dasar (`Subject`, `Access`, `AccessResolver`, `CORS`, `RequireOrigin`, `SubjectFrom`, `AccessFrom`; tanpa `Auth`, `RequirePermission`, dan `Guard`), `domain.AccessInvalidator` dan `domain.NoopAccessInvalidator`, `modules/org/module.go` (`Options`, struct `deps` yang membangun repository, reader, `*jwt.Manager`, dan `deps.Invalidator` kosong; `Register` memasang CORS, mendaftarkan reader dan `*jwt.Manager` ke registry, lalu memanggil `delivery.Routes`), `modules/org/delivery/routes.go` (kosong), `apps/warehouse-api/internal/bootstrap/modules.go`, `.env.example`, `.gitignore` (`.secrets/`), `platform.md` bagian 3, 4, dan 9 | Fondasi yang dipakai semua task sesudahnya |
| #68 setup | `modules/org/setup.go`, `modules/org/usecase/setup/*`, `apps/warehouse-api/cmd/setup/main.go` (termasuk `--reconcile`) | Bagian 10 |
| #69 login | `modules/org/usecase/auth/{login,refresh,logout,session_starter}.go`, `pkg/limiter` (pembersihan dan batas entri), `modules/org/delivery/auth_routes.go`, `auth_handler.go`, `auth_dto.go`, route JWKS, satu baris di `delivery/routes.go` | Bagian 7, endpoint #69 di bagian 13. Memakai `RequireOrigin` dan `CompanyReader.Default` dari #67 |
| #70 middleware | `platform/middleware/{auth,permission,guard}.go`, `modules/org/usecase/access/*`, di `module.go`: langkah 3 dan 4 bagian 8.5 (resolver, cache, `deps.Invalidator`, `*middleware.Guard`, `deps.Guard`, registry), sebelum `delivery.Routes` | Bagian 8, termasuk test urutan versi #70 di bagian 8.5 |
| #71 profil dan sesi | `modules/org/usecase/auth/{me,password,sessions,profile,logout_all}.go`, tambahan di `auth_routes.go` dan `auth_handler.go` | Endpoint #71 (termasuk logout semua, karena butuh middleware `Auth` dari #70), test alur penuh logout di bagian 8.5 |
| #72 user | `modules/org/usecase/user/*`, `delivery/user_routes.go`, `user_handler.go`, `user_dto.go`, `domain/events.go` | Endpoint #72, event bagian 12 |
| #73 role | `modules/org/usecase/role/*`, `delivery/role_routes.go`, `role_handler.go`, `role_dto.go` | Endpoint #73 |
| #74 company | `modules/org/usecase/company/*`, `delivery/company_routes.go`, `company_handler.go`, `company_dto.go` | Endpoint #74, bagian 11. Reader dari #67 dipakai ulang |
| #75 riwayat login | `modules/org/usecase/loginhistory/*`, `delivery/login_history_routes.go`, handler, DTO | Endpoint #75 |
| #76 smoke | `apps/warehouse-api/internal/smoke/phase0_test.go` (atau `cmd/api` test), `apps/warehouse-api/AGENTS.md` | Fase 0 warehouse (ADR-0014) |

`delivery/routes.go` dibuat #67 dan hanya berisi pemanggilan `register<Fitur>Routes(api, deps)`; setiap task menambah satu baris di sana. Setiap file route membangun usecase fiturnya sendiri dari `deps`, sehingga `module.go` hanya diubah #67 dan #70. Task yang memakai `deps.Guard` (#71 sampai #75) sudah di-block oleh #70. `deps.Invalidator` tersedia sejak #67, sehingga #69 bisa memanggilnya tanpa menunggu #70 (bagian 8.3).

## 17. Test

- Mengikuti `platform.md` bagian 11: unit test dengan `testify`, test integrasi membaca `TEST_DATABASE_URL` dan `t.Skip` bila kosong, setiap test memakai database atau schema terisolasi.
- Usecase diuji dengan repository mock; aturan BR diuji satu per satu dengan nama test yang menyebut ID-nya (misalnya `TestDeactivate_LastOwner_BRCOREORG016`).
- Wajib ada: access token sesi yang sudah dicabut langsung ditolak lewat `Auth` (bagian 8.5: versi repository di #70, alur HTTP penuh di #71), dua penonaktifan owner bersamaan menyisakan satu owner (ORG-C-01, transaksi paralel), penonaktifan role dan penugasannya bersamaan (ORG-C-02), resolver tidak menyimpan hasil basi saat invalidasi terjadi di tengah pembacaan (generasi, bagian 8.3), limiter membersihkan entri lama, logout dengan token lama mencabut sesi (ORG-T-07), audit login tertulis tanpa middleware (bagian 14), rotasi refresh dan deteksi pemakaian ulang (ORG-T-03), refresh paralel dengan token yang sama (satu berhasil, yang lain `REFRESH_SUPERSEDED`, sesi tetap aktif), token lama dipakai setelah 30 detik (sesi dicabut), penguncian dan reset, waktu respons login gagal tidak bergantung pada ada tidaknya identifier (perbandingan kasar, bukan benchmark), invalidasi cache `AccessResolver`, `CONFLICT_STALE`, dan event `org.user_deactivated` ikut rollback bila transaksi gagal.
- Token test dibuat dengan `pkg/jwt.GenerateRSAKeyPair`; tidak ada file kunci di repo.

## 18. Pertanyaan Terbuka

| # | Pertanyaan | Status | Jawaban |
|---|---|---|---|
| 1 | Angka sesi dan penguncian lewat menu atau konfigurasi server (spek `org.md` pertanyaan 1) | Dipakai usulan | Konfigurasi server (bagian 4) |
| 2 | Masa simpan riwayat login (spek `org.md` pertanyaan 2) | Dipakai usulan | 1 tahun; job pembersih menyusul |
