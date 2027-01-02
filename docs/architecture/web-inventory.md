# Rancangan Layar Inventory Warehouse: Barang dan Satuan

| | |
|---|---|
| **Kode ID** | `WRH-INV-ITM` |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Terakhir diperbarui** | 2027-01-02 |
| **Dokumen terkait** | [User stories](../prd/warehouse/inventory/features/item/user-stories.md), [kontrak `inventory`](./modules/inventory-contract.md), [rancangan layar Office](./web-office.md), [`web-foundation.md`](./web-foundation.md), `api-spec/modules/inventory/`, epic #233 |

## Daftar Isi

1. [Tujuan](#1-tujuan)
2. [Keputusan ringkas](#2-keputusan-ringkas)
3. [Route, menu, dan halaman](#3-route-menu-dan-halaman)
4. [Aturan semua layar](#4-aturan-semua-layar)
5. [Satuan dan kategori](#5-satuan-dan-kategori)
6. [Barang](#6-barang)
7. [Satuan tambahan](#7-satuan-tambahan)
8. [Stok minimum dan barcode](#8-stok-minimum-dan-barcode)
9. [Fitur, mock, dan test](#9-fitur-mock-dan-test)

## 1. Tujuan

Menetapkan halaman, state, dan keputusan bersama layar barang di `apps/warehouse`, supaya task #236 sampai #248 tidak memutuskan desain lagi. Aturan bisnis ada di PRD dan user story; bentuk API di `api-spec/`.

## 2. Keputusan ringkas

| # | Keputusan | Alasan |
|---|---|---|
| WI-1 | Tambah barang di halaman `/items/new`; ubah langsung di halaman detail `/items/[id]` yang berisi beberapa `Card` dengan tombol simpan masing-masing | Form panjang, dan stok minimum punya permission sendiri (K2) |
| WI-2 | Satuan dan kategori diubah lewat `Dialog` | Form pendek, sama dengan WO-4 |
| WI-3 | Satu slice = satu folder fitur dan satu entri `MOCK_FLAGS` | Task paralel tidak menulis file yang sama, dan integrasi bisa per slice |
| WI-4 | Stok minimum dan barcode diisi setelah barang tersimpan | Endpoint terpisah (K2) |

## 3. Route, menu, dan halaman

| Route | Halaman | Permission | Task |
|---|---|---|---|
| `/items` | Daftar barang | `inventory.item.view` | #241 |
| `/items/new` | Tambah barang | `inventory.item.manage` | #241 |
| `/items/[id]` | Detail dan ubah barang | `inventory.item.view` | #241, #244, #247 |
| `/settings/units` | Daftar satuan | `inventory.uom.manage` | #238 |
| `/settings/item-categories` | Daftar kategori | `inventory.item_category.manage` | #238 |

Halaman satuan dan kategori membaca data lewat endpoint yang butuh `inventory.item.view`, sehingga role custom yang diberi permission kelola juga perlu permission lihat.

#236 mengerjakan seluruh perubahan navigasi di `lib/shared/infrastructure/nav.ts`:

- `NAV_ITEMS`: grup **Inventory** dengan item **Barang** (`/items`, `inventory.item.view`), di antara Dashboard dan Sistem.
- `SETTINGS_SECTIONS`: kartu **Satuan** dan **Kategori barang**, `available: false`.
- `PAGES`: judul, breadcrumb, dan permission kelima route di atas.
- `routes/(app)/items/+page.svelte` sementara berisi `EmptyState` "Segera", supaya menu tidak menuju 404. #241 menggantinya.
- Akun mock: `admin` dan `kantor` mendapat kelima permission `inventory`; `staf` mendapat `inventory.item.view`.

#238 hanya menyalakan `available: true` pada dua kartunya.

## 4. Aturan semua layar

Mengikuti [rancangan layar Office](./web-office.md) bagian 4 (loading, kosong, error, `ForbiddenState`, 422, `CONFLICT_STALE`, toast, `ConfirmDialog`). Tambahan:

- Nonaktifkan dan hapus memakai `ConfirmDialog`. Aktifkan kembali langsung.
- Jumlah dan faktor tetap string dari API sampai tampilan; tampilkan dengan `formatQuantity` (`12.0000` tampil `12`). Input memakai `QuantityField`.
- Status memakai `Badge` "Aktif" dan "Nonaktif".
- Saat request gagal karena jaringan, form tetap ter-mount sehingga isian tidak hilang (NFR-WRH-INV-002).

## 5. Satuan dan kategori

Dua halaman berbentuk sama:

- `DataTable`: satuan (kode, nama, boleh desimal, status); kategori (nama, status). Pencarian dan filter status dari server.
- Tombol "Tambah" membuka `Dialog`. Aksi per baris: ubah, nonaktifkan atau aktifkan.
- Satuan: kode hanya bisa diisi saat membuat; `Switch` "Boleh desimal" dengan `HelperText` "Setelah dipakai barang, pilihan ini tidak bisa dimatikan".
- `UOM_CODE_TAKEN` dan `CATEGORY_NAME_TAKEN` tampil di field. `UOM_IN_USE`, `CATEGORY_IN_USE`, dan `UOM_DECIMAL_LOCKED` tampil sebagai pesan server di dialog.

## 6. Barang

### 6.1 Daftar (`/items`)

- Kolom: kode, nama (tautan ke detail), kategori, satuan dasar, satuan tambahan (`ktn = 12`), lacak kadaluarsa, status.
- Pencarian (kode, nama, barcode), filter kategori (`Combobox` dari `/item-categories/lookup`) dan status, sort kode dan nama, pagination server. State filter ada di URL.
- Tombol "Tambah barang" (`inventory.item.manage`).
- Kosong karena filter: tombol "Reset filter".

### 6.2 Tambah (`/items/new`)

- Field: kode, nama, kategori (opsional), satuan dasar, deskripsi, `Switch` "Lacak kadaluarsa" (mati secara bawaan). Tipe barang tidak ditampilkan dan tidak dikirim.
- `HelperText` satuan dasar: "Pilih kemasan terkecil yang dijual atau dihitung" (BR-WRH-INV-ITM-004).
- Peringatan nama sama: setelah field nama ditinggalkan, panggil `GET /items?name=<nama>&per_page=1`; bila ada hasil selain barang ini, tampilkan `Alert` peringatan. Simpan tetap bisa.
- `ITEM_CODE_TAKEN`: pesan di field kode dengan tautan "Lihat barang" dari `details.item_id`.
- Setelah tersimpan: toast, lalu ke `/items/[id]`.

### 6.3 Detail (`/items/[id]`)

Judul: kode dan nama, `Badge` status. Urutan `Card`:

| Card | Isi | Task |
|---|---|---|
| Data barang | Field 6.2. Tanpa `inventory.item.manage`: teks baca saja | #241 |
| Satuan dan konversi | Bagian 7 | #244 |
| Stok minimum | Bagian 8 | #247 |
| Barcode | Bagian 8 | #247 |

- Satuan dasar nonaktif bila `locks.base_uom_reason` terisi, dengan alasan di bawahnya: `used` "Sudah dipakai di dokumen atau mutasi stok", `has_extra_uoms` "Hapus satuan tambahan dulu", `has_min_stock` "Kosongkan stok minimum dulu", `has_barcodes` "Hapus barcode dulu".
- Aksi header (`inventory.item.manage`): nonaktifkan atau aktifkan, dan hapus (hanya bila `deletable`).
- `ITEM_HAS_STOCK`: pesan server ditambah saldo dari `details.balances`.
- `CONFLICT_STALE`: `Alert` "Muat ulang".

## 7. Satuan tambahan

- Di `/items/new`: daftar baris (satuan, faktor, hapus baris) dan pilihan satuan beli dan jual bawaan dari satuan yang sudah diisi. Dikirim bersama `POST /items` (PRD alur 6.1). Baris ditambahkan oleh #244 ke form #241.
- Kalimat konversi di bawah faktor, diperbarui saat diketik: "1 ktn = 12 pcs".
- Di detail: `Table` satuan (kalimat konversi, status, penanda "Dasar"). "Tambah satuan" dan ubah faktor lewat `Dialog`; aksi nonaktifkan, aktifkan, hapus.
- Bila `used`: tidak ada ubah faktor dan hapus, dengan keterangan "Faktor terkunci karena sudah dipakai. Tambah satuan baru bila isi kemasan berubah."
- Satuan bawaan: dua `Select` berisi satuan aktif barang (boleh kosong) dengan tombol simpan sendiri.
- Pilihan satuan dari `/uoms/lookup`, tanpa satuan yang sudah ada di barang.

## 8. Stok minimum dan barcode

**Stok minimum** (`inventory.min_stock.manage` untuk mengubah, selain itu baca saja):

- `QuantityField` dan `Select` satuan (bawaan: satuan dasar). Di bawahnya nilai tersimpan dalam satuan dasar, misalnya "Tersimpan: 120 pcs".
- `location_id` dari `/locations/lookup?type=warehouse` (satu gudang).
- Kosong lalu simpan menghapus stok minimum.

**Barcode** (`inventory.item.manage` untuk mengubah):

- `Table` kode dan satuan, tombol hapus dengan `ConfirmDialog`.
- Baris tambah: `TextField` kode, `Select` satuan aktif.
- `BARCODE_TAKEN`: pesan berisi nama barang pemilik dan tautan dari `details`.

## 9. Fitur, mock, dan test

| Folder `features/` | Flag | Dibuat | Integrasi |
|---|---|---|---|
| `uom`, `item-category` | `uom`, `itemCategory` | #238 | #239 |
| `item` | `item` | #241 | #242 |
| `item-uom` | `itemUom` | #244 | #245 |
| `item-min-stock`, `item-barcode` | `itemMinStock`, `itemBarcode` | #247 | #248 |

- Task FE yang API-nya belum ada memberi flag nilai `true`; task integrasi menggantinya dengan `useMock` (WO-2, [rancangan Office](./web-office.md) bagian 12) dan mencocokkan skenario story terhadap API asli.
- Lookup memakai file sendiri di fitur pemiliknya (`uom-lookup.*`, `category-lookup.*`, dan lookup lokasi dari `features/company` yang dibuat #174; bila #174 belum merge, #247 membuatnya di tempat yang sama).
- Repository mock `item-uom`, `item-min-stock`, dan `item-barcode` mengubah data mock `item` lewat fungsi yang diekspor fitur `item`, sehingga detail tetap konsisten.
- Tiap task layar menguji mapper dan schema, state halaman dengan repository palsu, dan satu alur utama serta satu penolakan (e2e). DTO baru didaftarkan ke contract check.
