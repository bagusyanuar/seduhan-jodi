# Kontrak Teknis Modul `inventory`: Barang dan Satuan

| | |
|---|---|
| **Modul** | `packages/go-core/modules/inventory` |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik** | Bersama (ADR-0011): ditulis developer sistem warehouse, direview developer sistem cafe |
| **Terakhir diperbarui** | 2027-01-02 |
| **Dokumen terkait** | [Spek modul `inventory`](./inventory.md) (perilaku bisnis), [PRD Barang dan satuan](../../prd/warehouse/inventory/features/item/prd.md), [rancangan layar](../web-inventory.md), [`api-spec/modules/inventory/`](../../../api-spec/modules/inventory/), [kontrak `org`](./org-contract.md), [kontrak platform](../platform.md), epic #233 |

## Daftar Isi

Dokumen ini panjang. Baca per bagian: `grep -n '^##' <file>`, lalu baca rentang baris yang dibutuhkan.

- [1. Tujuan dan cakupan](#1-tujuan-dan-cakupan)
- [2. Keputusan ringkas](#2-keputusan-ringkas)
- [3. Struktur paket](#3-struktur-paket)
- [4. Registrasi dan konfigurasi](#4-registrasi-dan-konfigurasi)
- [5. Data (schema `inventory`)](#5-data-schema-inventory)
- [6. Permission dan role bawaan](#6-permission-dan-role-bawaan)
- [7. Interface publik](#7-interface-publik)
- [8. Aturan per operasi](#8-aturan-per-operasi)
- [9. Konkurensi](#9-konkurensi)
- [10. API dan kode error](#10-api-dan-kode-error)
- [11. Audit dan event](#11-audit-dan-event)
- [12. Pemetaan ke task](#12-pemetaan-ke-task)
- [13. Test wajib](#13-test-wajib)

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2027-01-02 | Developer warehouse | Draft awal (issue #234) |

---

## 1. Tujuan dan cakupan

Kontrak ini menetapkan cara fitur `WRH-INV-ITM` dibangun: tabel, signature Go, endpoint, dan pembagian per task. Task #235 sampai #248 dibangun dari dokumen ini tanpa keputusan desain baru. Hal yang tidak tercakup ditanyakan, bukan diputuskan saat coding.

Aturan bisnis ada di [spek modul](./inventory.md) bagian 2 (`BR-CORE-INVENTORY-NNN`). Bentuk request dan response ada di `api-spec/modules/inventory/`. Impor, ekspor, dan riwayat perubahan (story 013 sampai 015) dirancang saat diterbitkan; stok, opname, dan penyesuaian dirancang bersama fitur masing-masing.

## 2. Keputusan ringkas

| # | Keputusan |
|---|---|
| K1 | `inventory` mendeklarasikan interface pemeriksa pemakaian dan registry-nya di `domain`. Modul yang dokumennya memakai barang atau satuan mendaftarkan pemeriksa. Tanpa pemeriksa, jawabannya "tidak dipakai". Data lintas modul tidak pernah ditulis secara sinkron. Balapan kecil antara dokumen baru dan penonaktifan diterima, ditangani di task purchase order |
| K2 | Stok minimum punya endpoint dan aksi UI sendiri, dijaga `inventory.min_stock.manage` |
| K3 | "Boleh desimal" pada satuan yang dipakai barang boleh berubah dari tidak ke ya, tidak pernah dari ya ke tidak (BR-CORE-INVENTORY-060) |
| K4 | Ekspor barang dijaga `inventory.item.view` |
| K5 | Mengelola barang dan kategori hanya diberikan ke Owner dan Admin; role lain lewat role custom |
| K6 | Implementation plan merujuk kontrak ini, tidak menyalinnya |
| K7 | Barang dihapus secara **soft delete**. Dokumen yang lolos lewat balapan K1 tetap bisa membaca barangnya |
| K8 | Satuan dasar juga disimpan sebagai baris `item_uoms` berfaktor 1, sehingga konversi, barcode, dan lookup memakai satu sumber |
| K9 | Semua tulisan yang menyangkut satu barang mengunci baris barang. `version` barang naik pada perubahan data barang dan satuannya, tidak pada stok minimum dan barcode |
| K10 | Satuan awal diisi oleh perintah setup (bukan migration), karena company belum ada saat migration berjalan |

## 3. Struktur paket

```text
packages/go-core/
├── modules/inventory/
│   ├── domain/
│   │   ├── uom.go  item_category.go  item.go  item_uom.go  item_barcode.go  item_setting.go
│   │   ├── usage.go       # UsageChecker, UsageRegistry (bagian 7.1)
│   │   ├── stock.go       # StockChecker (bagian 7.2)
│   │   ├── queries.go     # ItemReader (bagian 7.3)
│   │   ├── errors.go
│   ├── usecase/
│   │   ├── uom/  category/  item/  itemuom/  minstock/  barcode/
│   ├── infrastructure/    # model GORM dan repository
│   ├── delivery/
│   │   ├── routes.go      # memanggil register<Fitur>Routes, satu baris per fitur
│   │   └── <fitur>_routes.go  <fitur>_handler.go  <fitur>_dto.go
│   ├── seed.go            # SeedDefaults (bagian 4)
│   └── module.go          # Options, Register, RegisterConsumers
└── migrations/inventory/
```

Aturan lapisan dan batas modul: rule `go-architecture.md`. `inventory` hanya meng-import `modules/org/domain`.

## 4. Registrasi dan konfigurasi

```go
package inventory

type DefaultUom struct {
    Code, Name    string
    AllowsDecimal bool
}

type Options struct {
    ItemTypes   []string     // tipe barang yang diizinkan sistem ini (BR-CORE-INVENTORY-002), minimal satu
    DefaultUoms []DefaultUom // satuan awal, diisi SeedDefaults
}

func Register(app *platform.App, opts Options) error
func RegisterConsumers(w *platform.Worker) error

// SeedDefaults menambahkan opts.DefaultUoms yang kodenya belum ada di company, dalam satu
// transaksi. Idempoten; satuan yang sudah ada (termasuk nonaktif) tidak diubah.
func SeedDefaults(ctx context.Context, db *gorm.DB, companyID string, opts Options) error
```

`Register` berjalan setelah `org.Register`, lalu:

1. Resolve `*middleware.Guard` dan `orgdomain.LocationReader` dari `app.Services`.
2. `Provide` `*domain.UsageRegistry` dan `domain.ItemReader`.
3. Pasang route.

`RegisterConsumers` hanya `Provide` `domain.ItemReader` ke `w.Services`.

**Warehouse** (`apps/warehouse-api/internal/bootstrap`):

- `InventoryOptions()`: `ItemTypes = {"merchandise"}` (BR-WRH-INV-ITM-001), `DefaultUoms` sesuai BR-WRH-INV-ITM-003.
- `Register` memanggil `inventory.Register` setelah `org`; `Migrations()` menambah `migrations.Module("inventory")` setelah `org`.
- `cmd/setup` memanggil `inventory.SeedDefaults` setelah `org.RunSetup` berhasil, dan juga pada `--reconcile` (untuk instalasi yang sudah ada, dan sebagai cara mengulang bila seed gagal). Pada `--reconcile`, company ID diambil dari `orgdomain.CompanyReader.Default`; karena aplikasi tidak boleh meng-import `org/infrastructure`, task #237 menambahkan fungsi `org.DefaultCompanyID(ctx, db) (string, error)` di `modules/org/setup.go`.

Rule `go-architecture.md` bagian 1 menyebut hanya `org` yang menerima opsi; task #235 memperbarui kalimat itu untuk mencakup `inventory`.

## 5. Data (schema `inventory`)

Semua `id` UUID v7 dari aplikasi, waktu `TIMESTAMPTZ`, status `VARCHAR(50)` dengan `CHECK (status IN ('active','inactive'))` default `'active'`. Semua tabel punya `company_id UUID NOT NULL` (FK `org.companies`). "Kolom audit" = `created_at`, `updated_at` (NOT NULL), `created_by`, `updated_by` (UUID NULL, kosong untuk seed).

### 5.1 `inventory.uoms`

`id`, `company_id`, `code VARCHAR(20)` NOT NULL (`CHECK (code ~ '^[a-z0-9][a-z0-9._-]{0,19}$')`), `name VARCHAR(50)` NOT NULL, `allows_decimal BOOLEAN` NOT NULL DEFAULT false, `status`, `version INT` NOT NULL DEFAULT 1, kolom audit.

Index: `UNIQUE (company_id, code)`. Satuan tidak pernah dihapus.

### 5.2 `inventory.item_categories`

`id`, `company_id`, `name VARCHAR(100)` NOT NULL (sudah di-trim), `status`, `version`, kolom audit.

Index: unique `(company_id, lower(name))`. Kategori tidak pernah dihapus.

### 5.3 `inventory.items`

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | `UUID` PK | |
| `company_id` | `UUID` NOT NULL | |
| `code` | `VARCHAR(50)` NOT NULL | Di-trim, huruf disimpan seperti diketik |
| `name` | `VARCHAR(150)` NOT NULL | Boleh sama dengan barang lain |
| `item_type` | `VARCHAR(50)` NOT NULL | `CHECK` salah satu `raw`, `semi_finished`, `merchandise`, `supply` |
| `category_id` | `UUID` NULL FK `item_categories` | |
| `base_uom_id` | `UUID` NOT NULL FK `uoms` | |
| `default_purchase_uom_id`, `default_sales_uom_id` | `UUID` NULL FK `uoms` | Harus satuan aktif barang itu |
| `track_expiry` | `BOOLEAN` NOT NULL DEFAULT false | |
| `description` | `TEXT` NULL | Maksimal 1.000 karakter |
| `status`, `version`, kolom audit | | |
| `deleted_at` | `TIMESTAMPTZ` NULL | K7 |

Index: unique `(company_id, lower(code)) WHERE deleted_at IS NULL`; `(company_id, status, name) WHERE deleted_at IS NULL`; `(company_id, category_id)`; `(base_uom_id)`.

### 5.4 `inventory.item_uoms`

`id`, `company_id`, `item_id` FK `items`, `uom_id` FK `uoms`, `conversion_factor NUMERIC(14,4)` NOT NULL `CHECK (> 0)`, `is_base BOOLEAN` NOT NULL DEFAULT false, `status`, kolom audit.

Constraint: `UNIQUE (item_id, uom_id)`; unique `(item_id) WHERE is_base`; `CHECK (NOT is_base OR (conversion_factor = 1 AND status = 'active'))`. Index `(uom_id)`.

### 5.5 `inventory.item_barcodes`

`id`, `company_id`, `item_id`, `item_uom_id` FK `item_uoms`, `code VARCHAR(100)` NOT NULL (di-trim, peka huruf besar-kecil, tanpa validasi format), `created_at`, `created_by`.

Index: `UNIQUE (company_id, code)`, `(item_id)`. Dihapus permanen, termasuk saat barangnya dihapus.

### 5.6 `inventory.item_location_settings`

`item_id` FK `items`, `location_id` FK `org.locations`, `company_id`, `outlet_id UUID` NULL (dipakai sistem cafe, rule `multi-outlet.md`), `min_stock NUMERIC(14,4)` NOT NULL `CHECK (>= 0)`, kolom audit. PK `(item_id, location_id)`, index `(location_id, item_id)`.

Tidak ada baris = tanpa peringatan. Mengosongkan stok minimum menghapus baris.

### 5.7 Migration

| File (`migrations/inventory/`) | Isi | Task |
|---|---|---|
| `<ts>_create_inventory_schema` | `CREATE SCHEMA IF NOT EXISTS inventory` | #235 |
| `<ts>_create_uoms_categories` | 5.1, 5.2 | #237 |
| `<ts>_seed_inventory_permissions` | Bagian 6 | #237 |
| `<ts>_create_items` | 5.3, 5.4 | #240 |
| `<ts>_create_item_settings_barcodes` | 5.5, 5.6 | #246 |

## 6. Permission dan role bawaan

| Kode | Kelompok | Label | Admin | Purchasing | Staf gudang, Admin penjualan, Finance |
|---|---|---|---|---|---|
| `inventory.item.view` | Inventory: Barang | Lihat barang | ✅ | ✅ | ✅ |
| `inventory.item.manage` | Inventory: Barang | Kelola barang | ✅ | ❌ | ❌ |
| `inventory.min_stock.manage` | Inventory: Barang | Atur stok minimum | ✅ | ✅ | ❌ |
| `inventory.item_category.manage` | Inventory: Referensi | Kelola kategori barang | ✅ | ❌ | ❌ |
| `inventory.uom.manage` | Inventory: Referensi | Kelola daftar satuan | ✅ | ❌ | ❌ |

- Owner memegang semua permission secara implisit. Tidak ada yang `owner_only_grant`.
- Seed mengikuti pola kontrak `org` bagian 5.10 (`org.permissions`, `org.builtin_role_permissions`, dan `org.role_permissions` untuk role yang sudah ada). `.down.sql` menghapusnya.
- `inventory.item.import` dan permission stok di-seed oleh task fiturnya.

## 7. Interface publik

Semua di `modules/inventory/domain`.

### 7.1 Pemeriksa pemakaian (K1)

```go
// UsageChecker diimplementasikan modul yang dokumennya memakai barang.
type UsageChecker interface {
    ItemUsed(ctx context.Context, companyID, itemID string) (bool, error)
    // UsedItemUoms mengembalikan uom_id barang itu yang dipakai dokumen.
    UsedItemUoms(ctx context.Context, companyID, itemID string) ([]string, error)
}

// UsageRegistry aman untuk konkuren. Tanpa checker: tidak dipakai.
type UsageRegistry struct{ /* privat */ }

func NewUsageRegistry() *UsageRegistry
func (r *UsageRegistry) Register(c UsageChecker)
func (r *UsageRegistry) ItemUsed(ctx context.Context, companyID, itemID string) (bool, error)          // true bila salah satu checker true
func (r *UsageRegistry) UsedItemUoms(ctx context.Context, companyID, itemID string) (map[string]bool, error) // gabungan
```

Error dari satu checker menggagalkan operasi (tidak dianggap "tidak dipakai"). Modul lain mendaftar di `Register`-nya lewat `platform.Resolve[*inventorydomain.UsageRegistry]`. Fitur `OPN` dan `ADJ` di modul ini juga mendaftar.

### 7.2 Pemeriksa stok

```go
type LocationQuantity struct {
    LocationID string
    Quantity   quantity.Quantity // satuan dasar
}

type StockChecker interface {
    NonZeroBalances(ctx context.Context, companyID, itemID string) ([]LocationQuantity, error)
    HasMovement(ctx context.Context, companyID, itemID string) (bool, error)
}
```

Sampai `STK` ada, #240 memakai implementasi kosong (`domain.NoStock{}`). Barang dianggap **sudah dipakai** bila `UsageRegistry.ItemUsed` atau `StockChecker.HasMovement` benar.

### 7.3 `ItemReader`

```go
type ItemUomSummary struct {
    UomID, Code, Name           string
    AllowsDecimal, IsBase, Active bool
    Factor                      quantity.Quantity
}

type ItemSummary struct {
    ID, CompanyID, Code, Name, ItemType string
    Active, Deleted, TrackExpiry        bool
    BaseUomID                           string
    DefaultPurchaseUomID, DefaultSalesUomID string // "" bila kosong
    Uoms                                []ItemUomSummary
}

type ItemReader interface {
    // GetByIDs memuat barang beserta satuannya, termasuk yang nonaktif dan terhapus
    // (dokumen lama tetap terbaca). Filter company_id, tanpa N+1.
    GetByIDs(ctx context.Context, companyID string, ids []string) ([]ItemSummary, error)
}
```

Helper domain yang dipakai semua dokumen:

```go
// ToBase = qty × factor, dibulatkan 4 desimal half up (BR-CORE-INVENTORY-011).
func ToBase(qty, factor quantity.Quantity) quantity.Quantity
// CheckWhole menolak pecahan bila allowsDecimal false (BR-CORE-INVENTORY-012): ErrDecimalNotAllowed.
func CheckWhole(qty quantity.Quantity, allowsDecimal bool) error
```

## 8. Aturan per operasi

Semua query difilter `company_id` dari sesi. ID milik company lain atau barang terhapus: 404 `NOT_FOUND` (lewat `GET /items/{id}` dan semua sub-resource-nya).

### 8.1 Satuan dan kategori

- Buat: kode satuan di-trim dan di-huruf-kecilkan; kode tidak bisa diubah. Nama kategori di-trim.
- `allows_decimal` dari ya ke tidak: ditolak `UOM_DECIMAL_LOCKED` bila satuan ada di `item_uoms` barang yang belum terhapus (aktif atau nonaktif).
- Nonaktifkan satuan: ditolak `UOM_IN_USE` bila ada barang **aktif dan belum terhapus** dengan baris `item_uoms` **aktif** untuk satuan itu.
- Nonaktifkan kategori: ditolak `CATEGORY_IN_USE` bila ada barang aktif dan belum terhapus memakainya.
- Di #237 tabel barang belum ada, jadi tiga pemeriksaan di atas ditambahkan #240.

### 8.2 Barang

| Operasi | Aturan |
|---|---|
| Buat | Satu transaksi: baris `items` dan baris `item_uoms` dasar. `item_type` kosong diisi tipe tunggal dari `Options.ItemTypes`; bila tipe yang diizinkan lebih dari satu maka wajib. Kategori dan satuan harus ada dan aktif (422 per field). `uoms` dan satuan bawaan (bagian 8.3) diterima di request yang sama |
| Kode ganda | 409 `ITEM_CODE_TAKEN`, `details = {"item_id": "..."}`, termasuk terhadap barang nonaktif. Barang terhapus tidak dihitung |
| Ubah | Mengganti semua field item. `item_type` tidak bisa diubah setelah barang dibuat. Kategori atau satuan dasar yang **baru** dipilih harus aktif; nilai lama yang tidak diubah diterima |
| Ubah satuan dasar | Hanya bila `locks.base_uom_reason` kosong, selain itu 409 `BASE_UOM_LOCKED` dengan `details.reason`. Alasan diperiksa berurutan: `used` (bagian 7.2), `has_extra_uoms` (ada baris `item_uoms` selain baris dasar, termasuk yang nonaktif), `has_min_stock`, `has_barcodes`. Bila boleh: baris dasar di `item_uoms` diganti `uom_id`-nya, dan satuan bawaan yang menunjuk satuan dasar lama dikosongkan |
| Ubah `track_expiry` | Ditolak `ITEM_HAS_STOCK` bila `NonZeroBalances` tidak kosong, `details = {"balances": [{"location_id","quantity"}]}` |
| Nonaktifkan | Ditolak `ITEM_HAS_STOCK` seperti di atas |
| Aktifkan kembali | Kategori dan semua satuan aktif barang itu harus aktif, selain itu `ITEM_REFERENCE_INACTIVE` |
| Hapus | Ditolak `ITEM_USED` bila sudah dipakai. Soft delete barang; hapus permanen barcode dan stok minimumnya dalam transaksi yang sama (bagian ini dikerjakan #246, karena tabelnya baru ada di sana) |

Daftar (`GET /items`): `search` mencocokkan sebagian kode dan nama (`ILIKE`), ditambah barcode persis sejak #246 (semua barcode, termasuk milik satuan nonaktif). `name` mencocokkan nama persis tanpa beda huruf besar-kecil. `sort_by` lewat allowlist `code`, `name`, `created_at`. Barang terhapus tidak pernah tampil. Kategori, satuan, dan konversi dimuat dengan query batch, tanpa N+1.

`deletable` dan `used` di detail dihitung dari bagian 7.1 dan 7.2.

### 8.3 Satuan tambahan dan satuan bawaan

- Faktor: string desimal, lebih dari 0, paling banyak 4 desimal, maksimal 10 digit bulat. Tidak valid: 422 pada `conversion_factor`.
- Tambah satuan yang sudah ada di barang itu (aktif atau nonaktif): `ITEM_UOM_DUPLICATE`.
- Ubah faktor atau hapus satuan yang dipakai: `ITEM_UOM_LOCKED`. Menonaktifkannya tetap boleh (BR-CORE-INVENTORY-014).
- Nonaktifkan atau hapus satuan bawaan: `ITEM_UOM_IS_DEFAULT`.
- Hapus satuan yang punya barcode: `ITEM_UOM_HAS_BARCODES` (diperiksa #246).
- Baris dasar tidak bisa diubah, dinonaktifkan, atau dihapus: `BASE_ITEM_UOM`.
- Satuan bawaan harus satuan aktif barang itu (422); `null` mengosongkan.
- Aktifkan satuan barang: satuan company harus aktif, selain itu `ITEM_REFERENCE_INACTIVE`.
- `uoms` pada `POST /items`: `uom_id` yang sama dengan `base_uom_id` atau muncul dua kali ditolak 422 pada `uoms.<i>.uom_id`. Satuan bawaan harus `base_uom_id` atau salah satu `uom_id` di request, selain itu 422 pada `default_purchase_uom_id` atau `default_sales_uom_id`.

### 8.4 Stok minimum

- `uom_id` wajib bila `quantity` terisi (422 pada `uom_id`), boleh kosong saat mengosongkan.
- `quantity` dalam `uom_id` (satuan aktif barang). Periksa `CheckWhole` terhadap satuan itu, konversi dengan `ToBase`, lalu `CheckWhole` lagi terhadap satuan dasar. Hasil harus muat di `NUMERIC(14,4)`. Pelanggaran: 422 pada `quantity`.
- `location_id` harus lokasi aktif milik company (`LocationReader.Get`), selain itu 422. Sistem cafe nanti menambah pemeriksaan akses outlet di sini.
- `quantity` `null` menghapus baris.

### 8.5 Barcode

- Kode yang sudah dipakai: 409 `BARCODE_TAKEN`, `details = {"item_id","item_name"}` (termasuk barcode milik barang nonaktif).
- Hanya untuk satuan aktif barang itu. Menonaktifkan satuan tidak menghapus barcodenya.

### 8.6 Lookup barang

`GET /items/lookup` untuk semua user yang login: hanya barang aktif dan belum terhapus, hanya satuan aktif, tanpa harga atau data audit (NFR-CORE-INVENTORY-004). Pencarian kode dan nama sebagian, barcode persis; hanya barcode milik satuan aktif yang cocok.

## 9. Konkurensi

| ID | Aturan |
|---|---|
| INV-C-01 | Setiap tulisan pada satu barang (termasuk satuan, stok minimum, barcode) diawali `SELECT ... FOR UPDATE` pada baris barang, lalu pemeriksaan aturan di dalam transaksi yang sama |
| INV-C-02 | Memakai satuan atau kategori (buat atau ubah barang, tambah atau aktifkan satuan barang, aktifkan barang) mengunci barisnya `FOR SHARE` dan memeriksa statusnya; menonaktifkan atau mengubah `allows_decimal` mengunci `FOR UPDATE`. Satuan dikunci berurutan menurut `id` |
| INV-C-03 | `PUT` satuan, kategori, barang, faktor, dan satuan bawaan membawa `version`; tidak cocok: 409 `CONFLICT_STALE`. Untuk faktor dan satuan bawaan, `version` adalah milik barang |
| INV-C-04 | `version` barang naik pada ubah, nonaktifkan, aktifkan, dan semua tulisan satuan barang. Tidak naik pada stok minimum dan barcode, supaya purchasing tidak membuat form admin basi |
| INV-C-05 | Pelanggaran unique constraint dipetakan lewat nama constraint ke `*_TAKEN` atau `ITEM_UOM_DUPLICATE`, tidak pernah 500 |

## 10. API dan kode error

Base path `/api/v1`, envelope dan pagination mengikuti `api-spec/common.yaml`. Route statis (`/items/lookup`) didaftarkan sebelum `/items/{id}`.

| Method dan path | Permission | Spec | Task BE |
|---|---|---|---|
| `GET /uoms` | `inventory.item.view` | `uoms.yaml` | #237 |
| `POST /uoms`, `PUT /uoms/{id}`, `POST /uoms/{id}/deactivate`, `/activate` | `inventory.uom.manage` | `uoms.yaml` | #237 |
| `GET /uoms/lookup` | login | `uoms.yaml` | #237 |
| `GET /item-categories` | `inventory.item.view` | `item-categories.yaml` | #237 |
| `POST`, `PUT`, `deactivate`, `activate` kategori | `inventory.item_category.manage` | `item-categories.yaml` | #237 |
| `GET /item-categories/lookup` | login | `item-categories.yaml` | #237 |
| `GET /items`, `GET /items/{id}` | `inventory.item.view` | `items.yaml` | #240 |
| `POST /items`, `PUT`, `DELETE`, `deactivate`, `activate` | `inventory.item.manage` | `items.yaml` | #240 |
| `POST /items/{id}/uoms`, `PUT`, `DELETE`, `deactivate`, `activate`, `PUT /items/{id}/default-uoms` | `inventory.item.manage` | `item-uoms.yaml` | #243 |
| `PUT /items/{id}/min-stock` | `inventory.min_stock.manage` | `item-min-stock.yaml` | #246 |
| `POST /items/{id}/barcodes`, `DELETE /items/{id}/barcodes/{barcode_id}` | `inventory.item.manage` | `item-barcodes.yaml` | #246 |
| `GET /items/lookup` | login | `items.yaml` | #246 |

Semua tulisan sub-resource barang mengembalikan `ItemDetail` terbaru.

**Sebelum task-nya selesai:** #240 mengirim `barcodes` dan `min_stocks` sebagai array kosong dan `uoms` hanya berisi baris dasar. Field `uoms` dan satuan bawaan pada `POST /items` ditangani #243.

| Kode error | Status |
|---|---|
| `VALIDATION_ERROR` | 422 |
| `NOT_FOUND` | 404 |
| `CONFLICT_STALE`, `UOM_CODE_TAKEN`, `CATEGORY_NAME_TAKEN`, `ITEM_CODE_TAKEN`, `BARCODE_TAKEN`, `ITEM_UOM_DUPLICATE` | 409 |
| `UOM_IN_USE`, `UOM_DECIMAL_LOCKED`, `CATEGORY_IN_USE` | 409 |
| `BASE_UOM_LOCKED`, `ITEM_HAS_STOCK`, `ITEM_USED`, `ITEM_REFERENCE_INACTIVE` | 409 |
| `ITEM_UOM_LOCKED`, `ITEM_UOM_IS_DEFAULT`, `ITEM_UOM_HAS_BARCODES`, `BASE_ITEM_UOM` | 409 |

Pesan error berbahasa Indonesia, misalnya "Kode barang sudah terdaftar".

## 11. Audit dan event

Tidak ada event. Semua tulisan lewat `platform/audit.Recorder` dalam transaksi yang sama. Perubahan sub-resource barang memakai `entity_type = inventory.item` dan `entity_id` = ID barang, supaya riwayat barang (story 015) cukup satu filter.

| `action` | `entity_type` |
|---|---|
| `inventory.uom.create`, `.update`, `.deactivate`, `.activate` | `inventory.uom` |
| `inventory.item_category.create`, `.update`, `.deactivate`, `.activate` | `inventory.item_category` |
| `inventory.item.create`, `.update`, `.deactivate`, `.activate`, `.delete` | `inventory.item` |
| `inventory.item_uom.create`, `.update`, `.delete`, `.deactivate`, `.activate`, `inventory.item.default_uoms` | `inventory.item` |
| `inventory.min_stock.update`, `inventory.item.barcode_add`, `.barcode_remove` | `inventory.item` |

`Before` dan `After` memuat field yang berubah, termasuk kode satuan dan faktor. `SeedDefaults` tidak menulis audit.

## 12. Pemetaan ke task

Path Go relatif `packages/go-core/`.

| Task | Bagian | Isi dan file utama |
|---|---|---|
| #235 kerangka | 3, 4, 7, 5.7 | `modules/inventory/{module.go,domain/}` (interface bagian 7, `UsageRegistry`, `NoStock`, helper), `delivery/routes.go` kosong, migration schema, bootstrap warehouse, rule `go-architecture.md` |
| #236 menu | [rancangan layar](../web-inventory.md) bagian 3 | Navigasi, kartu Pengaturan, halaman penampung |
| #237 BE satuan, kategori | 5.1, 5.2, 6, 8.1, 9, 10, 11 | Tabel, permission, endpoint, `SeedDefaults`, `cmd/setup`, `org.DefaultCompanyID` |
| #238 FE satuan, kategori | layar bagian 5 | `features/uom`, `features/item-category` |
| #239, #242, #245, #248 integrasi | layar bagian 9 | Pindah mock ke API asli |
| #240 BE barang | 5.3, 5.4, 7, 8.1, 8.2, 9, 11 | Termasuk pemeriksaan "masih dipakai" untuk satuan dan kategori |
| #241 FE barang | layar bagian 6 | `features/item` |
| #243 BE satuan barang | 8.3, 9, 11 | Termasuk `uoms` pada `POST /items` |
| #244 FE satuan barang | layar bagian 7 | `features/item-uom` |
| #246 BE stok minimum, barcode, lookup | 5.5, 5.6, 8.4 sampai 8.6, 11 | Termasuk pencarian barcode di daftar, alasan kunci `has_min_stock`, `has_barcodes`, penolakan `ITEM_UOM_HAS_BARCODES`, dan penghapusan barcode serta stok minimum di `DELETE /items/{id}` (bagian 8.2) |
| #247 FE stok minimum, barcode | layar bagian 8 | `features/item-min-stock`, `features/item-barcode` |

## 13. Test wajib

Mengikuti `platform.md` bagian 11 dan kontrak `org` bagian 17: unit test usecase dengan repository mock, nama test menyebut ID aturan, test integrasi membaca `TEST_DATABASE_URL`.

- Pemeriksa pemakaian dan stok palsu: satuan dasar terkunci, faktor terkunci, hapus ditolak, nonaktifkan ditolak karena stok.
- Error dari checker menggagalkan operasi.
- Kode `KPI-001` dan ` kpi-001 ` dianggap sama; kode barang terhapus bisa dipakai lagi.
- Transaksi paralel: nonaktifkan satuan dan buat barang yang memakainya (INV-C-02); dua ubah barang dengan `version` sama (satu `CONFLICT_STALE`).
- Konversi: contoh BR-CORE-INVENTORY-011 dan 012, termasuk 2,5 `ktn` ditolak.
- `SeedDefaults` dua kali tidak menggandakan satuan.
- Data company lain tidak terbaca lewat ID.
- Barang terhapus tidak membuat satuan atau kategori dianggap masih dipakai.
- Setelah barang berbarcode dihapus, barcodenya bisa dipakai barang lain dan baris stok minimumnya hilang (#246).
