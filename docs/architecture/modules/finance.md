# Spek Modul Bersama: `finance` (Akun, Jurnal, Hutang, Piutang, Kas dan Bank)

| | |
|---|---|
| **Modul** | `packages/go-core/modules/finance` |
| **Kode ID** | `CORE-FINANCE` |
| **Dipakai oleh** | Sistem warehouse (`apps/warehouse-api`) dan sistem cafe (`apps/cafe-api`) |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik** | Bersama (ADR-0011): ditulis developer sistem warehouse, direview developer sistem cafe |
| **Terakhir diperbarui** | 2026-12-25 |
| **Dokumen terkait** | [ADR-0002](../adr/0002-go-modular-monolith.md), [ADR-0010](../adr/0010-separate-systems-per-management.md), [ADR-0013](../adr/0013-docs-per-system.md), [spek modul `inventory`](./inventory.md), [spek modul `procurement`](./procurement.md), rule `money-precision.md`, rule `go-events-outbox.md`, [Glossary bagian 10](../../prd/glossary.md#10-finance), [PRD Finance warehouse](../../prd/warehouse/finance/prd.md), [Integrasi](../../prd/integrations.md) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal: akun dan pemetaan akun, jurnal otomatis dan manual, periode dan tutup buku, kas dan bank, hutang dan pembayaran keluar, piutang dan pembayaran masuk, saldo awal |

---

## 1. Tujuan Dokumen

Spek ini berisi **perilaku modul `finance` yang sama di kedua sistem** (ADR-0013). Kebutuhan khusus satu sistem (misalnya rekonsiliasi dana ojol dan setoran kasir di sistem cafe) ditulis di PRD sistem itu. Perbedaan antar sistem menjadi opsi konfigurasi atau permission.

Setiap sistem punya pembukuan sendiri di databasenya (ADR-0010). Modul `finance` adalah **satu-satunya pemilik jurnal, hutang, piutang, dan pembayaran** (BR-SYS-001). Modul lain menerbitkan event; `finance` membuat jurnal dan saldo dari event itu.

## 2. Business Rules

### 2.1 Akun dan pemetaan akun

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-FINANCE-001 | **COA** milik satu company. Kode akun unik di dalam company. Setiap akun punya **tipe**: `asset`, `liability`, `equity`, `revenue`, `cogs`, `expense`, `other_income`, `other_expense`; saldo normal mengikuti tipe. | `1-1300 Persediaan` (asset, debit) |
| BR-CORE-FINANCE-002 | Akun tersusun bertingkat. Hanya akun **detail** (tanpa anak) yang bisa dipakai di jurnal; akun **induk** untuk penjumlahan laporan. | `1-1000 Aset lancar` (induk) > `1-1100 Kas` (detail) |
| BR-CORE-FINANCE-003 | Akun yang sudah dipakai di jurnal tidak bisa dihapus, tidak bisa diubah tipenya, dan tidak bisa diberi anak; akun hanya dinonaktifkan. Akun nonaktif tidak bisa dipakai di jurnal baru. | |
| BR-CORE-FINANCE-004 | **Pemetaan akun** menentukan akun untuk setiap kunci transaksi otomatis (misalnya `inventory.stock`, `procurement.grni`, `sales.revenue`). Pemetaan diatur pemegang permission, tidak dikunci di kode. | Kunci `inventory.waste_expense` → `6-2100 Beban barang rusak` |
| BR-CORE-FINANCE-005 | Event yang kunci akunnya belum dipetakan **tidak hilang**: masuk antrean "perlu tindakan" dan diproses ulang setelah pemetaan dilengkapi. | |

### 2.2 Jurnal

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-FINANCE-006 | Jurnal punya minimal dua baris, setiap baris satu akun detail dengan **debit atau kredit** (rupiah bulat, lebih dari 0, tidak keduanya). Total debit = total kredit. | |
| BR-CORE-FINANCE-007 | Jurnal menyimpan **tanggal transaksi** (tanggal kejadian bisnis), **tanggal posting**, dan **sumber** (modul, jenis dokumen, ID, nomor), sehingga laporan bisa ditelusuri sampai dokumen sumber. | |
| BR-CORE-FINANCE-008 | **Jurnal otomatis** dibuat dari event modul lain, langsung terposting, tepat sekali per event (BR-SYS-008). Jurnal otomatis tidak bisa diedit atau dibalik manual; koreksinya datang dari dokumen sumber (pembatalan atau dokumen pembalik). | |
| BR-CORE-FINANCE-009 | **Jurnal manual**: `draft` → `posted`. Apakah butuh approval adalah konfigurasi lewat permission `finance.journal.approve`. Jurnal manual terposting tidak bisa diedit; koreksinya dengan **jurnal pembalik** (baris yang sama dengan debit dan kredit ditukar) yang merujuk jurnal asal. | |
| BR-CORE-FINANCE-010 | Jurnal hanya bisa diposting ke **periode terbuka**. | |

### 2.3 Periode dan tutup buku

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-FINANCE-011 | Periode akuntansi **bulanan**, status `open` atau `closed`. | Januari 2027 = 2027-01-01 sampai 2027-01-31 |
| BR-CORE-FINANCE-012 | **Tutup buku** mengunci periode: tidak ada jurnal baru, pembalik, atau pembayaran bertanggal di periode itu. Syarat: tidak ada jurnal manual `draft` dan antrean "perlu tindakan" kosong untuk periode itu. Butuh permission `finance.period.close`. | |
| BR-CORE-FINANCE-013 | Event yang tanggal kejadiannya jatuh di periode tertutup diposting ke **hari pertama periode terbuka berikutnya**, dengan tanggal kejadian asli tetap tersimpan dan ditandai di laporan. | Penerimaan 31 Januari tercatat 3 Februari setelah Januari ditutup: jurnal bertanggal 1 Februari, tanggal kejadian 31 Januari. |
| BR-CORE-FINANCE-014 | Periode tertutup hanya bisa **dibuka kembali** oleh pemegang permission `finance.period.reopen`, dengan alasan; tercatat di audit. | |

### 2.4 Kas dan bank

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-FINANCE-015 | **Rekening kas dan bank** didaftarkan dengan nama, jenis (`cash`, `bank`), nomor rekening (untuk bank), dan satu akun detail COA. Satu akun COA hanya untuk satu rekening. | `BCA 123xxx` → `1-1210 Bank BCA` |
| BR-CORE-FINANCE-016 | Setiap uang masuk dan keluar tercatat sebagai **mutasi kas/bank** yang merujuk dokumennya (pembayaran keluar, pembayaran masuk, transfer antar rekening, kas masuk atau keluar lain). Saldo rekening = saldo akun COA-nya. | |
| BR-CORE-FINANCE-017 | **Transfer antar rekening** mencatat keluar di rekening asal dan masuk di rekening tujuan dalam satu jurnal. Mutasi yang membuat saldo rekening negatif diberi peringatan, tidak ditolak. | |

### 2.5 Hutang dan pembayaran keluar

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-FINANCE-018 | **Item hutang** dibuat dari event: setiap baris jadwal pembayaran tagihan supplier (`procurement.supplier_invoice_posted`) dan setiap uang muka PO (`procurement.purchase_order_approved`). Item menyimpan supplier, dokumen sumber, jatuh tempo, nominal, dan sisa. | Tagihan dua termin = dua item hutang. |
| BR-CORE-FINANCE-019 | **Nota retur** dari retur pembelian (`procurement.purchase_return_dispatched`, penyelesaian potong tagihan) menjadi **kredit supplier** yang bisa dipakai mengurangi item hutang supplier itu. Penyelesaian uang kembali menjadi **piutang supplier**. | |
| BR-CORE-FINANCE-020 | **Pembayaran keluar** untuk satu supplier dari satu rekening kas/bank, dialokasikan ke satu atau lebih item hutang (boleh sebagian), dan boleh memakai kredit supplier. Jumlah dibayar = total alokasi − kredit dipakai. | Item Rp3.687.000 + item Rp2.000.000, kredit Rp216.000: dibayar Rp5.471.000. |
| BR-CORE-FINANCE-021 | Status pembayaran keluar: `draft` → `pending_approval` → `approved` → `paid` (tanggal bayar, metode, nomor referensi), atau `rejected` / `cancelled` sebelum `paid`. Apakah butuh approval adalah konfigurasi lewat permission `finance.payment.approve`. Jurnal dibuat saat `paid`. | |
| BR-CORE-FINANCE-022 | Pembayaran uang muka dicatat ke akun **uang muka pembelian**; saat tagihan memotong uang muka (BR-CORE-PROCUREMENT-029), saldo uang muka berkurang. Uang muka yang dipotong melebihi uang muka yang sudah dibayar ditandai di laporan. | |
| BR-CORE-FINANCE-023 | Pembayaran `paid` yang salah dikoreksi dengan **pembatalan pembayaran**: jurnal pembalik dan sisa item hutang dikembalikan; hanya di periode terbuka. | |

### 2.6 Piutang dan pembayaran masuk

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-FINANCE-024 | **Item piutang** dibuat dari event invoice penjualan dan dikurangi oleh retur penjualan atau pembatalan invoice. Item menyimpan customer, dokumen sumber, jatuh tempo, nominal, dan sisa. | |
| BR-CORE-FINANCE-025 | **Pembayaran masuk** dari satu customer ke satu rekening kas/bank, dialokasikan ke satu atau lebih item piutang (boleh sebagian). Kelebihan bayar menjadi **deposit customer** yang bisa dialokasikan ke piutang berikutnya. | Transfer Rp7.000.000 untuk piutang Rp4.000.000 dan Rp2.500.000: deposit Rp500.000. |
| BR-CORE-FINANCE-026 | Apakah pembayaran masuk butuh approval adalah konfigurasi lewat permission. Jurnal dibuat saat pembayaran dicatat. Koreksinya dengan pembatalan pembayaran seperti BR-CORE-FINANCE-023. | |
| BR-CORE-FINANCE-027 | **Umur** hutang dan piutang dihitung dari jatuh tempo ke tanggal laporan: belum jatuh tempo, 1–30, 31–60, 61–90, lebih dari 90 hari. | |

### 2.7 Saldo awal

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-FINANCE-028 | **Saldo awal** dicatat sekali per sistem pada tanggal mulai, sebagai jurnal saldo awal yang seimbang (selisih ke akun ekuitas saldo awal yang ditunjuk). | |
| BR-CORE-FINANCE-029 | Hutang dan piutang awal diinput **per dokumen** (nomor, tanggal, jatuh tempo, sisa) sebagai item hutang dan piutang. Total per akun harus sama dengan saldo awal akun hutang dan piutang. | |
| BR-CORE-FINANCE-030 | Saldo awal akun persediaan harus sama dengan total nilai stok dari opname awal (BR-CORE-INVENTORY-052). Selisih menolak posting saldo awal. | Opname awal Rp185.400.000 = saldo awal `1-1300 Persediaan` Rp185.400.000. |

## 3. Non-Functional Requirements

| ID | Kategori | Requirement |
|---|---|---|
| NFR-CORE-FINANCE-001 | Presisi | Semua nilai uang `money.Money` (rupiah bulat) di Go dan `BIGINT` di PostgreSQL. Tidak ada `float`. Pembagian nilai (misalnya PPN) memakai aturan pembulatan yang ditulis di PRD sistem. |
| NFR-CORE-FINANCE-002 | Konsistensi | Jurnal dan perubahan item hutang/piutang serta mutasi kas/bank dari satu dokumen tersimpan dalam satu transaksi. Konsumen event idempoten (`processed_events`). |
| NFR-CORE-FINANCE-003 | Integritas | Pemeriksaan berkala: total debit = total kredit per periode, saldo rekening = saldo akunnya, total item hutang/piutang = saldo akun hutang/piutang. Selisih memberi peringatan ke tim teknis. |
| NFR-CORE-FINANCE-004 | Audit | Perubahan COA dan pemetaan akun, jurnal manual dan pembalik, approval dan pembatalan pembayaran, tutup dan buka kembali periode, serta saldo awal tercatat dengan pelaku, waktu, dan nilai sebelum dan sesudah. |
| NFR-CORE-FINANCE-005 | Scope | Semua query difilter `company_id` dari sesi login (rule `multi-outlet.md`). Dimensi outlet untuk sistem cafe ditambahkan di PRD sistem itu. |
| NFR-CORE-FINANCE-006 | Batas modul | Modul lain membaca status hutang, piutang, dan pembayaran lewat interface baca modul `finance`, tanpa join ke tabelnya. |

## 4. Data

| Entitas | Atribut kunci | Keterangan |
|---|---|---|
| Akun (`finance.accounts`) | `id`, `company_id`, `code`, `name`, `type`, `parent_id`, `is_postable`, `status` | Kode unik per company |
| Pemetaan akun (`finance.account_mappings`) | `company_id`, `key`, `account_id` | Kunci dari daftar yang didefinisikan modul |
| Periode (`finance.periods`) | `id`, `company_id`, `year`, `month`, `status`, `closed_by`, `closed_at` | |
| Jurnal (`finance.journal_entries`, `finance.journal_lines`) | Header: `id`, `company_id`, `number`, `entry_type` (`automatic`, `manual`, `reversal`, `opening`), `transaction_date`, `posting_date`, `period_id`, `source_module`, `source_type`, `source_id`, `source_number`, `reversal_of_id`, `status`, `memo`. Baris: `account_id`, `debit`, `credit`, `memo`, `partner_type`, `partner_id` | `partner_*` untuk supplier atau customer |
| Rekening kas/bank (`finance.cash_accounts`) | `id`, `company_id`, `name`, `kind`, `bank_account_no`, `account_id`, `status` | |
| Item hutang (`finance.payable_items`) | `id`, `company_id`, `supplier_id`, `source_type`, `source_id`, `source_number`, `due_date`, `amount`, `outstanding`, `kind` (`invoice`, `down_payment`, `opening`) | |
| Kredit supplier (`finance.supplier_credits`) | `id`, `company_id`, `supplier_id`, `source_id`, `amount`, `outstanding` | Dari nota retur |
| Pembayaran keluar (`finance.payments`, `finance.payment_allocations`) | Header: `id`, `company_id`, `number`, `supplier_id`, `cash_account_id`, `status`, `paid_at`, `method`, `reference`, `amount`, `approved_by`. Alokasi: `payable_item_id` atau `supplier_credit_id`, `amount` | |
| Item piutang (`finance.receivable_items`) | `id`, `company_id`, `customer_id`, `source_type`, `source_id`, `source_number`, `due_date`, `amount`, `outstanding`, `kind` | Juga piutang supplier dari retur uang kembali (`partner_type`) |
| Pembayaran masuk (`finance.receipts`, `finance.receipt_allocations`) | Header: `id`, `company_id`, `number`, `partner_type`, `partner_id`, `cash_account_id`, `received_at`, `method`, `reference`, `amount`, `status`. Alokasi: `receivable_item_id`, `amount` | |
| Deposit customer (`finance.customer_deposits`) | `id`, `company_id`, `customer_id`, `source_receipt_id`, `amount`, `outstanding` | |

## 5. Permission Modul `finance`

| Kode | Label |
|---|---|
| `finance.account.view` | Lihat COA |
| `finance.account.manage` | Kelola COA |
| `finance.account_mapping.manage` | Kelola pemetaan akun otomatis |
| `finance.journal.view` | Lihat jurnal dan buku besar |
| `finance.journal.manage` | Buat jurnal manual dan jurnal pembalik |
| `finance.journal.approve` | Posting jurnal manual yang butuh approval |
| `finance.period.close` | Tutup buku |
| `finance.period.reopen` | Buka kembali periode |
| `finance.cash_account.manage` | Kelola rekening kas/bank, transfer, kas masuk dan keluar lain |
| `finance.payable.view` | Lihat hutang dan kredit supplier |
| `finance.payment.manage` | Siapkan, ajukan, catat bayar, batalkan pembayaran keluar |
| `finance.payment.approve` | Setujui atau tolak pembayaran keluar |
| `finance.receivable.view` | Lihat piutang dan deposit customer |
| `finance.receipt.manage` | Catat dan batalkan pembayaran masuk |
| `finance.opening_balance.manage` | Input dan posting saldo awal |
| `finance.report.view` | Lihat laporan keuangan |

## 6. Event

Nama event masih usulan. Modul `finance` terutama **mengonsumsi** event. Pemetaan event ke jurnal ditulis di PRD Finance setiap sistem.

| Event | Arah | Keterangan |
|---|---|---|
| `procurement.goods_received`, `procurement.goods_receipt_cancelled` | Konsumsi | Persediaan dan barang diterima belum ditagih |
| `procurement.purchase_order_approved` | Konsumsi | Item hutang uang muka |
| `procurement.supplier_invoice_posted`, `procurement.supplier_invoice_cancelled` | Konsumsi | Item hutang per termin, PPN masukan, selisih harga |
| `procurement.purchase_return_dispatched` | Konsumsi | Kredit supplier atau piutang supplier |
| `inventory.stock_moved` | Konsumsi | HPP, selisih persediaan, waste, koreksi nilai |
| `finance.payment_paid`, `finance.receipt_recorded` | Terbit | Untuk modul lain yang menampilkan status bayar dan notifikasi |

Event dari modul `distribution` (sistem warehouse) dan `sales` / `hr` (sistem cafe) dicantumkan di PRD Finance sistem masing-masing.

## 7. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Apakah sistem cafe membutuhkan dimensi outlet di setiap baris jurnal (laba rugi per outlet)? | Developer sistem cafe | Terbuka | Kemungkinan ya; ditambahkan sebagai kolom opsional |
| 2 | Apakah perlu multi mata uang? | Owner | Terbuka | Usulan: tidak, IDR saja (rule `money-precision.md`) |
