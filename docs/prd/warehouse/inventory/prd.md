# PRD Global: Inventory (Sistem Warehouse)

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Inventory |
| **Kode ID** | `WRH-INV` (sistem `WRH`, area `INV`) |
| **Permukaan (app)** | `warehouse` (web) |
| **Modul backend** | `inventory`, `procurement` |
| **Status** | Draft |
| **Versi** | 0.10 |
| **Pemilik area** | Developer sistem warehouse (ADR-0011) |
| **Approver (client)** | Owner |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2027-01-02 |
| **Dokumen terkait** | [Index sistem warehouse](../README.md), [Overview produk](../../overview.md), [Glossary](../../glossary.md), [Persona](../../personas.md), [Integrasi](../../integrations.md), spek modul [inventory](../../../architecture/modules/inventory.md) dan [procurement](../../../architecture/modules/procurement.md), [ADR-0013](../../../architecture/adr/0013-docs-per-system.md) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal, fokus sistem Yuli |
| 0.2 | 2026-12-25 | Tech lead project | Kolom modul backend di peta fitur, tabel lokasi di schema `org` |
| 0.3 | 2026-12-25 | Tech lead project | Dipindah ke `prd/warehouse/inventory/` (ADR-0013): area Warehouse menjadi Inventory, ID memakai prefiks sistem `WRH`, fitur khusus cafe (`RCP`, `TRF`) dipindah ke PRD sistem cafe |
| 0.4 | 2026-12-25 | Tech lead project | INV2, INV3, INV4 terjawab; PRD fitur `ITM` dan spek modul `inventory` (Draft) |
| 0.5 | 2026-12-25 | Tech lead project | INV7 dan G9 terjawab; PRD fitur `STK`; reservasi stok; mutasi dari event modul lain |
| 0.6 | 2026-12-25 | Tech lead project | INV6 dan INV9 terjawab; PRD fitur `OPN` dan `ADJ`; event selisih opname, penyesuaian, dan waste disatukan ke `inventory.stock_moved` |
| 0.7 | 2026-12-25 | Tech lead project | INV5 (sebagian), INV10, INV15 terjawab; PRD fitur `SUP`, `PRC`, `RCV`; spek modul `procurement` (Draft) |
| 0.8 | 2026-12-25 | Tech lead project | INV11, INV12, INV13 terjawab; PRD fitur `SIN` dan `RTN`; uang muka di PO; area Finance warehouse dibutuhkan di fase 1 |
| 0.9 | 2026-12-25 | Tech lead project | Nama event tagihan supplier diselaraskan dengan katalog event |
| 0.10 | 2027-01-02 | Developer sistem warehouse | INV8 terjawab; user stories fitur `ITM`; contoh BR-WRH-INV-001 dan 002 memakai satuan dasar `pcs` |

---

## 1. Latar Belakang dan Masalah

Area Inventory di **sistem warehouse** (bisnis Yuli) mengelola **barang, stok, dan pembelian ke supplier**. Yuli membeli barang dari supplier, menyimpannya di satu gudang, lalu menjualnya ke customer lewat area Distribution.

Kode area ini (modul `inventory` dan `procurement` di `packages/go-core`) juga dipakai sistem cafe. Perilaku modul yang berlaku untuk kedua sistem ditulis di spek modul bersama (`docs/architecture/modules/`, ADR-0013). PRD ini hanya berisi kebutuhan sistem warehouse. Kebutuhan inventory sistem cafe (stok outlet, resep, transfer antar outlet) ditulis di `prd/cafe/inventory/` oleh pemilik sistem cafe.

Kondisi dan masalah client saat ini (cara pencatatan stok, selisih, keterlambatan laporan) belum digali (overview, pertanyaan 2). Bagian ini dilengkapi setelah diskusi dengan owner dan manajemen Yuli.

## 2. Tujuan dan Ukuran Keberhasilan

Target angka ditetapkan bersama owner. Usulan tujuan:

| Tujuan | Metrik | Target |
|---|---|---|
| Stok sistem sesuai stok fisik | Selisih nilai stok saat stock opname dibanding nilai stok sistem | Ditetapkan owner |
| Pembelian terkendali | Persentase pembelian yang lewat PO dan approval | Ditetapkan owner |
| Stok tidak kosong untuk barang laku | Jumlah kejadian stok di bawah minimum tanpa PO berjalan | Ditetapkan owner |
| Hutang supplier tercatat tepat waktu | Selisih hari antara penerimaan barang dan pencatatan tagihan supplier | Ditetapkan owner |

## 3. Scope dan Non-Goals

**Dalam scope (fase 1, sistem Yuli):**
- Master barang, satuan, dan konversi satuan.
- Master supplier dan mapping barang supplier.
- Purchase order ke supplier, dengan approval.
- Penerimaan barang dari supplier, termasuk penerimaan sebagian dan selisih.
- Retur pembelian ke supplier.
- Tagihan supplier yang dicocokkan dengan PO dan penerimaan.
- Stok per lokasi, mutasi stok, kartu stok, dan peringatan stok minimum.
- Stock opname, penyesuaian stok, dan pencatatan barang rusak (waste).

**Di luar scope (non-goals):**
- Penjualan barang ke customer: area Distribution.
- Pembayaran ke supplier dan buku hutang: area Finance. Inventory menyediakan data tagihan supplier.
- Produksi atau pengolahan barang: Yuli tidak memproduksi.
- Kebutuhan inventory sistem cafe: PRD sistem cafe.
- Manajemen rak atau bin di dalam gudang, kecuali dibutuhkan (pertanyaan INV8).
- Integrasi otomatis dengan sistem cafe: fase 2 (ADR-0010).
- Aplikasi khusus gudang di ponsel atau scanner: belum dibutuhkan (INV2). Kode barcode tetap disimpan di master barang.

## 4. Persona

| Persona | Peran di area ini | Permukaan yang dipakai |
|---|---|---|
| Staf gudang Yuli (`GDG`) | Penerimaan barang, stock opname, pencatatan barang rusak, cek kartu stok | `warehouse` |
| Purchasing Yuli (`PUR`) | Master supplier dan harga beli, PO, retur pembelian, tagihan supplier | `warehouse` |
| Finance (`FNC`) | Memeriksa tagihan supplier dan nilai stok | `warehouse` |
| Owner (`OWN`) | Approval yang ditetapkan, memantau stok dan pembelian | `warehouse` |
| Admin sistem (`ADM`) | Master barang dan satuan, data awal | `warehouse` |

Siapa di Yuli yang mengelola master barang (purchasing, admin, atau staf gudang) masih terbuka (pertanyaan INV5, personas P6).

## 5. Peta Fitur

| Kode fitur | Fitur | Deskripsi singkat | Modul | Prioritas | Fase | PRD fitur | Pemilik | Status |
|---|---|---|---|---|---|---|---|---|
| `ITM` | Barang dan satuan | Master barang, tipe barang, satuan, konversi satuan, stok minimum | `inventory` | Must | 1 | [features/item](./features/item/prd.md) | Developer sistem warehouse | Draft |
| `SUP` | Supplier | Master supplier, mapping barang supplier, harga beli terakhir, penanda partner terhubung | `procurement` | Must | 1 | [features/supplier](./features/supplier/prd.md) | Developer sistem warehouse | Draft |
| `PRC` | Purchase order | Pembuatan PO, approval, status PO, pembatalan | `procurement` | Must | 1 | [features/purchase-order](./features/purchase-order/prd.md) | Developer sistem warehouse | Draft |
| `RCV` | Penerimaan barang | Penerimaan dari PO (wajib di sistem warehouse), penerimaan sebagian, barang ditolak | `procurement` | Must | 1 | [features/goods-receipt](./features/goods-receipt/prd.md) | Developer sistem warehouse | Draft |
| `STK` | Stok dan kartu stok | Saldo stok per lokasi, mutasi stok, kartu stok, peringatan stok minimum | `inventory` | Must | 1 | [features/stock](./features/stock/prd.md) | Developer sistem warehouse | Draft |
| `OPN` | Stock opname | Penghitungan fisik, selisih, finalisasi, opname awal untuk saldo awal | `inventory` | Must | 1 | [features/stock-count](./features/stock-count/prd.md) | Developer sistem warehouse | Draft |
| `ADJ` | Penyesuaian stok dan waste | Koreksi stok dengan alasan dan approval, pencatatan barang rusak atau terbuang | `inventory` | Must | 1 | [features/stock-adjustment](./features/stock-adjustment/prd.md) | Developer sistem warehouse | Draft |
| `SIN` | Tagihan supplier | Pencatatan tagihan supplier, pencocokan tiga arah, potong uang muka, jadwal pembayaran, diteruskan ke Finance | `procurement` | Should | 1 | [features/supplier-invoice](./features/supplier-invoice/prd.md) | Developer sistem warehouse | Draft |
| `RTN` | Retur pembelian | Pengembalian barang ke supplier dan dampaknya ke stok dan tagihan | `procurement` | Could | 1 | [features/purchase-return](./features/purchase-return/prd.md) | Developer sistem warehouse | Draft |

Modul: modul backend di `packages/go-core/modules/` (ADR-0012). Kode fitur dipakai di ID requirement `FR-WRH-INV-<FITUR>-NNN`. Prioritas `RTN` ditinjau setelah frekuensi retur diketahui (PRD `RTN` pertanyaan 1).

## 6. Alur Utama Area

```mermaid
flowchart LR
    ITM[Barang dan satuan] --> SUP[Supplier dan mapping barang]
    SUP --> PRC[Purchase order]
    PRC -- disetujui --> RCV[Penerimaan barang]
    RCV -- stok bertambah --> STK[Stok gudang]
    RCV --> SIN[Tagihan supplier]
    SIN -- hutang --> FIN[Finance Yuli]
    RCV -. barang rusak .-> RTN[Retur pembelian]
    STK -- pengiriman ke customer --> DST[Distribution]
    STK --> OPN[Stock opname]
    OPN -- selisih --> ADJ[Penyesuaian stok]
    STK --> ADJ
```

1. Admin atau purchasing menyiapkan barang, satuan, dan supplier beserta mapping barangnya.
2. Purchasing membuat PO berdasarkan stok minimum atau kebutuhan penjualan, lalu PO disetujui sesuai aturan approval Yuli (pertanyaan INV5).
3. Barang datang: staf gudang mencatat penerimaan sesuai fisik. Stok gudang bertambah.
4. Tagihan supplier dicatat dan dicocokkan dengan PO dan penerimaan, lalu diteruskan ke Finance sebagai hutang.
5. Barang keluar saat dikirim ke customer (area Distribution).
6. Stock opname berkala menyesuaikan stok sistem dengan stok fisik.

Alur lintas area ada di [integrations.md](../../integrations.md) bagian 5.

## 7. Aturan Lintas Fitur

### 7.1 Business Rules Area

| ID | Aturan | Contoh |
|---|---|---|
| BR-WRH-INV-001 | Stok disimpan dan dihitung dalam **satuan dasar** barang. Satuan lain (satuan beli, satuan jual) dikonversi dengan faktor konversi ke satuan dasar. | Satuan dasar susu UHT = `pcs` (kotak 1 liter). Beli 2 karton dengan konversi 1 karton = 12 `pcs`, stok bertambah 24 `pcs`. |
| BR-WRH-INV-002 | Setiap perubahan stok dicatat sebagai **mutasi stok** yang merujuk dokumen sumbernya (penerimaan, pengiriman, opname, penyesuaian, waste, retur). Saldo stok adalah jumlah semua mutasi di lokasi itu. Mutasi tidak diedit atau dihapus. | Saldo 10 `pcs`, penerimaan +24 `pcs`, pengiriman −6 `pcs`: saldo 28 `pcs`. |
| BR-WRH-INV-003 | Dokumen yang sudah berdampak ke stok tidak bisa diedit. Koreksi memakai dokumen pembalik atau penyesuaian (BR-SYS-005). | Penerimaan tercatat 25 karton padahal 24: dibuat penyesuaian −1 karton dengan alasan, bukan mengedit penerimaan. |
| BR-WRH-INV-004 | Stok dihitung **per lokasi**. Sistem warehouse punya satu lokasi (gudang). | |
| BR-WRH-INV-005 | Kode barang unik dalam satu company. Barang yang sudah punya mutasi stok tidak bisa dihapus, hanya dinonaktifkan. Barang nonaktif tidak bisa dipakai di dokumen baru. | |
| BR-WRH-INV-006 | Nilai stok dan HPP dihitung dengan **satu metode valuasi per sistem**. Sistem warehouse memakai **rata-rata bergerak** (G9, BR-CORE-INVENTORY-031 sampai 036). | |
| BR-WRH-INV-007 | Jumlah barang memakai desimal dengan 4 angka di belakang koma. Harga dan nilai uang memakai bilangan bulat rupiah (rule `money-precision.md`). | 0,2500 kg; Rp12.500 |
| BR-WRH-INV-008 | Dokumen pembelian (PO, penerimaan, retur, tagihan) dan dokumen stok (opname, penyesuaian) punya **nomor otomatis** yang unik per sistem. Formatnya ditetapkan di PRD fitur. | |
| BR-WRH-INV-009 | Dokumen yang kelak terhubung ke sistem lain (PO, penerimaan barang, tagihan supplier) punya kolom **referensi eksternal**, dan supplier punya penanda **partner terhubung** (ADR-0010). Di fase awal diisi manual dan bersifat opsional. | Nomor surat jalan supplier disimpan sebagai referensi eksternal di penerimaan barang. |
| BR-WRH-INV-010 | Penyesuaian stok di luar stock opname wajib punya alasan dan approval. Di sistem warehouse yang menyetujui adalah owner (INV6, BR-WRH-INV-ADJ-001). | |
| BR-WRH-INV-011 | Stok gudang Yuli **tidak boleh minus** (INV7): dokumen yang mengurangi stok (pengiriman, penyesuaian, waste, retur) ditolak saat dibuat bila melebihi stok. Mutasi dari event yang lolos karena diproses bersamaan tetap dicatat dan ditandai (BR-CORE-INVENTORY-027, 028). | Stok 10 `pcs`, pengiriman 12 `pcs` ditolak. |

### 7.2 Non-Functional Requirements Area

| ID | Kategori | Requirement |
|---|---|---|
| NFR-WRH-INV-001 | Akses | Semua fitur dipakai lewat aplikasi web di browser PC, laptop, atau tablet. Layar penerimaan barang dan stock opname tetap bisa dipakai di tablet. |
| NFR-WRH-INV-002 | Offline | Tidak ada mode offline. Saat koneksi putus, aplikasi menampilkan status koneksi, dan isian form yang belum tersimpan tidak hilang. |
| NFR-WRH-INV-003 | Keamanan | Data dibatasi company dan lokasi dari sesi login (rule `multi-outlet.md`). |
| NFR-WRH-INV-004 | Audit | Approval, pembatalan dokumen, penyesuaian stok, perubahan harga beli, dan perubahan konversi satuan tercatat dengan pelaku, waktu, dan nilai sebelum dan sesudah. |
| NFR-WRH-INV-005 | Konsistensi | Saldo stok selalu sama dengan jumlah mutasinya. Dokumen modul `inventory` (opname, penyesuaian, waste) tersimpan bersama mutasinya dalam satu transaksi database. Dokumen modul lain (penerimaan, retur, pengiriman) menghasilkan mutasi lewat event, tepat sekali (BR-SYS-008). |
| NFR-WRH-INV-006 | Performa | Daftar barang, daftar stok, dan kartu stok memakai pagination dan filter dari server. Target waktu muat ditetapkan saat data volume diketahui (pertanyaan INV1). |
| NFR-WRH-INV-007 | Data awal | Barang, supplier, dan saldo awal stok bisa diimpor dari file template, atau diinput manual (pertanyaan INV14). |

### 7.3 Matriks Role (Ringkas)

✅ boleh, ❌ tidak, 🔐 perlu approval, ❓ belum dikonfirmasi. Detail per aksi ada di PRD fitur.

| Fitur | Staf gudang | Purchasing | Finance | Admin sistem | Owner |
|---|---|---|---|---|---|
| Barang dan satuan | Lihat | ❓ (stok minimum ✅) | Lihat | ✅ | ✅ |
| Supplier | Lihat | ✅ | Lihat | ✅ (tanpa harga) | ✅ |
| Purchase order | Lihat (tanpa harga) | 🔐 | Lihat | ❌ | ✅ (approver) |
| Penerimaan barang | ✅ (tanpa harga) | ✅ | Lihat | ❌ | ✅ (pembatalan) |
| Stok dan kartu stok | ✅ | ✅ | ✅ | ✅ | ✅ |
| Stock opname | ✅ (hitung buta) | Lihat | Lihat + review | ❌ | ✅ (finalisasi) |
| Penyesuaian stok dan waste | 🔐 | 🔐 | Lihat | ❌ (alasan ✅) | ✅ (approver) |
| Tagihan supplier | ❌ | ✅ | Lihat | ❌ | ✅ (approver selisih) |
| Retur pembelian | Serahkan barang | 🔐 | Lihat | ❌ | ✅ (approver) |


## 8. Data dan Integrasi

### 8.1 Entitas Utama Area

| Entitas | Pemilik (fitur/modul) | Scope | Keterangan |
|---|---|---|---|
| Barang (`inventory.items`) | `ITM` / `inventory` | Company | Tipe barang, satuan dasar, stok minimum, status aktif |
| Satuan dan konversi (`inventory.uoms`, `inventory.item_uoms`) | `ITM` / `inventory` | Company | Faktor konversi ke satuan dasar, desimal 4 angka |
| Kategori barang (`inventory.item_categories`) | `ITM` / `inventory` | Company | Satu level |
| Lokasi (`org.locations`) | Office (`org`), dipakai `inventory` | Company | Gudang |
| Saldo stok (`inventory.stock_balances`) | `STK` / `inventory` | Company + lokasi | Hasil penjumlahan mutasi |
| Mutasi stok (`inventory.stock_movements`) | `STK` / `inventory` | Company + lokasi | Append-only, merujuk dokumen sumber |
| Reservasi stok (`inventory.stock_reservations`) | `STK` / `inventory` | Company + lokasi | Dari pesanan customer yang dikonfirmasi |
| Stock opname (`inventory.stock_counts`) | `OPN` / `inventory` | Company + lokasi | |
| Penyesuaian stok dan waste | `ADJ` / `inventory` | Company + lokasi | |
| Supplier (`procurement.suppliers`) | `SUP` / `procurement` | Company | Penanda partner terhubung |
| Mapping barang supplier (`procurement.supplier_items`) | `SUP` / `procurement` | Company | Kode barang di supplier, satuan beli, konversi, harga beli terakhir |
| Purchase order (`procurement.purchase_orders`) | `PRC` / `procurement` | Company + lokasi tujuan | Referensi eksternal |
| Penerimaan barang (`procurement.goods_receipts`) | `RCV` / `procurement` | Company + lokasi | Referensi eksternal |
| Retur pembelian (`procurement.purchase_returns`) | `RTN` / `procurement` | Company + lokasi | |
| Tagihan supplier (`procurement.supplier_invoices`) | `SIN` / `procurement` | Company | Referensi eksternal |

### 8.2 Integrasi dengan Area Lain

Nama event masih usulan (lihat [integrations.md](../../integrations.md)).

| Event | Arah | Area lawan | Keterangan |
|---|---|---|---|
| `procurement.purchase_order_approved` | Terbit | Fase 2: sistem cafe | Sumber integrasi saat Yuli memesan, dan pola yang sama dipakai sistem cafe |
| `procurement.goods_received` | Terbit | Finance, `inventory` | Stok gudang dan persediaan bertambah (alur 5.1) |
| `distribution.sales_order_confirmed`, `distribution.sales_order_cancelled` | Konsumsi | Distribution (Yuli) | Reservasi stok dibuat dan dilepas (`STK`) |
| `inventory.stock_moved` | Terbit | Finance | Nilai mutasi untuk jurnal persediaan dan HPP |
| `procurement.supplier_invoice_posted` | Terbit | Finance, `inventory` | Hutang supplier, koreksi nilai dari selisih harga (alur 5.1) |
| `inventory.stock_moved` (jenis `count_adjustment`, `adjustment`, `waste`) | Terbit | Finance | Selisih persediaan dan beban waste (alur 5.3) |
| `distribution.shipment_dispatched` | Konsumsi | Distribution (Yuli) | Stok gudang berkurang saat pengiriman (alur 6.1) |

### 8.3 Integrasi Eksternal

| Sistem | Tujuan | Fitur terkait |
|---|---|---|
| Sistem cafe | Fase 2: data pesanan dan pengiriman antar sistem lewat API atau webhook (ADR-0010) | `PRC`, `RCV`, `SIN` |

Tidak ada integrasi eksternal di fase 1.

## 9. Fase Rilis

| Fase | Fitur | Target | Catatan |
|---|---|---|---|
| 1 | `ITM`, `SUP`, `PRC`, `RCV`, `STK`, `OPN`, `ADJ`, lalu `SIN` dan `RTN` | Belum ditentukan | Dikerjakan bersama area Distribution dan Office sistem warehouse |
| 2 (integrasi) | `PRC`, `RCV`, `SIN` terhubung antar sistem | Belum ditentukan | Lewat ADR integrasi |

## 10. Dependensi dan Risiko Area

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | Office sistem warehouse (company, gudang, user, role) harus ada lebih dulu | Fitur inventory tidak bisa dipakai tanpa login dan lokasi | Office dikerjakan lebih dulu atau bersamaan |
| Dependensi | Distribution memakai stok dari Inventory | Pengiriman tidak bisa mengurangi stok tanpa `STK` | `ITM` dan `STK` didahulukan |
| Dependensi | Area Finance warehouse (hutang, pembayaran uang muka dan termin, nota retur) dibutuhkan di fase 1, karena pembayaran tidak dicatat di Inventory (INV13) | Tagihan dan retur tidak bisa diselesaikan di sistem tanpa Finance | PRD area Finance warehouse ditulis setelah Distribution |
| Dependensi | Metode valuasi (G9) menentukan nilai stok dan HPP | Laporan nilai stok dan HPP tertunda | Konfirmasi ke owner sebelum PRD fitur `STK` difinalkan |
| Risiko | Konversi satuan salah diatur | Stok dan nilai stok salah sejak awal | Validasi konversi saat input, audit perubahan konversi, konversi tidak bisa diubah setelah barang punya mutasi tanpa approval |
| Risiko | Data awal tidak akurat | Selisih besar di opname pertama | Opname awal sebagai saldo awal, dilakukan tepat sebelum go-live |
| Risiko | Volume barang dan transaksi belum diketahui | Desain layar dan performa tidak sesuai | Tanyakan volume (INV1) sebelum PRD fitur |

## 11. Pertanyaan Terbuka Tingkat Area

Pertanyaan yang sudah ada di glossary tidak diulang: tipe barang (G7), batch dan kadaluarsa (G8), metode valuasi (G9), PPN (G10), dan penanganan barang rusak saat pengiriman (G18).

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| INV1 | Berapa perkiraan jumlah barang (SKU) Yuli, jumlah supplier, dan jumlah PO serta pengiriman per hari? | Manajemen Yuli | Terbuka | |
| INV2 | Apakah gudang Yuli memakai barcode, atau staf gudang perlu bekerja dengan ponsel atau scanner sambil di gudang? | Manajemen Yuli | Terjawab | Belum pakai scanner. Kode barcode disimpan per barang dan satuan sejak fase 1, pemindaian menyusul (2026-12-25, `ITM`) |
| INV3 | Apakah barang Yuli dikelompokkan dalam kategori (misalnya kopi, susu, sirup, kemasan)? | Manajemen Yuli | Terjawab | Ya, kategori satu level (2026-12-25, `ITM`) |
| INV4 | Apakah Yuli membeli dan menjual dalam satuan berbeda (misalnya beli per karton, jual per pcs atau per karton)? | Manajemen Yuli | Terjawab | Ya. Satu satuan dasar per barang plus satuan tambahan dengan faktor konversi, satuan beli dan jual bawaan (2026-12-25, `ITM`) |
| INV5 | Siapa di Yuli yang membuat PO, mengelola master barang, dan menyetujui PO? Apakah ada batas nilai PO yang butuh approval owner? | Owner, manajemen Yuli | Sebagian | PO dibuat purchasing dan semua PO disetujui owner, tanpa batas nilai (2026-12-25, `PRC`). Pengelola master barang masih terbuka (PRD `ITM` pertanyaan 3) |
| INV6 | Siapa yang menyetujui penyesuaian stok dan pencatatan barang rusak di Yuli? | Owner, manajemen Yuli | Terjawab | Owner, untuk penyesuaian, waste, dan finalisasi opname (2026-12-25, `ADJ`, `OPN`) |
| INV7 | Apakah stok gudang Yuli boleh minus (misalnya barang dikirim sebelum penerimaan dari supplier dicatat)? | Manajemen Yuli | Terjawab | Tidak boleh minus (2026-12-25, `STK`, BR-WRH-INV-011) |
| INV8 | Apakah perlu mencatat posisi barang di rak atau area gudang? | Manajemen Yuli | Terjawab | Untuk sekarang gudang hanya satu ruangan, jadi posisi rak atau area tidak dicatat di fase 1 (dijawab developer sistem warehouse, 2027-01-02). Ditinjau lagi jika tata gudang berubah |
| INV9 | Seberapa sering stock opname dilakukan? Apakah gudang berhenti beroperasi selama opname, atau opname dilakukan per kelompok barang? | Manajemen Yuli | Terjawab | Opname penuh dan parsial per kategori atau barang; barang yang diopname dibekukan; hitung buta (2026-12-25, `OPN`). Frekuensi opname penuh masih ditanyakan (PRD `OPN` pertanyaan 1) |
| INV10 | Apakah penerimaan barang tanpa PO diperbolehkan? | Manajemen Yuli | Terjawab | Tidak boleh; penerimaan wajib merujuk PO disetujui, barang bonus lewat baris PO Rp0 (2026-12-25, `RCV`) |
| INV11 | Apakah retur ke supplier sering terjadi? Bagaimana penyelesaiannya: potong tagihan, barang diganti, atau uang kembali? | Manajemen Yuli | Terjawab | Penyelesaian dipilih per retur (potong tagihan, ganti barang, uang kembali), disetujui owner (2026-12-25, `RTN`). Frekuensi masih ditanyakan |
| INV12 | Siapa yang mencatat tagihan supplier, purchasing atau finance? Apakah tagihan dicocokkan dengan PO dan penerimaan sebelum dibayar? | Manajemen Yuli, finance | Terjawab | Dicatat purchasing dengan pencocokan tiga arah; selisih harga disetujui owner (2026-12-25, `SIN`) |
| INV13 | Apakah ada pembelian dengan uang muka atau termin ke supplier? | Finance Yuli | Terjawab | Ya, ada uang muka dan pembayaran bertahap. Uang muka di PO, jadwal termin di tagihan, pembayaran dicatat di Finance (2026-12-25, `PRC`, `SIN`) |
| INV14 | Data awal: kira-kira berapa barang dan supplier yang harus diinput, dan apakah sudah ada dalam bentuk Excel? | Manajemen Yuli | Terbuka | |
| INV15 | Apakah harga beli dari satu supplier bisa berbeda per pembelian, dan perlu riwayat harga beli? | Manajemen Yuli | Terjawab | Ya. Riwayat harga dibentuk otomatis dari PO disetujui, harga terakhir menjadi isian awal PO (2026-12-25, `SUP`) |
