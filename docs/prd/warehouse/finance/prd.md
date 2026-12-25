# PRD Global: Finance (Sistem Warehouse)

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Finance |
| **Kode ID** | `WRH-FIN` (sistem `WRH`, area `FIN`) |
| **Permukaan (app)** | `warehouse` (web) |
| **Modul backend** | `finance` |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik area** | Developer sistem warehouse (ADR-0011) |
| **Approver (client)** | Owner, finance Yuli |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2026-12-25 |
| **Dokumen terkait** | [Index sistem warehouse](../README.md), [Overview produk](../../overview.md), [Glossary bagian 10](../../glossary.md#10-finance), [Persona](../../personas.md), [Integrasi](../../integrations.md), spek modul [finance](../../../architecture/modules/finance.md), [inventory](../../../architecture/modules/inventory.md), dan [procurement](../../../architecture/modules/procurement.md), [PRD Inventory](../inventory/prd.md), [PRD Distribution](../distribution/prd.md) |

> PRD global berisi gambaran area Finance di sistem warehouse dan aturan yang berlaku di semua fiturnya. Perilaku modul yang sama di kedua sistem ada di [spek modul `finance`](../../../architecture/modules/finance.md). Detail per fitur ditulis di `features/<fitur>/prd.md`.

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal: scope fase 1 (G13), COA template, jurnal otomatis langsung terposting, approval owner untuk pembayaran keluar dan tutup buku, saldo awal per dokumen, laporan dasar |

---

## 1. Latar Belakang dan Masalah

Area Finance adalah pembukuan Yuli. Semua area lain menyerahkan uang dan nilai ke sini: penerimaan dan tagihan supplier, uang muka dan termin (Inventory), invoice dan retur penjualan (Distribution), serta setiap perubahan nilai stok. Finance mencatat hutang, piutang, pembayaran, dan jurnal, lalu menyusun laporan laba rugi dan neraca.

Area ini masuk **fase 1** karena pembayaran supplier dan customer hanya dicatat di Finance (INV13, PRD Distribution BR-WRH-DST-011). Tanpa Finance, tagihan dan invoice tidak bisa diselesaikan di sistem.

Cara pembukuan Yuli saat ini (software akuntansi, Excel, atau akuntan luar) belum diketahui (pertanyaan FIN1).

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| Tanpa input ulang | Jurnal pembelian, penjualan, dan stok yang dibuat otomatis dari event | 100% |
| Tutup buku tepat waktu | Hari kerja setelah akhir bulan sampai periode ditutup | Ditetapkan owner |
| Hutang dan piutang terkendali | Hutang terlambat bayar dan piutang lewat 60 hari terlihat di laporan umur | Ya |
| Angka konsisten | Selisih saldo persediaan Finance vs nilai stok Inventory | Rp0 |

## 3. Scope dan Non-Goals

**Dalam scope (fase 1):**
- COA dari template perusahaan dagang, bisa diubah, dan pemetaan akun otomatis.
- Jurnal otomatis dari event Inventory, Procurement, dan Distribution; jurnal manual dan pembalik.
- Periode bulanan dan tutup buku.
- Rekening kas dan bank, transfer antar rekening, kas masuk dan keluar lain (misalnya biaya sewa, listrik).
- Hutang supplier: item per termin dan uang muka, kredit supplier dari retur, pembayaran keluar dengan approval owner.
- Piutang customer: item per invoice, pembayaran masuk, deposit customer.
- Saldo awal per akun dan hutang/piutang per dokumen.
- Laporan: laba rugi, neraca, neraca saldo, buku besar, umur hutang dan piutang, arus kas sederhana.
- Rekonsiliasi bank (Should).

**Di luar scope (non-goals):**
- Aset tetap dan penyusutan: fase 2 (G13). Sementara dicatat lewat jurnal manual.
- Anggaran dan perbandingan realisasi: fase 2.
- Pajak (PPN masukan dan keluaran, laporan pajak): menunggu G10. Struktur akun disiapkan.
- Payroll: HRIS sistem cafe melayani kedua company (overview); jurnal gaji Yuli dicatat manual sampai integrasi HRIS ditentukan (pertanyaan FIN5).
- Laporan gabungan owner dengan sistem cafe: fase 2 (ADR-0010).
- Integrasi otomatis dengan internet banking: belum di fase 1.

## 4. Persona

| Persona | Peran di area ini | Permukaan yang dipakai |
|---|---|---|
| Finance (`FNC`) | Pembayaran, penerimaan, jurnal manual, rekonsiliasi, menyiapkan tutup buku, laporan | `warehouse` |
| Owner (`OWN`) | Menyetujui pembayaran keluar, menutup dan membuka kembali periode, membaca laporan | `warehouse` |
| Purchasing (`PUR`) | Melihat status bayar tagihan supplier | `warehouse` |
| Admin penjualan (`SLS`) | Melihat status bayar invoice dan piutang customer | `warehouse` |
| Admin sistem (`ADM`) | Tidak mengelola data Finance | - |

## 5. Peta Fitur

| Kode fitur | Fitur | Deskripsi singkat | Modul | Prioritas | Fase | PRD fitur | Pemilik | Status |
|---|---|---|---|---|---|---|---|---|
| `ACC` | Akun dan pemetaan | COA template, akun bertingkat, pemetaan akun otomatis | `finance` | Must | 1 | [features/account](./features/account/prd.md) | - | Direncanakan |
| `JNL` | Jurnal dan buku besar | Jurnal otomatis dari event, jurnal manual dan pembalik, antrean perlu tindakan | `finance` | Must | 1 | [features/journal](./features/journal/prd.md) | - | Direncanakan |
| `PER` | Periode dan tutup buku | Periode bulanan, tutup buku, buka kembali | `finance` | Must | 1 | [features/period](./features/period/prd.md) | - | Direncanakan |
| `CSH` | Kas dan bank | Rekening, mutasi, transfer, kas masuk dan keluar lain | `finance` | Must | 1 | [features/cash-bank](./features/cash-bank/prd.md) | - | Direncanakan |
| `PAY` | Hutang dan pembayaran keluar | Item hutang termin dan uang muka, kredit supplier, pembayaran dengan approval owner | `finance` | Must | 1 | [features/payable](./features/payable/prd.md) | - | Direncanakan |
| `COL` | Piutang dan pembayaran masuk | Item piutang, alokasi pembayaran, deposit customer | `finance` | Must | 1 | [features/receivable](./features/receivable/prd.md) | - | Direncanakan |
| `OPB` | Saldo awal | Saldo akun, hutang dan piutang per dokumen, cocok dengan opname awal | `finance` | Must | 1 | [features/opening-balance](./features/opening-balance/prd.md) | - | Direncanakan |
| `RPT` | Laporan keuangan | Laba rugi, neraca, neraca saldo, buku besar, umur hutang dan piutang, arus kas sederhana | `finance` | Must | 1 | [features/financial-report](./features/financial-report/prd.md) | - | Direncanakan |
| `BRC` | Rekonsiliasi bank | Impor mutasi bank, pencocokan dengan mutasi sistem | `finance` | Should | 1 | [features/bank-reconciliation](./features/bank-reconciliation/prd.md) | - | Direncanakan |
| `TAX` | Pajak | PPN masukan dan keluaran, laporan pajak | `finance` | Could | Menunggu G10 | [features/tax](./features/tax/prd.md) | - | Direncanakan |
| `FXA` | Aset tetap | Daftar aset, penyusutan otomatis | `finance` | Could | 2 | [features/fixed-asset](./features/fixed-asset/prd.md) | - | Direncanakan |
| `BGT` | Anggaran | Anggaran per akun dan realisasi | `finance` | Won't (fase 1) | 2 | [features/budget](./features/budget/prd.md) | - | Direncanakan |

Kode fitur dipakai di ID requirement `FR-WRH-FIN-<FITUR>-NNN`.

## 6. Alur Utama Area

```mermaid
flowchart LR
    subgraph Sumber
        RCV[Penerimaan barang]
        SIN[Tagihan supplier]
        RTN[Retur pembelian]
        STK[Mutasi stok]
        SIV[Invoice penjualan]
        SRT[Retur penjualan]
    end
    Sumber -- event --> JNL[Jurnal otomatis]
    SIN -- termin, uang muka --> PAY[Hutang]
    RTN -- nota retur --> PAY
    SIV --> COL[Piutang]
    SRT --> COL
    PAY -- approval owner --> CSH[Kas dan bank]
    COL -- pembayaran masuk --> CSH
    CSH --> JNL
    MAN[Jurnal manual] --> JNL
    JNL --> RPT[Laporan]
    JNL --> PER[Tutup buku bulanan oleh owner]
```

1. Setiap event dari Inventory, Procurement, dan Distribution menjadi jurnal otomatis yang langsung terposting, memakai pemetaan akun.
2. Tagihan supplier membentuk item hutang per termin; uang muka PO membentuk item hutang uang muka. Finance menyiapkan pembayaran, owner menyetujui, finance mencatat bayar.
3. Invoice penjualan membentuk item piutang. Finance mencatat pembayaran masuk dan mengalokasikannya.
4. Biaya lain (sewa, listrik, gaji) dicatat sebagai kas keluar atau jurnal manual.
5. Akhir bulan: finance memeriksa antrean perlu tindakan dan rekonsiliasi, owner menutup buku.

## 7. Aturan Lintas Fitur

### 7.1 Business Rules Area

| ID | Aturan | Contoh |
|---|---|---|
| BR-WRH-FIN-001 | COA awal memakai **template perusahaan dagang** yang disediakan sistem (BR-WRH-FIN-010), bisa diubah finance. Jika Yuli punya COA dari akuntan, template diganti dengan impor sebelum saldo awal diposting. | |
| BR-WRH-FIN-002 | Jurnal otomatis **langsung terposting** (BR-CORE-FINANCE-008). Pemetaan event ke jurnal mengikuti tabel bagian 7.4. | |
| BR-WRH-FIN-003 | Jurnal manual dicatat finance **tanpa approval** (konfigurasi BR-CORE-FINANCE-009), tercatat di audit, dan tampil di laporan jurnal manual untuk owner. | |
| BR-WRH-FIN-004 | **Pembayaran keluar wajib disetujui owner** sebelum dicatat dibayar (konfigurasi BR-CORE-FINANCE-021). Di role bawaan hanya Owner yang memegang `finance.payment.approve`. | |
| BR-WRH-FIN-005 | **Pembayaran masuk tanpa approval** (BR-CORE-FINANCE-026). | |
| BR-WRH-FIN-006 | **Tutup buku dan buka kembali periode hanya oleh owner**; finance menyiapkan (memeriksa antrean perlu tindakan, jurnal manual draft, dan rekonsiliasi). | |
| BR-WRH-FIN-007 | Saldo awal diinput per akun dan hutang/piutang per dokumen, umumnya lewat impor template, dan harus cocok dengan nilai stok opname awal (BR-CORE-FINANCE-028 sampai 030). Tanggal saldo awal = tanggal go-live. | |
| BR-WRH-FIN-008 | **PPN tidak aktif** sampai status PKP Yuli diketahui (G10). Akun PPN masukan dan keluaran tetap ada di template supaya bisa langsung dipakai. | |
| BR-WRH-FIN-009 | Selisih di akun **clearing** (barang diterima belum ditagih, selisih harga beli, retur pembelian) diperiksa finance sebelum tutup buku lewat laporan saldo clearing per dokumen. | Penerimaan bulan Januari yang belum ditagih tetap bersaldo di "barang diterima belum ditagih"; itu wajar dan tampil per penerimaan. |

### 7.2 COA Template (Ringkas)

| Kode | Akun | Tipe |
|---|---|---|
| 1-1100 | Kas | asset |
| 1-1200 | Bank (satu akun detail per rekening) | asset |
| 1-1300 | Persediaan barang dagang | asset |
| 1-1400 | Piutang usaha | asset |
| 1-1410 | Piutang supplier (retur uang kembali) | asset |
| 1-1500 | Uang muka pembelian | asset |
| 1-1600 | PPN masukan | asset |
| 2-1100 | Hutang usaha | liability |
| 2-1200 | Barang diterima belum ditagih | liability |
| 2-1300 | Deposit customer | liability |
| 2-1400 | PPN keluaran | liability |
| 2-1900 | Clearing retur pembelian | liability |
| 3-1000 | Modal | equity |
| 3-2000 | Laba ditahan | equity |
| 3-9000 | Ekuitas saldo awal | equity |
| 4-1000 | Penjualan | revenue |
| 4-1100 | Retur penjualan | revenue (pengurang) |
| 4-2000 | Pendapatan ongkos kirim | revenue |
| 5-1000 | Harga pokok penjualan | cogs |
| 5-1100 | Selisih harga beli | cogs |
| 5-1200 | Selisih persediaan (opname dan penyesuaian) | cogs |
| 5-1300 | Beban barang rusak (waste) | cogs |
| 6-1000 | Beban operasional (gaji, sewa, listrik, dll.) | expense |
| 6-2000 | Beban ongkos kirim pembelian | expense |

Daftar lengkap dan kodenya ditetapkan di PRD fitur `ACC` dan bisa disesuaikan dengan akuntan Yuli.

### 7.3 Non-Functional Requirements Area

| ID | Kategori | Requirement |
|---|---|---|
| NFR-WRH-FIN-001 | Akses | Dipakai di PC atau laptop (layar lebar), tabel padat dengan filter, pencarian, dan ekspor Excel (persona finance). |
| NFR-WRH-FIN-002 | Penelusuran | Setiap angka di laporan bisa ditelusuri ke buku besar, jurnal, dan dokumen sumbernya. |
| NFR-WRH-FIN-003 | Keamanan | Data Finance hanya untuk pemegang permission `finance.*`. Purchasing dan admin penjualan hanya melihat status bayar dokumennya sendiri lewat area masing-masing. |
| NFR-WRH-FIN-004 | Audit | Mengikuti NFR-CORE-FINANCE-004. |
| NFR-WRH-FIN-005 | Konsistensi | Jurnal otomatis muncul dalam < 10 detik setelah dokumen sumber tersimpan (BR-SYS-002). Antrean perlu tindakan tampil di dashboard finance. |
| NFR-WRH-FIN-006 | Performa | Laporan laba rugi dan neraca satu tahun tampil dalam < 5 detik pada volume yang ditetapkan setelah DST1 dan INV1. |

### 7.4 Pemetaan Event ke Jurnal (Sistem Warehouse)

Nama akun mengikuti COA template; akun sebenarnya dari pemetaan akun (BR-CORE-FINANCE-004). Nilai stok dari event `inventory.stock_moved`.

| Event / jenis mutasi | Debit | Kredit |
|---|---|---|
| `procurement.goods_received` | Persediaan (nilai beli) | Barang diterima belum ditagih |
| `procurement.goods_receipt_cancelled` | Barang diterima belum ditagih | Persediaan |
| `procurement.supplier_invoice_posted` | Barang diterima belum ditagih (jumlah × harga PO); Selisih harga beli (selisih harga); Beban ongkos kirim pembelian (biaya tambahan); PPN masukan (jika aktif) | Uang muka pembelian (uang muka dipotong); Hutang usaha (total tagihan) |
| `inventory.stock_moved` `cost_adjustment` | Persediaan (bagian di stok, BR-CORE-INVENTORY-058) | Selisih harga beli |
| Pembayaran keluar `paid` (tagihan) | Hutang usaha | Kas / Bank |
| Pembayaran keluar `paid` (uang muka) | Uang muka pembelian | Kas / Bank |
| `procurement.purchase_return_dispatched` (nilai harga retur) | Hutang usaha (potong tagihan, sudah ditagih); Barang diterima belum ditagih (potong tagihan, belum ditagih); Piutang supplier (uang kembali); Clearing retur pembelian (ganti barang) | Clearing retur pembelian |
| `inventory.stock_moved` `purchase_return` (nilai rata-rata) | Clearing retur pembelian | Persediaan |
| `inventory.stock_moved` `goods_receipt` dari retur pengganti | Persediaan | Clearing retur pembelian |
| `inventory.stock_moved` `sales_issue` | Harga pokok penjualan | Persediaan |
| `distribution.sales_invoice_issued` | Piutang usaha | Penjualan; Pendapatan ongkos kirim; PPN keluaran (jika aktif) |
| `distribution.sales_invoice_cancelled` | Kebalikan invoice | |
| `distribution.sales_return_received` (harga jual) | Retur penjualan | Piutang usaha atau deposit customer |
| `inventory.stock_moved` `sales_return` | Persediaan | Harga pokok penjualan |
| Pembayaran masuk | Kas / Bank | Piutang usaha (dialokasikan); Deposit customer (kelebihan) |
| `inventory.stock_moved` `count_adjustment`, `adjustment` | Persediaan (plus) atau Selisih persediaan (minus) | Selisih persediaan (plus) atau Persediaan (minus) |
| `inventory.stock_moved` `waste` | Beban barang rusak | Persediaan |

Saldo akhir **Clearing retur pembelian** untuk satu retur yang sudah selesai (selisih harga retur vs nilai rata-rata, BR-CORE-INVENTORY-059) dipindahkan otomatis ke Selisih harga beli saat retur `closed`.

#### Contoh: pembelian susu dari PO sampai lunas

| Langkah | Debit | Kredit |
|---|---|---|
| Uang muka dibayar Rp3.240.000 | Uang muka pembelian 3.240.000 | Bank 3.240.000 |
| Penerimaan 48 `ktn` × Rp216.000 | Persediaan 10.368.000 | Barang diterima belum ditagih 10.368.000 |
| Tagihan: 48 × Rp218.000, ongkir Rp150.000, uang muka dipotong | Barang diterima belum ditagih 10.368.000; Selisih harga beli 96.000; Beban ongkir pembelian 150.000 | Uang muka pembelian 3.240.000; Hutang usaha 7.374.000 |
| Koreksi nilai stok (300 `pcs` masih di stok) | Persediaan 50.000 | Selisih harga beli 50.000 |
| Termin 1 dibayar | Hutang usaha 3.687.000 | Bank 3.687.000 |

Saldo setelah termin 1: Hutang usaha Rp3.687.000, Selisih harga beli Rp46.000 (debit), uang muka Rp0.

### 7.5 Matriks Role (Ringkas)

✅ boleh, ❌ tidak, 🔐 perlu approval.

| Fitur | Finance | Owner | Purchasing | Admin penjualan | Admin sistem |
|---|---|---|---|---|---|
| Akun dan pemetaan | ✅ | ✅ | ❌ | ❌ | ❌ |
| Jurnal dan buku besar | ✅ | ✅ | ❌ | ❌ | ❌ |
| Periode dan tutup buku | Siapkan | ✅ (tutup, buka kembali) | ❌ | ❌ | ❌ |
| Kas dan bank | ✅ | ✅ | ❌ | ❌ | ❌ |
| Hutang dan pembayaran keluar | 🔐 | ✅ (approver) | Lihat status bayar | ❌ | ❌ |
| Piutang dan pembayaran masuk | ✅ | ✅ | ❌ | Lihat status bayar | ❌ |
| Saldo awal | ✅ | ✅ | ❌ | ❌ | ❌ |
| Laporan keuangan | ✅ | ✅ | ❌ | ❌ | ❌ |

## 8. Data dan Integrasi

### 8.1 Entitas Utama Area

Semua entitas: [spek modul `finance`](../../../architecture/modules/finance.md) bagian 4. Berscope company; sistem warehouse tidak memakai dimensi outlet.

### 8.2 Integrasi dengan Area Lain

| Event | Arah | Area lawan | Keterangan |
|---|---|---|---|
| `procurement.*` (penerimaan, tagihan, uang muka, retur) | Konsumsi | Inventory | Tabel 7.4 |
| `inventory.stock_moved` | Konsumsi | Inventory | Tabel 7.4 |
| `distribution.sales_invoice_issued`, `distribution.sales_invoice_cancelled`, `distribution.sales_return_received` | Konsumsi | Distribution | Tabel 7.4 |
| `finance.payment_paid`, `finance.receipt_recorded` | Terbit | Inventory, Distribution | Status bayar dan notifikasi |

Status bayar dan saldo piutang (untuk batas kredit, BR-WRH-DST-004) dibaca modul lain lewat interface baca modul `finance`.

### 8.3 Integrasi Eksternal

| Sistem | Tujuan | Fitur terkait |
|---|---|---|
| File mutasi bank (CSV/Excel dari internet banking) | Rekonsiliasi bank, impor manual | `BRC` |
| Sistem cafe | Fase 2: pembayaran Seduhan Jodi ke Yuli sebagai draft penerimaan (alur 6.2) | `COL` |

## 9. Fase Rilis

| Fase | Fitur | Target | Catatan |
|---|---|---|---|
| 1 | `ACC`, `JNL`, `PER`, `CSH`, `PAY`, `COL`, `OPB`, `RPT`, lalu `BRC` | Belum ditentukan | Bersama Inventory dan Distribution |
| Setelah G10 | `TAX` | Belum ditentukan | Jika Yuli PKP |
| 2 | `FXA`, `BGT`, laporan gabungan owner | Belum ditentukan | |

## 10. Dependensi dan Risiko Area

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | Event dari Inventory, Procurement, dan Distribution dengan isi yang cukup untuk jurnal | Tinggi | Isi event disepakati di `docs/architecture/modules-and-events.md` sebelum implementasi |
| Dependensi | Opname awal (`OPN`) sebelum saldo awal Finance | Tinggi | Urutan go-live: opname awal, lalu saldo awal |
| Dependensi | Status PKP Yuli (G10) | Sedang | PPN sebagai konfigurasi |
| Risiko | COA template tidak sesuai kebiasaan akuntan Yuli | Laporan sulit dipakai | Impor COA akuntan sebelum go-live (pertanyaan FIN1) |
| Risiko | Pemetaan akun belum lengkap saat go-live | Jurnal tertahan di antrean | Pemetaan bawaan dari template; antrean perlu tindakan di dashboard |
| Risiko | Owner menjadi bottleneck pembayaran | Supplier terlambat dibayar | Daftar pembayaran menunggu persetujuan dengan jatuh tempo; wakil approver lewat permission |

## 11. Pertanyaan Terbuka Tingkat Area

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| FIN1 | Bagaimana pembukuan Yuli saat ini (software, Excel, akuntan luar)? Apakah sudah ada COA? | Owner, finance Yuli | Terbuka | |
| FIN2 | Rekening bank apa saja yang dipakai Yuli, dan apakah ada kas tunai di kantor? | Finance Yuli | Terbuka | |
| FIN3 | Apakah pembayaran ke supplier memakai giro atau cek mundur? | Finance Yuli | Terbuka | Jika ya, perlu status giro (diterbitkan, cair) |
| FIN4 | Kapan tanggal go-live dan saldo awal, dan apakah laporan keuangan terakhir tersedia sebagai acuan? | Owner | Terbuka | |
| FIN5 | Bagaimana jurnal gaji karyawan Yuli dicatat: manual dari HRIS sistem cafe, atau integrasi? | Owner | Terbuka | Fase 1: jurnal manual |
| FIN6 | Laporan apa yang biasa diminta owner selain laba rugi dan neraca? | Owner | Terbuka | |
