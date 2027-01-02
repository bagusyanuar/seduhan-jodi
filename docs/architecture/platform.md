# Kontrak Platform: `packages/go-core/platform`

| | |
|---|---|
| **Paket** | `packages/go-core/platform` dan `packages/go-core/migrations/platform` |
| **Kode ID** | `CORE-PLATFORM` |
| **Dipakai oleh** | Sistem warehouse (`apps/warehouse-api`) dan sistem cafe (`apps/cafe-api`), serta semua modul di `packages/go-core/modules` |
| **Status** | Draft |
| **Versi** | 0.10 |
| **Pemilik** | Bersama (ADR-0011): dibangun developer sistem warehouse di fase 0, direview developer sistem cafe |
| **Terakhir diperbarui** | 2027-01-02 |
| **Dokumen terkait** | [ADR-0002](./adr/0002-go-modular-monolith.md), [ADR-0008](./adr/0008-database-and-migration-strategy.md), [ADR-0011](./adr/0011-team-split-and-module-ownership.md), [ADR-0012](./adr/0012-backend-apps-per-system-and-go-core.md), [Modul dan Event](./modules-and-events.md), rule `go-architecture.md`, `go-events-outbox.md`, `go-data-modeling.md`, `go-logging.md`, `go-response.md`, `multi-outlet.md` |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-26 | Tech lead project | Draft awal: struktur paket, konfigurasi, migration, outbox, eventbus, audit, nomor dokumen, helper server dan worker (issue #28) |
| 0.2 | 2026-12-26 | Developer warehouse | Index `platform.outbox` disesuaikan dengan migration (`(created_at) WHERE published_at IS NULL`), PR #49 |
| 0.3 | 2026-12-27 | Developer warehouse | Urutan event: tie-breaker `id`, `created_at` memakai jam database, hanya satu relay yang mengklaim pada satu waktu (persiapan issue #36) |
| 0.4 | 2026-12-27 | Developer warehouse | Pemetaan tugas bagian 12: relay dan `platform.Worker` diarahkan ke #36 |
| 0.5 | 2026-12-27 | Developer warehouse | Bagian 10: `go.mod` aplikasi sistem memuat `require` go-core `v0.0.0` dan `replace` ke `../../packages/go-core`, supaya bisa di-build tanpa `go.work` (PR #57) |
| 0.6 | 2026-12-27 | Developer warehouse | Bagian 3: `.env.example` per aplikasi sistem untuk development lokal; aplikasi tetap hanya membaca environment proses |
| 0.7 | 2026-12-27 | Developer warehouse | Bagian 3: `DATABASE_URL` divalidasi saat start, DSN key-value ditolak, password kuat lewat percent-encoding, `@` setelah host wajib `%40` (PR #61) |
| 0.8 | 2026-12-30 | Developer warehouse | Bagian 2, 3, 9.1, 9.2: tambah `platform/services.go`, `platform/authkeys/`, `platform/middleware/`, `migrations/org/`, `Config.Auth`, `HTTP.AllowedOrigins`, `HTTP.TrustedProxies` (perilaku proxy tepercaya di `NewApp`), dan field `Services` di `App` dan `Worker` (#67) |
| 0.9 | 2026-12-31 | Developer warehouse | Bagian 9.1: error handler `platform.App` memakai pesan bahasa Indonesia dan mencatat 5xx beserta `request_id` (#115) |
| 0.10 | 2027-01-02 | Developer warehouse | Bagian 9.1: middleware global header security (`X-Content-Type-Options`, `X-Frame-Options`, `Content-Security-Policy`, `Referrer-Policy`, `Cross-Origin-Resource-Policy`) di `platform.App` (#132) |

---

## 1. Tujuan Dokumen

Dokumen ini adalah **kontrak** fondasi backend bersama. Task epic CORE-PLATFORM (#30 sampai #37) dan epic modul `org` dibangun dari kontrak ini tanpa membuat keputusan desain baru.

- Signature di dokumen ini adalah API publik. Nama tipe dan fungsi boleh ditambah saat implementasi, tapi yang tertulis di sini tidak diubah tanpa PR ke dokumen ini.
- Detail yang tidak tertulis (nama fungsi privat, struktur file di dalam paket) bebas dipilih implementer, selama mengikuti rule.
- Perubahan dokumen ini direview pemilik kedua sistem.

## 2. Struktur Paket

```text
packages/go-core/
├── platform/
│   ├── app.go               # platform.App: proses HTTP (bagian 9)
│   ├── worker.go            # platform.Worker: proses background (bagian 9)
│   ├── services.go          # registry layanan bertipe (App.Services, Worker.Services)
│   ├── config/              # pemuatan konfigurasi dari environment (bagian 3)
│   ├── authkeys/            # memuat file kunci RSA menjadi *jwt.Manager
│   ├── middleware/          # CORS, RequireOrigin, tipe Subject/Access/AccessResolver
│   ├── database/            # koneksi PostgreSQL (bagian 4)
│   ├── migrate/             # runner migration per modul (bagian 4)
│   ├── outbox/              # Event, Publisher, Relay (bagian 5)
│   ├── eventbus/            # registrasi consumer, pengiriman, retry (bagian 6)
│   ├── audit/               # audit log (bagian 7)
│   └── docnumber/           # nomor dokumen otomatis (bagian 8)
└── migrations/
    ├── embed.go             # package migrations: FS embed.FS berisi semua folder modul
    ├── platform/            # migration tabel milik platform
    └── org/                 # migration schema org (tabel, index, seed permission & role bawaan)
```

Aturan import (dijaga `depguard`, rule `go-architecture.md`):

- `platform/...` boleh import `pkg/...`, tidak boleh import `modules/...`.
- `pkg/...` tidak boleh import `platform/...`.
- Middleware Auth, RBAC, dan scope (`platform/middleware`) dibuat di epic modul `org`, bukan di epic ini.

## 3. Konfigurasi (`platform/config`)

Setiap sistem punya deployment sendiri, jadi nama variabel **tidak** diberi prefix per sistem. Konfigurasi khusus satu sistem ditaruh di `internal/config` aplikasinya, di atas struct ini.

```go
package config

type Config struct {
    App    App
    HTTP   HTTP
    DB     DB
    Log    Log
    Outbox Outbox
    Auth   Auth
}

type App struct {
    Env             string         // "development" | "staging" | "production"
    Name            string         // nama layanan di log, misalnya "warehouse-api"
    Timezone        *time.Location // zona waktu bisnis, untuk periode nomor dokumen
    ShutdownTimeout time.Duration
}

type HTTP struct {
    Addr           string
    ReadTimeout    time.Duration
    WriteTimeout   time.Duration
    BodyLimit      int // byte
    AllowedOrigins []string
    TrustedProxies []string
}

type DB struct {
    URL             string
    MaxOpenConns    int
    MaxIdleConns    int
    ConnMaxLifetime time.Duration
}

type Log struct {
    Level string // kosong = default pkg/logger
}

type Outbox struct {
    PollInterval time.Duration
    BatchSize    int
    MaxAttempts  int
    BackoffBase  time.Duration
    BackoffMax   time.Duration
}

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

// Load membaca environment, mengisi default, dan memvalidasi.
// Error menyebut semua variabel wajib yang kosong atau salah format sekaligus.
func Load() (Config, error)

// LoadFrom sama dengan Load, dengan sumber variabel yang bisa diganti (untuk test).
func LoadFrom(lookup func(key string) (string, bool)) (Config, error)
```

| Variabel | Wajib | Default | Keterangan |
|---|---|---|---|
| `APP_ENV` | Tidak | `development` | `development`, `staging`, atau `production`; nilai lain ditolak |
| `APP_NAME` | Ya | - | Nama layanan, dipakai di log (`service`) |
| `APP_TIMEZONE` | Tidak | `Asia/Jakarta` | Zona waktu bisnis (nama IANA) |
| `SHUTDOWN_TIMEOUT` | Tidak | `15s` | Batas waktu graceful shutdown |
| `HTTP_ADDR` | Tidak | `:8080` | Alamat listen API |
| `HTTP_READ_TIMEOUT` | Tidak | `15s` | |
| `HTTP_WRITE_TIMEOUT` | Tidak | `30s` | |
| `HTTP_BODY_LIMIT` | Tidak | `4194304` | Byte (4 MiB) |
| `DATABASE_URL` | Ya | - | URL PostgreSQL (`postgres://` atau `postgresql://`), misalnya `postgres://user:pass@localhost:5432/yuli?sslmode=disable`. Karakter khusus di user dan password wajib di-percent-encode (lihat di bawah tabel) |
| `DB_MAX_OPEN_CONNS` | Tidak | `20` | |
| `DB_MAX_IDLE_CONNS` | Tidak | `5` | |
| `DB_CONN_MAX_LIFETIME` | Tidak | `30m` | |
| `LOG_LEVEL` | Tidak | kosong | `debug`, `info`, `warn`, `error` |
| `OUTBOX_POLL_INTERVAL` | Tidak | `1s` | Jeda polling relay dan dispatcher |
| `OUTBOX_BATCH_SIZE` | Tidak | `100` | Jumlah baris per klaim |
| `OUTBOX_MAX_ATTEMPTS` | Tidak | `10` | Batas percobaan per consumer sebelum dead-letter |
| `OUTBOX_BACKOFF_BASE` | Tidak | `2s` | Backoff eksponensial: `base × 2^(attempt-1)` |
| `OUTBOX_BACKOFF_MAX` | Tidak | `10m` | Batas atas backoff |
| `HTTP_ALLOWED_ORIGINS` | Ya di staging/prod | `http://localhost:5173` di development | Daftar origin aplikasi web dipisah koma (CORS & cek `Origin`) |
| `HTTP_TRUSTED_PROXIES` | Tidak | kosong | Daftar IP/CIDR reverse proxy dipisah koma untuk `X-Forwarded-For` |
| `AUTH_JWT_PRIVATE_KEY_FILE` | Ya untuk API | - | Path file PEM kunci privat RSA (min 2048 bit) |
| `AUTH_JWT_PREVIOUS_PUBLIC_KEY_FILES` | Tidak | kosong | Daftar path PEM kunci publik lama dipisah koma untuk rotasi kunci |
| `AUTH_ACCESS_TOKEN_TTL` | Tidak | `15m` | Masa berlaku access token |
| `AUTH_SESSION_IDLE_TTL` | Tidak | `168h` | Masa idle sesi refresh (7 hari) |
| `AUTH_SESSION_MAX_TTL` | Tidak | `720h` | Masa maksimal sesi sejak login (30 hari) |
| `AUTH_LOCKOUT_MAX_ATTEMPTS` | Tidak | `5` | Batas gagal login sebelum akun dikunci sementara |
| `AUTH_LOCKOUT_DURATION` | Tidak | `15m` | Durasi penguncian akun |
| `AUTH_IP_MAX_FAILURES` | Tidak | `50` | Batas gagal login per IP dalam `AUTH_LOCKOUT_DURATION` |
| `AUTH_COOKIE_SECURE` | Tidak | `true` | Hanya boleh `false` bila `APP_ENV=development` |
| `AUTH_ACCESS_CACHE_TTL` | Tidak | `60s` | Batas umur cache `AccessResolver` |
| `TEST_DATABASE_URL` | Tidak | - | Hanya untuk test integrasi; test dilewati (`t.Skip`) bila kosong |

- Durasi memakai format `time.ParseDuration`; semua durasi harus lebih dari `0`, kecuali `DB_CONN_MAX_LIFETIME` yang boleh `0` (tanpa batas).
- Implementasi memakai library standar (`os.LookupEnv`), tanpa dependensi baru.
- `DATABASE_URL` divalidasi saat start: harus URL dengan skema `postgres://` atau `postgresql://` dan punya host, baik di URL maupun sebagai direktori unix socket di parameter `host` (`postgres://user:pass@/yuli?host=/var/run/postgresql`). DSN key-value (`host=... user=...`) ditolak. Pesan error tidak pernah memuat isi URL.
- Password kuat boleh memakai karakter apa pun, asalkan user dan password di-percent-encode di dalam URL: `@` jadi `%40`, `:` jadi `%3A`, `/` jadi `%2F`, `?` jadi `%3F`, `#` jadi `%23`, `%` jadi `%25`, spasi jadi `%20` (bukan `+`). Driver (pgx) men-decode-nya kembali ke password asli. Untuk meng-encode: `python3 -c 'import urllib.parse,sys;print(urllib.parse.quote(sys.argv[1],safe=""))' '<password>'`. Validasi saat start menangkap password mentah yang memuat `/`, `?`, atau `#`, serta `%` yang tidak diikuti dua digit heksadesimal, dan menolaknya dengan petunjuk encode (sebelumnya gagal saat connect dengan error yang menyesatkan). Validasi tidak bisa menangkap `%` yang kebetulan diikuti dua digit heksadesimal: `ab%41cd` terbaca `abAcd` lalu gagal saat login. Karena itu `%` di password selalu ditulis `%25`. Semua `@` mentah setelah host (di nama database, nilai parameter query, atau fragment) juga ditolak, karena tidak bisa dibedakan dari password yang terpotong; tulis `@` di tempat itu sebagai `%40` (misalnya `application_name=a%40b`).
- Di `.env` yang di-`source` ke shell, apit `DATABASE_URL` dengan kutip tunggal bila password memuat `$` atau `` ` ``, karena di dalam kutip ganda shell meng-expand-nya. Kutip tunggal di dalam password di-encode jadi `%27`.
- Aplikasi tidak membaca file `.env`. Untuk development lokal, setiap aplikasi sistem punya `.env.example` (misalnya `apps/warehouse-api/.env.example`) yang berisi semua variabel di tabel ini; developer menyalinnya ke `.env` (gitignored) dan memuatnya ke shell (`set -a; source .env; set +a`). Variabel baru di tabel ini juga ditambahkan ke `.env.example` setiap aplikasi sistem.
- Rahasia (password database) tidak pernah dicetak ke log, termasuk di pesan error `Load`.

## 4. Database dan Migration

### 4.1 Koneksi (`platform/database`)

PostgreSQL minimal versi 15 (`UNIQUE NULLS NOT DISTINCT` dipakai modul `org`); CI memakai versi 17.

```go
package database

// Open membuka GORM dengan driver PostgreSQL (gorm.io/driver/postgres), mengatur pool dari cfg,
// memakai logger GORM yang menulis lewat zap, dan melakukan ping sekali.
func Open(ctx context.Context, cfg config.DB, log *zap.Logger) (*gorm.DB, error)

// Ping dipakai /readyz.
func Ping(ctx context.Context, db *gorm.DB) error

// Close menutup pool.
func Close(db *gorm.DB) error
```

- Transaksi selalu lewat `pkg/trx` (`trx.NewGormManager(db)`); repository memakai `trx.GetDB(ctx, db)`.
- GORM `AutoMigrate` dilarang (rule `go-data-modeling.md`).

### 4.2 Migration (`platform/migrate`)

Tabel milik platform berada di schema **`platform`**, dengan folder `migrations/platform/` dan tabel versi `public.schema_migrations_platform`. Platform selalu dijalankan **paling awal**, sebelum `org` (ADR-0008 tetap berlaku untuk modul; platform diperlakukan seperti modul pertama).

```go
package migrate

type Module struct {
    Name string // "platform", "org", "inventory", ...; dipakai untuk tabel versi schema_migrations_<name>
    FS   fs.FS  // folder migration modul itu (berisi <timestamp>_<nama>.up.sql dan .down.sql)
}

type Status struct {
    Module  string
    Version uint // 0 bila belum ada migration yang dijalankan
    Dirty   bool
}

type Runner struct{ /* privat */ }

func New(db *sql.DB, modules []Module, log *zap.Logger) (*Runner, error)

// Up menjalankan migration semua modul berurutan. Berhenti di modul pertama yang gagal;
// modul sesudahnya tidak dijalankan. Modul yang sudah mutakhir dilewati.
func (r *Runner) Up(ctx context.Context) error

// Down mundur steps langkah untuk satu modul (untuk development).
func (r *Runner) Down(ctx context.Context, module string, steps int) error

// Force menyetel versi satu modul dan menghapus status dirty (pemulihan manual).
func (r *Runner) Force(ctx context.Context, module string, version int) error

// Status mengembalikan versi dan status dirty setiap modul, sesuai urutan.
func (r *Runner) Status(ctx context.Context) ([]Status, error)
```

```go
package migrations // packages/go-core/migrations

//go:embed */*.sql
var FS embed.FS

// Module mengembalikan migrate.Module untuk folder name, misalnya migrations.Module("platform").
func Module(name string) migrate.Module
```

- Library: `github.com/golang-migrate/migrate/v4`, driver database `pgx/v5`, sumber `iofs`. Setiap modul memakai `x-migrations-table=schema_migrations_<modul>` di schema `public`.
- Nama file: timestamp UTC, misalnya `20261226090000_create_platform_schema.up.sql`. Setiap file `up` punya pasangan `down`.
- Migration pertama `platform` membuat schema: `CREATE SCHEMA IF NOT EXISTS platform;` (down: `DROP SCHEMA IF EXISTS platform CASCADE;`).
- Status dirty dicatat per modul oleh golang-migrate. Modul lain tidak ikut terkunci.
- `cmd/migrate` di aplikasi sistem menyediakan subcommand `up`, `status`, `down <modul> <langkah>`, dan `force <modul> <versi>`. `down` dan `force` menolak jalan bila `APP_ENV=production`, kecuali diberi flag `--yes-production`.

## 5. Outbox (`platform/outbox`)

### 5.1 Tabel `platform.outbox`

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | `UUID` PK | `event_id`, UUID v7 |
| `event_type` | `VARCHAR(100)` NOT NULL | `<modul>.<entitas>_<kata kerja lampau>` |
| `version` | `INT` NOT NULL DEFAULT 1 | Versi payload |
| `company_id` | `UUID` NOT NULL | Scope (rule `multi-outlet.md`) |
| `outlet_id` | `UUID` NULL | Diisi untuk event level outlet |
| `aggregate_type` | `VARCHAR(100)` NOT NULL | Misalnya `procurement.goods_receipt` |
| `aggregate_id` | `UUID` NOT NULL | |
| `payload` | `JSONB` NOT NULL | Data yang dibutuhkan consumer |
| `occurred_at` | `TIMESTAMPTZ` NOT NULL | Waktu kejadian bisnis |
| `created_at` | `TIMESTAMPTZ` NOT NULL DEFAULT `clock_timestamp()` | Waktu baris ditulis, selalu dari jam database (aplikasi tidak mengisinya). Dasar urutan bersama `id` |
| `published_at` | `TIMESTAMPTZ` NULL | Diisi relay setelah delivery per consumer dibuat |

Index: `(created_at) WHERE published_at IS NULL` untuk klaim relay.

### 5.2 API

```go
package outbox

type Event struct {
    ID            string          // UUID v7; diisi NewEvent
    Type          string
    Version       int
    CompanyID     string
    OutletID      string          // boleh kosong
    AggregateType string
    AggregateID   string
    OccurredAt    time.Time
    Payload       json.RawMessage
}

// NewEvent membuat Event dengan ID baru dan payload hasil json.Marshal(data).
func NewEvent(eventType string, version int, companyID, aggregateType, aggregateID string,
    occurredAt time.Time, data any) (Event, error)

var ErrNoTransaction = errors.New("outbox: publish requires an active transaction")

type Publisher interface {
    // Publish menyimpan e ke platform.outbox dalam transaksi yang dibawa ctx (pkg/trx).
    // Tanpa transaksi aktif, Publish mengembalikan ErrNoTransaction dan tidak menyimpan apa pun.
    Publish(ctx context.Context, events ...Event) error
}

func NewPublisher(db *gorm.DB) Publisher
```

- Urutan event adalah `(created_at, id)`. Urutan ini hanya bermakna bila usecase mengubah atau mengunci agregatnya **sebelum** `Publish`, sehingga dua transaksi pada agregat yang sama berjalan bergantian.
- Event dan struct payload setiap modul dideklarasikan di `domain/events.go` modul penerbit; usecase membuat `outbox.Event` lewat `NewEvent` (rule `go-events-outbox.md`).
- Relay (`outbox.Relay`) adalah bagian dari eventbus dan dijalankan oleh worker; modul tidak memanggilnya langsung.

## 6. Eventbus (`platform/eventbus`)

### 6.1 Alur

```mermaid
sequenceDiagram
    participant U as Usecase (modul penerbit)
    participant O as platform.outbox
    participant R as Relay (worker)
    participant D as platform.event_deliveries
    participant P as Dispatcher (worker)
    participant C as Consumer (modul konsumen)
    U->>O: Publish dalam transaksi bisnis
    R->>O: klaim baris belum terbit (SKIP LOCKED)
    R->>D: satu baris delivery per consumer terdaftar
    R->>O: isi published_at (transaksi yang sama)
    P->>D: klaim delivery yang jatuh tempo (SKIP LOCKED)
    P->>C: panggil handler dalam transaksi
    C->>C: efek + platform.processed_events (transaksi yang sama)
    P->>D: status done, atau jadwal ulang / dead
```

### 6.2 Tabel

`platform.event_deliveries`: status pengiriman satu event ke satu consumer.

| Kolom | Tipe | Keterangan |
|---|---|---|
| `event_id` | `UUID` NOT NULL | FK ke `platform.outbox(id)` |
| `consumer` | `VARCHAR(100)` NOT NULL | Nama consumer, unik global, format `<modul>.<nama>` |
| `aggregate_id` | `UUID` NOT NULL | Salinan dari outbox, untuk urutan per agregat |
| `event_created_at` | `TIMESTAMPTZ` NOT NULL | Salinan `outbox.created_at`, untuk urutan |
| `status` | `VARCHAR(50)` NOT NULL | `pending`, `done`, `dead` (CHECK) |
| `attempts` | `INT` NOT NULL DEFAULT 0 | |
| `next_attempt_at` | `TIMESTAMPTZ` NOT NULL | |
| `last_error` | `TEXT` NULL | |
| `updated_at` | `TIMESTAMPTZ` NOT NULL | |

PK `(event_id, consumer)`. Index: `(status, next_attempt_at) WHERE status = 'pending'` dan `(consumer, aggregate_id, event_created_at)`.

`platform.processed_events`: penanda idempotensi, ditulis consumer dalam transaksi efeknya (rule `go-events-outbox.md`).

| Kolom | Tipe | Keterangan |
|---|---|---|
| `consumer` | `VARCHAR(100)` NOT NULL | |
| `event_id` | `UUID` NOT NULL | |
| `processed_at` | `TIMESTAMPTZ` NOT NULL DEFAULT `now()` | |

PK `(consumer, event_id)`.

### 6.3 API

```go
package eventbus

// Handler dipanggil di dalam transaksi; ctx membawa transaksi itu (pkg/trx).
// Repository consumer memakai trx.GetDB(ctx, db) sehingga efeknya ikut transaksi yang sama.
type Handler func(ctx context.Context, e outbox.Event) error

type Bus struct{ /* privat */ }

func New(db *gorm.DB, tx trx.Manager, cfg config.Outbox, log *zap.Logger) *Bus

// Subscribe mendaftarkan consumer untuk satu event_type. Satu consumer boleh berlangganan
// beberapa event_type. Nama consumer yang sama untuk event_type yang sama ditolak (panic saat start).
func (b *Bus) Subscribe(eventType, consumer string, h Handler)

// Run menjalankan relay dan dispatcher sampai ctx dibatalkan, lalu berhenti setelah
// pekerjaan yang sedang berjalan selesai.
func (b *Bus) Run(ctx context.Context) error
```

### 6.4 Aturan pengiriman

| ID | Aturan |
|---|---|
| BR-CORE-PLATFORM-001 | Relay mengklaim maksimal `OUTBOX_BATCH_SIZE` baris `published_at IS NULL` urut `(created_at, id)` dengan `FOR UPDATE SKIP LOCKED`, membuat satu baris `event_deliveries` (status `pending`, `next_attempt_at = now()`) untuk setiap consumer yang berlangganan `event_type` itu, lalu mengisi `published_at`, semuanya dalam satu transaksi. Event tanpa consumer langsung diisi `published_at`. Transaksi relay diawali `pg_try_advisory_xact_lock`; bila lock sedang dipegang instance lain, putaran itu dilewati. Dengan begitu event yang lebih baru tidak bisa diterbitkan mendahului event yang lebih lama. |
| BR-CORE-PLATFORM-002 | Dispatcher mengklaim delivery `pending` yang `next_attempt_at <= now()` dengan `FOR UPDATE SKIP LOCKED`, **hanya** bila tidak ada delivery lain untuk consumer dan `aggregate_id` yang sama dengan `(event_created_at, event_id)` lebih kecil yang belum `done`. Ini menjaga urutan per agregat per consumer. |
| BR-CORE-PLATFORM-003 | Handler dijalankan dalam satu transaksi bersama: insert `processed_events` dengan `ON CONFLICT DO NOTHING` (bila baris sudah ada, efek dilewati), efek consumer, dan update delivery menjadi `done`. Efek tercatat tepat sekali walau event terkirim lebih dari sekali. |
| BR-CORE-PLATFORM-004 | Bila handler mengembalikan error atau panic, transaksi di-rollback. Di transaksi terpisah: `attempts + 1`, `last_error` diisi, `next_attempt_at = now() + min(OUTBOX_BACKOFF_BASE × 2^(attempts-1), OUTBOX_BACKOFF_MAX)`. |
| BR-CORE-PLATFORM-005 | Setelah `attempts` mencapai `OUTBOX_MAX_ATTEMPTS`, status menjadi `dead` dan dicatat di log level `error` dengan `event_id`, `event_type`, `consumer`, dan `last_error`. Event tidak pernah dibuang diam-diam. |
| BR-CORE-PLATFORM-006 | Delivery `dead` **menahan** event berikutnya untuk consumer dan agregat yang sama (aturan 002), supaya efek tidak diterapkan tidak berurutan. Delivery lain (consumer lain, agregat lain) tetap jalan. Pemulihan: perbaiki penyebabnya, lalu set status kembali ke `pending` (alat pemulihan menyusul; sementara lewat SQL manual). |
| BR-CORE-PLATFORM-007 | Event dari sistem lain (warehouse ke cafe atau sebaliknya) tidak lewat eventbus ini; integrasi antar sistem memakai API atau webhook (ADR-0010). |

## 7. Audit (`platform/audit`)

### 7.1 Tabel `platform.audit_logs`

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | `UUID` PK | UUID v7 |
| `company_id` | `UUID` NOT NULL | |
| `outlet_id` | `UUID` NULL | |
| `actor_id` | `UUID` NULL | User pelaku; kosong untuk proses sistem (worker, command setup) |
| `approver_id` | `UUID` NULL | Supervisor atau approver (`contextutil.SupervisorID`) |
| `action` | `VARCHAR(150)` NOT NULL | Format `<modul>.<resource>.<aksi>`, sama dengan kode permission bila ada, misalnya `procurement.purchase_order.approve` |
| `entity_type` | `VARCHAR(100)` NOT NULL | Misalnya `procurement.purchase_order` |
| `entity_id` | `UUID` NOT NULL | |
| `before` | `JSONB` NULL | Nilai sebelum; kosong untuk pembuatan |
| `after` | `JSONB` NULL | Nilai sesudah; kosong untuk penghapusan |
| `reason` | `TEXT` NULL | Alasan yang diisi pengguna, bila ada |
| `request_id` | `VARCHAR(100)` NULL | `contextutil.RequestID`, untuk korelasi log |
| `created_at` | `TIMESTAMPTZ` NOT NULL DEFAULT `now()` | |

Index: `(company_id, entity_type, entity_id, created_at)` dan `(company_id, actor_id, created_at)`.

### 7.2 API

```go
package audit

type Entry struct {
    Action     string
    EntityType string
    EntityID   string
    Before     any // di-marshal ke JSON; nil = kosong
    After      any
    Reason     string
}

var ErrNoCompany = errors.New("audit: company scope missing from context")

type Recorder interface {
    // Record menulis audit dalam transaksi yang dibawa ctx (ikut batal bila rollback).
    // CompanyID, OutletID, ActorID, ApproverID, dan RequestID diambil dari ctx (pkg/contextutil),
    // tidak pernah dari input pemanggil. Tanpa company di ctx: ErrNoCompany.
    Record(ctx context.Context, e Entry) error
}

func NewRecorder(db *gorm.DB) Recorder
```

- Proses tanpa user (worker, command setup) memasang scope dengan `CompanyID` saja; `actor_id` tersimpan kosong.
- Field sensitif (password, token, PIN) tidak boleh masuk `Before`/`After`; pemanggil memetakan entitas ke struct audit tanpa field itu.

## 8. Nomor Dokumen (`platform/docnumber`)

### 8.1 Tabel `platform.doc_sequences`

| Kolom | Tipe | Keterangan |
|---|---|---|
| `company_id` | `UUID` NOT NULL | |
| `prefix` | `VARCHAR(20)` NOT NULL | Misalnya `PO`, `GR`, `SI` |
| `period` | `CHAR(4)` NOT NULL | `YYMM` di zona waktu bisnis |
| `last_value` | `BIGINT` NOT NULL | Nomor terakhir yang dipakai |
| `updated_at` | `TIMESTAMPTZ` NOT NULL | |

PK `(company_id, prefix, period)`.

### 8.2 API

```go
package docnumber

var ErrNoTransaction = errors.New("docnumber: next requires an active transaction")

type Generator interface {
    // Next mengambil nomor berikutnya untuk prefix pada periode waktu t (zona waktu bisnis),
    // dalam transaksi dokumen yang dibawa ctx. Hasil: "PO-2701-0003".
    Next(ctx context.Context, companyID, prefix string, t time.Time) (string, error)
}

func NewGenerator(db *gorm.DB, loc *time.Location) Generator

// Format membentuk nomor dari bagian-bagiannya: PREFIX-YYMM-NNNN.
// Lebih dari 9999 dokumen per periode tetap valid dan menjadi 5 digit atau lebih (PO-2701-10000).
func Format(prefix string, t time.Time, loc *time.Location, n int64) string
```

| ID | Aturan |
|---|---|
| BR-CORE-PLATFORM-010 | Counter diambil dengan satu pernyataan `INSERT ... ON CONFLICT (company_id, prefix, period) DO UPDATE SET last_value = doc_sequences.last_value + 1 RETURNING last_value` di dalam transaksi dokumen. Baris terkunci sampai transaksi selesai, sehingga nomor unik dan berurutan. |
| BR-CORE-PLATFORM-011 | Bila transaksi dokumen di-rollback, counter ikut kembali: tidak ada nomor yang terlompati. Dokumen yang sudah tersimpan lalu dibatalkan tetap memakai nomornya. |
| BR-CORE-PLATFORM-012 | Periode baru dimulai dari `0001`. Periode ditentukan dari `t` di zona `APP_TIMEZONE`, bukan UTC. |
| BR-CORE-PLATFORM-013 | Format default `PREFIX-YYMM-NNNN` sesuai usulan di PRD fitur. Akhiran revisi (`-R1`) dan format lain urusan modul pemakai, bukan generator. |

## 9. Helper Server dan Worker

### 9.1 `platform.App`

```go
package platform

type App struct {
    Config    config.Config
    Log       *zap.Logger
    DB        *gorm.DB
    Tx        trx.Manager
    Outbox    outbox.Publisher
    Audit     audit.Recorder
    DocNumber docnumber.Generator
    Services  *Services
    HTTP      *fiber.App   // health route dan middleware global sudah terpasang
    API       fiber.Router // group "/api/v1"; modul memasang route-nya di sini
}

// NewApp membangun App dari dependensi yang sudah dibuka. Middleware global yang dipasang:
// Recovery, request ID (contextutil.SetRequestID, header X-Request-ID), header security
// (X-Content-Type-Options: nosniff, X-Frame-Options: DENY,
// Content-Security-Policy: default-src 'none'; frame-ancestors 'none',
// Referrer-Policy: no-referrer, Cross-Origin-Resource-Policy: same-site), dan request logger.
// HSTS dan header untuk file SPA berada di web server atau Cloudflare (ADR hosting-adr).
// Bila HTTP_TRUSTED_PROXIES terisi, NewApp mengaktifkan TrustProxy + EnableIPValidation
// (header X-Forwarded-For hanya dipercaya dari proxy tersebut).
// Error handler Fiber memetakan error ke envelope pkg/response dengan pesan berbahasa Indonesia
// (404/405, 408, 413, 4xx generik, dan 5xx yang dicatat ke log bersama request_id).
func NewApp(cfg config.Config, log *zap.Logger, db *gorm.DB) *App

// Listen menjalankan HTTP server sampai ctx dibatalkan, lalu graceful shutdown
// dalam batas cfg.App.ShutdownTimeout.
func (a *App) Listen(ctx context.Context) error
```

- `GET /healthz`: selalu 200 selama proses hidup (liveness).
- `GET /readyz`: 200 bila `database.Ping` berhasil, 503 bila gagal (readiness).
- Kedua endpoint di luar `/api/v1`, tanpa auth, dan memakai envelope `pkg/response`.
- Middleware Auth, RBAC, scope, dan CORS dipasang oleh epic `org` lewat `app.HTTP.Use(...)` atau per group di `app.API`.

### 9.2 `platform.Worker`

```go
package platform

type Worker struct {
    Config   config.Config
    Log      *zap.Logger
    DB       *gorm.DB
    Tx       trx.Manager
    Bus      *eventbus.Bus
    Services *Services
}

func NewWorker(cfg config.Config, log *zap.Logger, db *gorm.DB) *Worker

// Run menjalankan Bus.Run sampai ctx dibatalkan, lalu menunggu pekerjaan yang sedang berjalan
// selesai dalam batas cfg.App.ShutdownTimeout.
func (w *Worker) Run(ctx context.Context) error
```

### 9.3 Registrasi modul

Setiap modul menyediakan (rule `go-architecture.md` bagian 1):

```go
func Register(app *platform.App) error           // repository, usecase, handler, route
func RegisterConsumers(w *platform.Worker) error // w.Bus.Subscribe(...)
```

`org` menerima opsi per sistem (`org.Register(app, opts org.Options)`), dan modul saling menyediakan query interface lewat registry `app.Services`/`w.Services` (`platform.Provide`, `platform.Resolve`). Detail: [`modules/org-contract.md`](./modules/org-contract.md) bagian 9 dan 10.

## 10. Kerangka Aplikasi Sistem

Struktur `apps/warehouse-api` (dan nanti `apps/cafe-api`, sama bentuknya):

| File | Isi |
|---|---|
| `go.mod` | Module `github.com/bagusyanuar/seduhan-jodi/apps/warehouse-api`, terdaftar di `go.work`. Memuat `require github.com/bagusyanuar/seduhan-jodi/packages/go-core v0.0.0` dan `replace github.com/bagusyanuar/seduhan-jodi/packages/go-core => ../../packages/go-core`, sehingga `go build` dan `go mod tidy` di folder aplikasi tidak pernah mengambil go-core dari jaringan dan tetap jalan tanpa `go.work` (misalnya di Docker build). `go.work` tetap di-commit (ADR-0012) |
| `cmd/api/main.go` | `config.Load`, `logger.New`, `database.Open`, `platform.NewApp`, `bootstrap.Register(app)`, `app.Listen` dengan `signal.NotifyContext` (SIGINT, SIGTERM) |
| `cmd/worker/main.go` | Sama, dengan `platform.NewWorker`, `bootstrap.RegisterConsumers(w)`, `w.Run` |
| `cmd/migrate/main.go` | `migrate.New(sqlDB, bootstrap.Migrations(), log)`, subcommand `up`, `status`, `down`, `force` |
| `internal/config/` | Konfigurasi khusus sistem di atas `config.Config` (kosong di fase 0 bila belum ada) |
| `internal/bootstrap/modules.go` | `Register`, `RegisterConsumers`, dan `Migrations()` yang mendaftar modul berurutan; di fase 0 hanya `migrations.Module("platform")` |

Aplikasi sistem tidak berisi logika bisnis, repository, atau handler (ADR-0012).

## 11. Test

- Unit test memakai `testify` (sudah ada di `go.mod`).
- Test yang butuh PostgreSQL membaca `TEST_DATABASE_URL` dan memanggil `t.Skip` bila kosong. Di CI, variabel ini diisi dari service PostgreSQL GitHub Actions (#31). Di lokal, database disiapkan sendiri oleh developer; agent tidak menjalankan Docker.
- Setiap test integrasi membuat schema sementara atau membersihkan tabel yang dipakainya, supaya bisa jalan berulang dan paralel antar paket.

## 12. Pemetaan ke Task

| Bagian | Task |
|---|---|
| 3 Konfigurasi | #30 |
| 4 Database dan migration, schema `platform` | #31 |
| 5 Outbox (tabel, Publisher) | #32 |
| 7 Audit | #33 |
| 8 Nomor dokumen | #34 |
| 9.1 Helper server (`platform.App`) | #35 |
| 6 & 9.2 Eventbus (relay, dispatcher, delivery, processed_events) dan `platform.Worker` | #36 |
| 10 Kerangka `warehouse-api` | #37 |

## 13. Pertanyaan Terbuka

| ID | Pertanyaan | Usulan sementara |
|---|---|---|
| PLT1 | Berapa lama baris outbox dan delivery `done` disimpan? | Disimpan dulu; job pembersihan (misalnya lebih dari 30 hari) dibuat saat volume mulai terasa |
| PLT2 | Alat pemulihan delivery `dead` | SQL manual dulu; command `cmd/migrate`-style atau endpoint admin menyusul |
| PLT3 | Partisi `audit_logs` per bulan (ADR-0008, tabel bervolume tinggi) | Belum; dirancang ulang bila volume audit besar |
