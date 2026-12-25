# PRD Global: Warehouse

| | |
|---|---|
| **Area** | Warehouse |
| **Kode area** | `WH` |
| **Sistem** | Yuli (fase 1) dan Seduhan Jodi (menyusul) |
| **Permukaan (app)** | `warehouse` (web, sistem Yuli), backoffice Seduhan Jodi (web, menyusul) |
| **Modul backend** | `inventory`, `procurement` |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik area** | Ditentukan saat pembagian kerja |
| **Approver (client)** | Owner |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2026-12-25 |
| **Dokumen terkait** | [Overview produk](../overview.md), [Glossary](../glossary.md), [Persona](../personas.md), [Integrasi antar area](../integrations.md), [ADR-0010](../../architecture/adr/0010-separate-systems-per-management.md) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal, fokus sistem Yuli |

---

## 1. Latar Belakang dan Masalah

Area Warehouse mengelola **barang, stok, dan pembelian ke supplier**. Area ini dipakai di dua sistem yang terpisah (ADR-0010):

- **Sistem Yuli (fase 1):** Yuli membeli barang dari supplier, menyimpannya di satu gudang, lalu menjualnya ke customer lewat area Distribution. Warehouse di Yuli mengurus barang, supplier, pembelian, penerimaan, stok gudang, dan stock opname.
- **Sistem Seduhan Jodi (menyusul):** setiap outlet membeli sendiri ke Yuli dan supplier lain, menyimpan stok di outlet, dan stoknya terpakai otomatis dari penjualan POS sesuai resep.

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

**Dalam scope (menyusul, sistem Seduhan Jodi):**
- Semua fitur di atas untuk lokasi outlet, dengan PO dibuat outlet dan disetujui manajemen Seduhan Jodi.
- Resep dan pemakaian stok otomatis dari penjualan POS.
- Transfer stok antar outlet.

**Di luar scope (non-goals):**
- Penjualan barang ke customer: area Distribution.
- Pembayaran ke supplier dan buku hutang: area Finance. Warehouse menyediakan data tagihan supplier.
- Produksi atau pengolahan barang: Yuli tidak memproduksi. Produksi di outlet Seduhan Jodi belum dikonfirmasi (glossary, "Produksi").
- Manajemen rak atau bin di dalam gudang, kecuali dibutuhkan (pertanyaan WH8).
- Integrasi otomatis antara sistem Yuli dan Seduhan Jodi: fase 2 (ADR-0010).
- Aplikasi khusus gudang di ponsel atau scanner: belum dibutuhkan (pertanyaan WH2).

## 4. Persona

| Persona | Sistem | Peran di area ini | Permukaan yang dipakai |
|---|---|---|---|
| Staf gudang Yuli (`GDG`) | Yuli | Penerimaan barang, stock opname, pencatatan barang rusak, cek kartu stok | `warehouse` |
| Purchasing Yuli (`PUR`) | Yuli | Master supplier dan harga beli, PO, retur pembelian, tagihan supplier | `warehouse` |
| Finance (`FNC`) | Keduanya | Memeriksa tagihan supplier dan nilai stok | `warehouse`, backoffice Seduhan Jodi |
| Owner (`OWN`) | Keduanya | Approval yang ditetapkan, memantau stok dan pembelian | `warehouse`, backoffice Seduhan Jodi |
| Admin sistem (`ADM`) | Keduanya | Master barang dan satuan, data awal | `warehouse`, backoffice Seduhan Jodi |
| Outlet manager (`OMG`) | Seduhan Jodi | PO outlet, penerimaan, opname, waste di outletnya | Backoffice Seduhan Jodi |

Siapa di Yuli yang mengelola master barang (purchasing, admin, atau staf gudang) masih terbuka (pertanyaan WH5, personas P6).

## 5. Peta Fitur

| Kode fitur | Fitur | Deskripsi singkat | Sistem | Prioritas | Fase | PRD fitur | Pemilik | Status |
|---|---|---|---|---|---|---|---|---|
| `ITM` | Barang dan satuan | Master barang, tipe barang, satuan, konversi satuan, stok minimum | Keduanya | Must | 1 | [features/item](./features/item/prd.md) | - | Direncanakan |
| `SUP` | Supplier | Master supplier, mapping barang supplier, harga beli terakhir, penanda partner terhubung | Keduanya | Must | 1 | [features/supplier](./features/supplier/prd.md) | - | Direncanakan |
| `PRC` | Purchase order | Pembuatan PO, approval, status PO, pembatalan | Keduanya | Must | 1 | [features/purchase-order](./features/purchase-order/prd.md) | - | Direncanakan |
| `RCV` | Penerimaan barang | Penerimaan dari PO atau tanpa PO, penerimaan sebagian, selisih | Keduanya | Must | 1 | [features/goods-receipt](./features/goods-receipt/prd.md) | - | Direncanakan |
| `STK` | Stok dan kartu stok | Saldo stok per lokasi, mutasi stok, kartu stok, peringatan stok minimum | Keduanya | Must | 1 | [features/stock](./features/stock/prd.md) | - | Direncanakan |
| `OPN` | Stock opname | Penghitungan fisik, selisih, finalisasi, opname awal untuk saldo awal | Keduanya | Must | 1 | [features/stock-count](./features/stock-count/prd.md) | - | Direncanakan |
| `ADJ` | Penyesuaian stok dan waste | Koreksi stok dengan alasan dan approval, pencatatan barang rusak atau terbuang | Keduanya | Must | 1 | [features/stock-adjustment](./features/stock-adjustment/prd.md) | - | Direncanakan |
| `SIN` | Tagihan supplier | Pencatatan tagihan supplier, pencocokan dengan PO dan penerimaan, diteruskan ke Finance | Keduanya | Should | 1 | [features/supplier-invoice](./features/supplier-invoice/prd.md) | - | Direncanakan |
| `RTN` | Retur pembelian | Pengembalian barang ke supplier dan dampaknya ke stok dan tagihan | Keduanya | Could | 1 | [features/purchase-return](./features/purchase-return/prd.md) | - | Direncanakan |
| `RCP` | Resep | Resep menu dan takaran, dasar pemakaian stok dari penjualan POS | Seduhan Jodi | Must | SJ | [features/recipe](./features/recipe/prd.md) | - | Direncanakan |
| `TRF` | Transfer stok | Pemindahan barang antar outlet Seduhan Jodi | Seduhan Jodi | Could | SJ | [features/stock-transfer](./features/stock-transfer/prd.md) | - | Direncanakan |

Fase: **1** = sistem Yuli, **SJ** = sistem Seduhan Jodi (urutan area di sistem Seduhan Jodi belum ditentukan). Prioritas `RTN` dan `SIN` bergantung pada pertanyaan WH11 dan WH12.

## 6. Alur Utama Area (Sistem Yuli)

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
2. Purchasing membuat PO berdasarkan stok minimum atau kebutuhan penjualan, lalu PO disetujui sesuai aturan approval Yuli (pertanyaan WH5).
3. Barang datang: staf gudang mencatat penerimaan sesuai fisik. Stok gudang bertambah.
4. Tagihan supplier dicatat dan dicocokkan dengan PO dan penerimaan, lalu diteruskan ke Finance sebagai hutang.
5. Barang keluar saat dikirim ke customer (area Distribution).
6. Stock opname berkala menyesuaikan stok sistem dengan stok fisik.

Alur untuk outlet Seduhan Jodi ditulis saat sistem Seduhan Jodi dikerjakan. Alur lintas area ada di [integrations.md](../integrations.md) bagian 5.

## 7. Aturan Lintas Fitur

### 7.1 Business Rules Area

| ID | Aturan | Contoh |
|---|---|---|
| BR-WH-001 | Stok disimpan dan dihitung dalam **satuan dasar** barang. Satuan lain (satuan beli, satuan jual) dikonversi dengan faktor konversi ke satuan dasar. | Satuan dasar susu UHT = ml. Beli 2 karton dengan konversi 1 karton = 12.000 ml, stok bertambah 24.000 ml. |
| BR-WH-002 | Setiap perubahan stok dicatat sebagai **mutasi stok** yang merujuk dokumen sumbernya (penerimaan, pengiriman, opname, penyesuaian, waste, retur). Saldo stok adalah jumlah semua mutasi di lokasi itu. Mutasi tidak diedit atau dihapus. | Saldo 10.000 ml, penerimaan +24.000 ml, pengiriman −6.000 ml: saldo 28.000 ml. |
| BR-WH-003 | Dokumen yang sudah berdampak ke stok tidak bisa diedit. Koreksi memakai dokumen pembalik atau penyesuaian (BR-SYS-005). | Penerimaan tercatat 25 karton padahal 24: dibuat penyesuaian −1 karton dengan alasan, bukan mengedit penerimaan. |
| BR-WH-004 | Stok dihitung **per lokasi**. Di sistem Yuli satu lokasi (gudang). Di sistem Seduhan Jodi setiap outlet satu lokasi. | |
| BR-WH-005 | Kode barang unik dalam satu company. Barang yang sudah punya mutasi stok tidak bisa dihapus, hanya dinonaktifkan. Barang nonaktif tidak bisa dipakai di dokumen baru. | |
| BR-WH-006 | Nilai stok dan HPP dihitung dengan **satu metode valuasi per sistem**. Metodenya belum ditetapkan (glossary G9). | |
| BR-WH-007 | Jumlah barang memakai desimal dengan 4 angka di belakang koma. Harga dan nilai uang memakai bilangan bulat rupiah (rule `money-precision.md`). | 0,2500 kg; Rp12.500 |
| BR-WH-008 | Dokumen pembelian (PO, penerimaan, retur, tagihan) dan dokumen stok (opname, penyesuaian) punya **nomor otomatis** yang unik per sistem. Formatnya ditetapkan di PRD fitur. | |
| BR-WH-009 | Dokumen yang kelak terhubung ke sistem lain (PO, penerimaan barang, tagihan supplier) punya kolom **referensi eksternal**, dan supplier punya penanda **partner terhubung** (ADR-0010). Di fase awal diisi manual dan bersifat opsional. | PO Seduhan Jodi ke Yuli menyimpan nomor sales order Yuli sebagai referensi eksternal. |
| BR-WH-010 | Penyesuaian stok di luar stock opname wajib punya alasan dan approval. Siapa yang menyetujui ditetapkan per sistem (pertanyaan WH6). | |
| BR-WH-011 | Stok tidak boleh menjadi minus akibat dokumen yang dibuat di aplikasi web (pengiriman, penyesuaian, retur) kecuali kebijakan sistem mengizinkan (pertanyaan WH7). Pemakaian stok dari penjualan POS Seduhan Jodi tetap boleh membuat stok minus (BR-SYS-007). | |

### 7.2 Non-Functional Requirements Area

| ID | Kategori | Requirement |
|---|---|---|
| NFR-WH-001 | Akses | Semua fitur dipakai lewat aplikasi web di browser PC, laptop, atau tablet. Layar penerimaan barang dan stock opname tetap bisa dipakai di tablet. |
| NFR-WH-002 | Offline | Tidak ada mode offline. Saat koneksi putus, aplikasi menampilkan status koneksi, dan isian form yang belum tersimpan tidak hilang. |
| NFR-WH-003 | Keamanan | Data dibatasi company dan lokasi dari sesi login. Outlet manager Seduhan Jodi hanya melihat lokasi outletnya (rule `multi-outlet.md`). |
| NFR-WH-004 | Audit | Approval, pembatalan dokumen, penyesuaian stok, perubahan harga beli, dan perubahan konversi satuan tercatat dengan pelaku, waktu, dan nilai sebelum dan sesudah. |
| NFR-WH-005 | Konsistensi | Saldo stok selalu sama dengan jumlah mutasinya. Dokumen yang menambah atau mengurangi stok tersimpan bersama mutasinya dalam satu transaksi database. |
| NFR-WH-006 | Performa | Daftar barang, daftar stok, dan kartu stok memakai pagination dan filter dari server. Target waktu muat ditetapkan saat data volume diketahui (pertanyaan WH1). |
| NFR-WH-007 | Data awal | Barang, supplier, dan saldo awal stok bisa diimpor dari file template, atau diinput manual (pertanyaan WH14). |

### 7.3 Matriks Role (Ringkas, Sistem Yuli)

✅ boleh, ❌ tidak, 🔐 perlu approval, ❓ belum dikonfirmasi. Detail per aksi ada di PRD fitur.

| Fitur | Staf gudang | Purchasing | Finance | Admin sistem | Owner |
|---|---|---|---|---|---|
| Barang dan satuan | Lihat | ❓ | Lihat | ✅ | ✅ |
| Supplier | Lihat | ✅ | Lihat | ✅ | ✅ |
| Purchase order | Lihat | 🔐 | Lihat | ❌ | ✅ (approver ❓) |
| Penerimaan barang | ✅ | ✅ | Lihat | ❌ | ✅ |
| Stok dan kartu stok | ✅ | ✅ | ✅ | ✅ | ✅ |
| Stock opname | ✅ | Lihat | Lihat | ❌ | ✅ (finalisasi ❓) |
| Penyesuaian stok dan waste | 🔐 | 🔐 | Lihat | ❌ | ✅ |
| Tagihan supplier | ❌ | ❓ | ❓ | ❌ | ✅ |
| Retur pembelian | ✅ | 🔐 | Lihat | ❌ | ✅ |

Matriks untuk sistem Seduhan Jodi ditulis saat sistem itu dikerjakan.

## 8. Data dan Integrasi

### 8.1 Entitas Utama Area

| Entitas | Pemilik (fitur/modul) | Scope | Keterangan |
|---|---|---|---|
| Barang (`inventory.items`) | `ITM` / `inventory` | Company | Tipe barang, satuan dasar, stok minimum, status aktif |
| Satuan dan konversi (`inventory.uoms`) | `ITM` / `inventory` | Company | Faktor konversi ke satuan dasar, desimal 4 angka |
| Lokasi (`inventory.locations`) | Office (`org`), dipakai `inventory` | Company | Gudang Yuli, atau outlet Seduhan Jodi |
| Saldo stok (`inventory.stock_balances`) | `STK` / `inventory` | Company + lokasi | Hasil penjumlahan mutasi |
| Mutasi stok (`inventory.stock_movements`) | `STK` / `inventory` | Company + lokasi | Append-only, merujuk dokumen sumber |
| Stock opname (`inventory.stock_counts`) | `OPN` / `inventory` | Company + lokasi | |
| Penyesuaian stok dan waste | `ADJ` / `inventory` | Company + lokasi | |
| Supplier (`procurement.suppliers`) | `SUP` / `procurement` | Company | Penanda partner terhubung |
| Mapping barang supplier (`procurement.supplier_items`) | `SUP` / `procurement` | Company | Kode barang di supplier, satuan beli, konversi, harga beli terakhir |
| Purchase order (`procurement.purchase_orders`) | `PRC` / `procurement` | Company + lokasi tujuan | Referensi eksternal |
| Penerimaan barang (`procurement.goods_receipts`) | `RCV` / `procurement` | Company + lokasi | Referensi eksternal |
| Retur pembelian (`procurement.purchase_returns`) | `RTN` / `procurement` | Company + lokasi | |
| Tagihan supplier (`procurement.supplier_invoices`) | `SIN` / `procurement` | Company | Referensi eksternal |
| Resep (`inventory.recipes`) | `RCP` / `inventory` | Company | Hanya sistem Seduhan Jodi |

### 8.2 Integrasi dengan Area Lain

Nama event masih usulan (lihat [integrations.md](../integrations.md)).

| Event | Arah | Area lawan | Keterangan |
|---|---|---|---|
| `procurement.purchase_order_approved` | Terbit | Fase 2: sistem lain | Sumber integrasi PO Seduhan Jodi ke Yuli |
| `procurement.goods_received` | Terbit | Finance | Persediaan bertambah (alur 5.1) |
| `procurement.supplier_invoice_recorded` | Terbit | Finance | Hutang supplier (alur 5.1) |
| `inventory.stock_count_finalized`, `inventory.stock_adjusted`, `inventory.waste_recorded` | Terbit | Finance | Selisih persediaan dan beban waste (alur 5.3) |
| `distribution.shipment_dispatched` | Konsumsi | Distribution (Yuli) | Stok gudang berkurang saat pengiriman (alur 6.1) |
| `sales.order_paid` | Konsumsi | POS (Seduhan Jodi) | Pemakaian stok sesuai resep (alur 4.1) |
| `inventory.stock_consumed` | Terbit | Finance (Seduhan Jodi) | Jurnal HPP (alur 4.1) |

### 8.3 Integrasi Eksternal

| Sistem | Tujuan | Fitur terkait |
|---|---|---|
| Sistem Seduhan Jodi / sistem Yuli | Fase 2: PO, pengiriman, dan tagihan antar sistem lewat API atau webhook | `PRC`, `RCV`, `SIN` |

Tidak ada integrasi eksternal di fase 1.

## 9. Fase Rilis

| Fase | Fitur | Target | Catatan |
|---|---|---|---|
| 1 (sistem Yuli) | `ITM`, `SUP`, `PRC`, `RCV`, `STK`, `OPN`, `ADJ`, lalu `SIN` dan `RTN` | Belum ditentukan | Dikerjakan bersama area Distribution dan Office sistem Yuli |
| SJ (sistem Seduhan Jodi) | Fitur fase 1 untuk lokasi outlet, ditambah `RCP` dan `TRF` | Belum ditentukan | Bergantung urutan area di sistem Seduhan Jodi |
| 2 (integrasi) | `PRC`, `RCV`, `SIN` terhubung antar sistem | Belum ditentukan | Lewat ADR integrasi |

## 10. Dependensi dan Risiko Area

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | Office sistem Yuli (company, gudang, user, role) harus ada sebelum Warehouse | Warehouse tidak bisa dipakai tanpa login dan lokasi | Office dikerjakan lebih dulu atau bersamaan |
| Dependensi | Distribution memakai stok dari Warehouse | Pengiriman tidak bisa mengurangi stok tanpa `STK` | `ITM` dan `STK` didahulukan |
| Dependensi | Metode valuasi (G9) menentukan nilai stok dan HPP | Laporan nilai stok dan HPP tertunda | Konfirmasi ke owner sebelum PRD fitur `STK` difinalkan |
| Risiko | Konversi satuan salah diatur | Stok dan nilai stok salah sejak awal | Validasi konversi saat input, audit perubahan konversi, konversi tidak bisa diubah setelah barang punya mutasi tanpa approval |
| Risiko | Data awal tidak akurat | Selisih besar di opname pertama | Opname awal sebagai saldo awal, dilakukan tepat sebelum go-live |
| Risiko | Volume barang dan transaksi belum diketahui | Desain layar dan performa tidak sesuai | Tanyakan volume (WH1) sebelum PRD fitur |

## 11. Pertanyaan Terbuka Tingkat Area

Pertanyaan yang sudah ada di glossary tidak diulang: tipe barang (G7), batch dan kadaluarsa (G8), metode valuasi (G9), PPN (G10), dan penanganan barang rusak saat pengiriman (G18).

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| WH1 | Berapa perkiraan jumlah barang (SKU) Yuli, jumlah supplier, dan jumlah PO serta pengiriman per hari? | Manajemen Yuli | Terbuka | |
| WH2 | Apakah gudang Yuli memakai barcode, atau staf gudang perlu bekerja dengan ponsel atau scanner sambil di gudang? | Manajemen Yuli | Terbuka | |
| WH3 | Apakah barang Yuli dikelompokkan dalam kategori (misalnya kopi, susu, sirup, kemasan)? | Manajemen Yuli | Terbuka | |
| WH4 | Apakah Yuli membeli dan menjual dalam satuan berbeda (misalnya beli per karton, jual per pcs atau per karton)? | Manajemen Yuli | Terbuka | |
| WH5 | Siapa di Yuli yang membuat PO, mengelola master barang, dan menyetujui PO? Apakah ada batas nilai PO yang butuh approval owner? | Owner, manajemen Yuli | Terbuka | |
| WH6 | Siapa yang menyetujui penyesuaian stok dan pencatatan barang rusak di Yuli? | Owner, manajemen Yuli | Terbuka | |
| WH7 | Apakah stok gudang Yuli boleh minus (misalnya barang dikirim sebelum penerimaan dari supplier dicatat)? | Manajemen Yuli | Terbuka | |
| WH8 | Apakah perlu mencatat posisi barang di rak atau area gudang? | Manajemen Yuli | Terbuka | |
| WH9 | Seberapa sering stock opname dilakukan? Apakah gudang berhenti beroperasi selama opname, atau opname dilakukan per kelompok barang? | Manajemen Yuli | Terbuka | |
| WH10 | Apakah penerimaan barang tanpa PO diperbolehkan? | Manajemen Yuli | Terbuka | |
| WH11 | Apakah retur ke supplier sering terjadi? Bagaimana penyelesaiannya: potong tagihan, barang diganti, atau uang kembali? | Manajemen Yuli | Terbuka | |
| WH12 | Siapa yang mencatat tagihan supplier, purchasing atau finance? Apakah tagihan dicocokkan dengan PO dan penerimaan sebelum dibayar? | Manajemen Yuli, finance | Terbuka | |
| WH13 | Apakah ada pembelian dengan uang muka atau termin ke supplier? | Finance Yuli | Terbuka | |
| WH14 | Data awal: kira-kira berapa barang dan supplier yang harus diinput, dan apakah sudah ada dalam bentuk Excel? | Manajemen Yuli | Terbuka | |
| WH15 | Apakah harga beli dari satu supplier bisa berbeda per pembelian, dan perlu riwayat harga beli? | Manajemen Yuli | Terbuka | |
