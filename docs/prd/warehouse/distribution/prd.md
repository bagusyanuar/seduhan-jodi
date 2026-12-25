# PRD Global: Distribution (Sistem Warehouse)

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Distribution |
| **Kode ID** | `WRH-DST` (sistem `WRH`, area `DST`) |
| **Permukaan (app)** | `warehouse` (web) |
| **Modul backend** | `distribution` (khusus sistem warehouse, tanpa spek modul bersama) |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik area** | Developer sistem warehouse (ADR-0011) |
| **Approver (client)** | Owner, manajemen Yuli |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2026-12-25 |
| **Dokumen terkait** | [Index sistem warehouse](../README.md), [Overview produk](../../overview.md), [Glossary bagian 9](../../glossary.md#9-distribution-penjualan-b2b-yuli), [Persona](../../personas.md), [Integrasi](../../integrations.md) alur 6.1 dan 6.2, [PRD Inventory](../inventory/prd.md), spek modul [inventory](../../../architecture/modules/inventory.md), [ADR-0010](../../../architecture/adr/0010-separate-systems-per-management.md) |

> PRD global berisi gambaran area Distribution di sistem warehouse dan aturan yang berlaku di semua fiturnya. Detail per fitur ditulis di `features/<fitur>/prd.md`.

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal, dari keputusan G17 (daftar harga, termin, batas kredit), G18 (barang rusak atau kurang), stok kurang, pengiriman, invoice, dan pencatatan pembayaran customer di Finance |

---

## 1. Latar Belakang dan Masalah

Yuli adalah distributor B2B: membeli barang dari supplier (area Inventory) dan menjualnya ke cafe, termasuk outlet-outlet Seduhan Jodi dengan harga khusus. Area Distribution mencatat penjualan itu dari pesanan customer sampai barang diterima dan ditagih.

Tanpa sistem, pesanan masuk lewat WhatsApp atau telepon, harga bisa berbeda-beda antar admin, stok bisa dijanjikan ganda, piutang customer melewati batas tanpa disadari, dan barang rusak saat pengiriman sulit dilacak penyelesaiannya. Kondisi detail cara kerja Yuli saat ini belum digali (overview, pertanyaan 2) dan dilengkapi setelah diskusi dengan manajemen Yuli.

## 2. Tujuan dan Ukuran Keberhasilan

Target angka ditetapkan bersama owner. Usulan tujuan:

| Tujuan | Metrik | Target |
|---|---|---|
| Harga konsisten | Baris pesanan di bawah daftar harga tanpa approval | 0 |
| Pesanan terpenuhi | Pesanan dikonfirmasi yang gagal dikirim karena stok | 0 per bulan |
| Piutang terkendali | Pesanan yang melewati batas kredit tanpa approval owner | 0 |
| Tagihan cepat | Selisih hari antara barang diterima customer dan invoice terbit | Ditetapkan owner |
| Masalah pengiriman terlacak | Barang rusak atau kurang yang punya penyelesaian tercatat | 100% |

## 3. Scope dan Non-Goals

**Dalam scope (fase 1):**
- Master customer, alamat kirim, termin pembayaran, dan batas kredit.
- Harga jual standar dan daftar harga khusus per customer.
- Sales order dengan pemeriksaan stok, harga, dan batas kredit.
- Pengiriman (boleh sebagian), surat jalan, dan konfirmasi diterima customer (baik, rusak, kurang).
- Invoice penjualan per pengiriman atau digabung per periode.
- Retur penjualan untuk barang yang dibawa kembali ke Yuli.

**Di luar scope (non-goals):**
- **Pencatatan pembayaran customer, piutang, dan umur piutang**: area Finance warehouse (keputusan 2026-12-25). Distribution menerbitkan invoice dan membaca status bayar dari Finance.
- **Penjualan eceran atau POS**: Yuli hanya B2B.
- **Backorder** (sisa pesanan otomatis dikirim saat stok datang): belum di fase 1.
- **Pemesanan mandiri oleh customer** (portal atau aplikasi customer): belum di fase 1.
- **Perencanaan rute dan pelacakan armada**: belum di fase 1.
- **Integrasi otomatis dengan sistem cafe**: fase 2 (ADR-0010, [integrations.md](../../integrations.md) alur 6.2).
- Komisi sales dan target penjualan.

## 4. Persona

| Persona | Peran di area ini | Permukaan yang dipakai |
|---|---|---|
| Admin penjualan Yuli (`SLS`) | Customer, daftar harga, sales order, invoice | `warehouse` |
| Staf gudang (`GDG`) | Menyiapkan dan mengirim barang, mencatat konfirmasi diterima, menerima retur | `warehouse` |
| Finance (`FNC`) | Melihat invoice dan piutang (pembayaran dicatat di area Finance) | `warehouse` |
| Owner (`OWN`) | Menyetujui perubahan daftar harga, harga di bawah daftar, dan pesanan di atas batas kredit | `warehouse` |

## 5. Peta Fitur

| Kode fitur | Fitur | Deskripsi singkat | Modul | Prioritas | Fase | PRD fitur | Pemilik | Status |
|---|---|---|---|---|---|---|---|---|
| `CUS` | Customer | Master customer, alamat kirim, termin, batas kredit, penanda partner terhubung | `distribution` | Must | 1 | [features/customer](./features/customer/prd.md) | - | Direncanakan |
| `PRL` | Daftar harga | Harga jual standar per barang, daftar harga khusus per customer, approval owner | `distribution` | Must | 1 | [features/price-list](./features/price-list/prd.md) | - | Direncanakan |
| `SOR` | Sales order | Pesanan customer, pemeriksaan stok, harga, dan batas kredit, konfirmasi dan reservasi | `distribution` | Must | 1 | [features/sales-order](./features/sales-order/prd.md) | - | Direncanakan |
| `SHP` | Pengiriman | Pengiriman sebagian, batch FEFO, surat jalan, konfirmasi diterima (baik, rusak, kurang) | `distribution` | Must | 1 | [features/shipment](./features/shipment/prd.md) | - | Direncanakan |
| `SIV` | Invoice penjualan | Invoice per pengiriman atau gabungan per periode, ongkos kirim, PPN (opsional) | `distribution` | Must | 1 | [features/sales-invoice](./features/sales-invoice/prd.md) | - | Direncanakan |
| `SRT` | Retur penjualan | Barang dibawa kembali dari customer, stok masuk, koreksi tagihan | `distribution` | Should | 1 | [features/sales-return](./features/sales-return/prd.md) | - | Direncanakan |

Kode fitur dipakai di ID requirement `FR-WRH-DST-<FITUR>-NNN`. Pembayaran customer tidak ada di peta fitur ini karena milik area Finance.

## 6. Alur Utama Area

```mermaid
flowchart LR
    CUS[Customer + termin + batas kredit] --> SOR[Sales order]
    PRL[Daftar harga] --> SOR
    SOR -- cek stok tersedia --> INV[(Inventory: stok)]
    SOR -- dikonfirmasi: reservasi --> INV
    SOR --> SHP[Pengiriman + surat jalan]
    SHP -- stok berkurang --> INV
    SHP --> DLV[Konfirmasi diterima: baik / rusak / kurang]
    DLV -- jumlah diterima baik --> SIV[Invoice penjualan]
    DLV -. rusak dibawa kembali .-> SRT[Retur penjualan]
    SRT -- stok masuk --> INV
    SIV -- piutang --> FIN[Finance: piutang dan pembayaran]
    SRT -- koreksi tagihan --> FIN
```

1. Admin penjualan menyiapkan customer (alamat kirim, termin, batas kredit) dan daftar harga.
2. Customer memesan; admin membuat sales order. Harga terisi dari daftar harga, stok tersedia dan batas kredit diperiksa. Sales order yang dikonfirmasi mereservasi stok.
3. Staf gudang menyiapkan barang (batch FEFO), mencetak surat jalan, dan mencatat pengiriman. Stok gudang berkurang.
4. Setelah barang sampai, konfirmasi diterima mencatat jumlah diterima baik, rusak, dan kurang berdasarkan surat jalan yang ditandatangani customer.
5. Invoice dibuat dari jumlah diterima baik, per pengiriman atau digabung per periode, lalu diteruskan ke Finance sebagai piutang.
6. Barang rusak yang dibawa kembali dicatat sebagai retur penjualan. Barang kurang dikirim ulang lewat sales order baru atau tidak ditagih.
7. Pembayaran customer dicatat di area Finance.

## 7. Aturan Lintas Fitur

### 7.1 Business Rules Area

| ID | Aturan | Contoh |
|---|---|---|
| BR-WRH-DST-001 | **Harga jual** baris pesanan terisi dari daftar harga khusus customer bila ada, jika tidak dari harga standar barang. Harga dicatat per satuan jual dan dikonversi lewat satuan dasar bila satuan berbeda (dibulatkan ke rupiah, half up). | Susu UHT: standar Rp20.000/`pcs`, Seduhan Jodi Rp19.000/`pcs`. Seduhan Jodi pesan 2 `ktn` (12): 2 × 12 × Rp19.000 = Rp456.000. |
| BR-WRH-DST-002 | Perubahan harga standar dan daftar harga khusus **wajib disetujui owner** sebelum berlaku (personas, tabel approval). Harga di baris pesanan yang lebih rendah dari daftar harga juga wajib disetujui owner. | |
| BR-WRH-DST-003 | **Termin pembayaran** diatur per customer (tunai atau jumlah hari) dan menjadi isian awal pesanan dan invoice. Jatuh tempo invoice = tanggal invoice + termin. | Termin 30 hari, invoice 2027-01-10: jatuh tempo 2027-02-09. |
| BR-WRH-DST-004 | **Batas kredit** per customer (opsional). Saat konfirmasi pesanan: piutang belum lunas (dibaca dari Finance) + nilai pesanan dikonfirmasi yang belum ditagih + nilai pesanan baru. Jika melebihi batas kredit, pesanan **butuh approval owner**. | Batas Rp20.000.000, piutang Rp15.000.000, pesanan berjalan belum ditagih Rp3.000.000, pesanan baru Rp5.000.000: total Rp23.000.000, butuh approval. |
| BR-WRH-DST-005 | **Stok kurang ditolak**: pesanan hanya bisa dikonfirmasi jika stok tersedia cukup untuk semua baris (BR-CORE-INVENTORY-030, BR-WRH-INV-011). Admin mengubah jumlah atau menunggu stok. Tidak ada backorder di fase 1. | Pesan 20 `ktn`, tersedia 15: tidak bisa dikonfirmasi sampai jumlah diubah menjadi ≤ 15. |
| BR-WRH-DST-006 | Pesanan yang dikonfirmasi **mereservasi stok**; pengiriman melepas reservasi sejumlah yang dikirim; pembatalan atau penutupan pesanan melepas sisanya (BR-WRH-INV-STK-003). | |
| BR-WRH-DST-007 | Satu pesanan boleh dikirim dalam **beberapa pengiriman**. Stok berkurang saat pengiriman dicatat (`distribution.shipment_dispatched`). Barang yang dilacak kadaluarsa memakai batch usulan FEFO yang boleh diganti (BR-CORE-INVENTORY-038). | |
| BR-WRH-DST-008 | **Konfirmasi diterima** mencatat per baris jumlah **diterima baik**, **rusak**, dan **kurang**, beserta tanggal dan nama penerima. Jumlah ketiganya sama dengan jumlah dikirim. | Kirim 20 `ktn`: diterima baik 17, rusak 2, kurang 1. |
| BR-WRH-DST-009 | **Invoice ditagih dari jumlah diterima baik**, setelah konfirmasi diterima (G18). Barang rusak dan kurang tidak ditagih. Barang rusak yang dibawa kembali dicatat lewat retur penjualan; barang kurang diselesaikan dengan pesanan baru (kirim ulang) atau tidak ditagih. | Dari contoh BR-008: invoice 17 `ktn`. |
| BR-WRH-DST-010 | Invoice dibuat **per pengiriman** secara bawaan. Customer bisa diatur **digabung per periode** (mingguan atau bulanan); invoice gabungan memuat semua pengiriman yang sudah dikonfirmasi diterima dan belum ditagih dalam periode itu. | Seduhan Jodi digabung bulanan: satu invoice untuk semua pengiriman Januari. |
| BR-WRH-DST-011 | **Pembayaran customer, piutang, dan umur piutang dicatat di area Finance.** Distribution menerbitkan invoice (`distribution.sales_invoice_issued`) dan membaca status bayar lewat interface baca modul `finance`. | |
| BR-WRH-DST-012 | **Ongkos kirim** boleh ditagih sebagai baris tambahan di invoice dan tidak mengubah nilai stok. | |
| BR-WRH-DST-013 | **PPN** di invoice adalah konfigurasi, tidak aktif sampai status PKP Yuli diketahui (G10). | |
| BR-WRH-DST-014 | Customer yang merupakan sistem lain milik owner ditandai **partner terhubung**; nomor PO dari customer disimpan sebagai **referensi eksternal** di pesanan (ADR-0010). Seduhan Jodi adalah satu customer dengan beberapa **alamat kirim** (outlet); setiap pesanan untuk satu alamat kirim. | Pesanan Seduhan Jodi outlet Kemang, referensi eksternal `PO-2701-0012` dari sistem cafe. |
| BR-WRH-DST-015 | Dokumen yang sudah berdampak (pengiriman, invoice terbit, retur diterima) tidak bisa diedit; koreksi dengan dokumen pembalik atau pembatalan (BR-SYS-005). Dokumen punya nomor otomatis unik per sistem; formatnya di PRD fitur. | |
| BR-WRH-DST-016 | Jumlah barang memakai desimal 4 angka, harga dan nilai uang memakai rupiah bulat (rule `money-precision.md`). Satuan yang tidak boleh desimal harus bilangan bulat (BR-CORE-INVENTORY-012). | |

### 7.2 Non-Functional Requirements Area

| ID | Kategori | Requirement |
|---|---|---|
| NFR-WRH-DST-001 | Akses | Semua fitur dipakai lewat aplikasi web. Layar pengiriman dan konfirmasi diterima tetap bisa dipakai di tablet. |
| NFR-WRH-DST-002 | Offline | Tidak ada mode offline. Isian form yang belum tersimpan tidak hilang saat koneksi putus. |
| NFR-WRH-DST-003 | Keamanan | Data dibatasi company dan lokasi dari sesi login (rule `multi-outlet.md`). Harga beli dan nilai stok tidak tampil di layar penjualan bagi pengguna tanpa permission-nya. |
| NFR-WRH-DST-004 | Audit | Perubahan harga dan daftar harga, approval harga dan batas kredit, pembatalan pesanan, pengiriman, invoice, dan retur tercatat dengan pelaku, waktu, dan nilai sebelum dan sesudah. |
| NFR-WRH-DST-005 | Konsistensi | Perubahan stok dan piutang terjadi lewat event outbox, tepat sekali (BR-SYS-008). Layar menunjukkan bila ada event yang masih diproses (BR-SYS-002). |
| NFR-WRH-DST-006 | Dokumen | Surat jalan dan invoice bisa dicetak dan diunduh sebagai PDF dengan identitas usaha Yuli. Surat jalan tidak menampilkan harga. |
| NFR-WRH-DST-007 | Performa | Daftar pesanan, pengiriman, dan invoice memakai pagination dan filter dari server. Target waktu muat ditetapkan setelah volume diketahui (pertanyaan DST1). |

### 7.3 Matriks Role (Ringkas)

✅ boleh, ❌ tidak, 🔐 perlu approval, ❓ belum dikonfirmasi. Detail per aksi ada di PRD fitur.

| Fitur | Admin penjualan | Staf gudang | Finance | Admin sistem | Owner |
|---|---|---|---|---|---|
| Customer | ✅ (batas kredit 🔐) | Lihat alamat | Lihat | ✅ | ✅ |
| Daftar harga | 🔐 | ❌ | Lihat | ❌ | ✅ (approver) |
| Sales order | ✅ (harga di bawah daftar dan lewat batas kredit 🔐) | Lihat | Lihat | ❌ | ✅ (approver) |
| Pengiriman | Lihat | ✅ | Lihat | ❌ | ✅ |
| Invoice penjualan | ✅ ❓ | ❌ | Lihat ❓ | ❌ | ✅ |
| Retur penjualan | 🔐 | Terima barang | Lihat | ❌ | ✅ (approver) |

Siapa yang menerbitkan invoice, admin penjualan atau finance, masih terbuka (pertanyaan DST2).

## 8. Data dan Integrasi

### 8.1 Entitas Utama Area

| Entitas | Pemilik (fitur/modul) | Scope | Keterangan |
|---|---|---|---|
| Customer (`distribution.customers`) | `CUS` | Company | Termin, batas kredit, partner terhubung, mode invoice (per pengiriman atau gabungan) |
| Alamat kirim (`distribution.customer_addresses`) | `CUS` | Company | Beberapa per customer |
| Harga standar dan daftar harga (`distribution.price_lists`, `distribution.price_list_items`) | `PRL` | Company | Harga per barang dan satuan jual, status approval, tanggal berlaku |
| Sales order (`distribution.sales_orders`, `distribution.sales_order_lines`) | `SOR` | Company + lokasi (gudang) | Referensi eksternal, status approval |
| Pengiriman (`distribution.shipments`, `distribution.shipment_lines`) | `SHP` | Company + lokasi | Batch, jumlah dikirim, diterima baik, rusak, kurang |
| Invoice penjualan (`distribution.sales_invoices`, lines, charges) | `SIV` | Company | Jatuh tempo, PPN (opsional) |
| Retur penjualan (`distribution.sales_returns`, lines) | `SRT` | Company + lokasi | |

### 8.2 Integrasi dengan Area Lain

Nama event masih usulan (lihat [integrations.md](../../integrations.md)).

| Event | Arah | Area lawan | Keterangan |
|---|---|---|---|
| `distribution.sales_order_confirmed`, `distribution.sales_order_cancelled` | Terbit | Inventory | Reservasi stok dibuat dan dilepas |
| `distribution.shipment_dispatched` | Terbit | Inventory | Stok gudang berkurang per batch, reservasi dilepas |
| `distribution.sales_invoice_issued`, `distribution.sales_invoice_cancelled` | Terbit | Finance | Pendapatan, piutang, jatuh tempo, PPN |
| `distribution.sales_return_received` | Terbit | Inventory, Finance | Stok masuk (`sales_return`), pengurang piutang atau nota kredit |
| `inventory.stock_moved` (`sales_issue`) | Konsumsi oleh Finance | Inventory | HPP penjualan dari nilai stok keluar |

Stok tersedia, batch FEFO, data barang, dan status piutang dibaca lewat interface baca modul `inventory` dan `finance`.

### 8.3 Integrasi Eksternal

| Sistem | Tujuan | Fitur terkait |
|---|---|---|
| Sistem cafe | Fase 2: PO outlet menjadi draft sales order, pengiriman dan invoice dikirim balik (ADR-0010) | `SOR`, `SHP`, `SIV` |

Tidak ada integrasi eksternal di fase 1.

## 9. Fase Rilis

| Fase | Fitur | Target | Catatan |
|---|---|---|---|
| 1 | `CUS`, `PRL`, `SOR`, `SHP`, `SIV`, lalu `SRT` | Belum ditentukan | Bersama area Inventory dan Finance warehouse |
| 2 (integrasi) | `SOR`, `SHP`, `SIV` terhubung ke sistem cafe | Belum ditentukan | Lewat ADR integrasi |

## 10. Dependensi dan Risiko Area

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | Inventory: `ITM`, `STK` (stok tersedia, reservasi, FEFO), `OPN` (pembekuan) | Tinggi | Sudah Draft |
| Dependensi | Finance warehouse: piutang dan pembayaran customer, status bayar untuk batas kredit | Tinggi | PRD area Finance warehouse ditulis setelah Distribution |
| Dependensi | Status PKP Yuli (G10) untuk PPN di invoice | Sedang | PPN sebagai konfigurasi |
| Risiko | Owner menjadi bottleneck karena approval harga, batas kredit, retur, dan pembelian | Penjualan tertunda | Dashboard approval terpusat; wakil approver bisa diatur lewat permission |
| Risiko | Konfirmasi diterima terlambat dicatat | Invoice terlambat, piutang tertunda | Daftar pengiriman belum dikonfirmasi; batas hari diingatkan (pertanyaan DST5) |
| Risiko | Harga khusus Seduhan Jodi bocor ke customer lain | Hubungan dengan customer lain | Daftar harga per customer, bukan diketik manual |

## 11. Pertanyaan Terbuka Tingkat Area

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| DST1 | Berapa jumlah customer aktif, pesanan per hari, dan baris per pesanan? | Manajemen Yuli | Terbuka | |
| DST2 | Siapa yang menerbitkan invoice: admin penjualan atau finance? | Manajemen Yuli | Terbuka | Usulan: admin penjualan |
| DST3 | Bagaimana pengiriman dilakukan: sopir dan kendaraan Yuli sendiri, ekspedisi, atau customer ambil sendiri? Data apa yang perlu dicatat (sopir, kendaraan, resi)? | Manajemen Yuli | Terbuka | |
| DST4 | Apakah ada customer yang membayar tunai ke sopir saat barang diterima (COD)? | Manajemen Yuli, finance | Terbuka | Jika ada, penerimaan uang oleh sopir dicatat di Finance |
| DST5 | Berapa lama setelah pengiriman konfirmasi diterima harus dicatat? | Manajemen Yuli | Terbuka | Usulan: diingatkan setelah 2 hari |
| DST6 | Berapa batas kredit dan termin tiap customer, dan siapa yang menetapkannya? | Owner | Terbuka | Usulan: ditetapkan owner |
| DST7 | Periode invoice gabungan untuk Seduhan Jodi: mingguan atau bulanan? | Owner | Terbuka | |
| DST8 | Apakah ada minimum pesanan atau diskon volume untuk customer? | Manajemen Yuli | Terbuka | |
| DST9 | Apakah harga jual berbeda per alamat kirim (misalnya outlet di luar kota)? | Manajemen Yuli | Terbuka | Usulan: tidak; ongkos kirim sebagai baris invoice |
