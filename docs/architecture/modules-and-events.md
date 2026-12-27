# Modul dan Event

| | |
|---|---|
| **Status** | Draft |
| **Versi** | 0.2 |
| **Pemilik** | Bersama (ADR-0011). Penerbit event memperbarui baris eventnya; perubahan direview pemilik modul konsumen |
| **Terakhir diperbarui** | 2026-12-25 |
| **Dokumen terkait** | [ADR-0002](./adr/0002-go-modular-monolith.md), [ADR-0010](./adr/0010-separate-systems-per-management.md), [ADR-0012](./adr/0012-backend-apps-per-system-and-go-core.md), rule `go-architecture.md`, rule `go-events-outbox.md`, [Integrasi](../prd/integrations.md), spek modul [org](./modules/org.md), [inventory](./modules/inventory.md), [procurement](./modules/procurement.md), [finance](./modules/finance.md) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Katalog awal: modul per sistem, semua event yang disebut di spek modul dan PRD warehouse, interface baca antar modul |
| 0.2 | 2026-12-27 | Developer warehouse | Payload `org.user_deactivated` dari [`org-contract.md`](./modules/org-contract.md) bagian 12 (issue #65) |

---

## 1. Tujuan Dokumen

Katalog ini adalah **satu tempat** untuk melihat modul mana menerbitkan event apa, siapa yang mengonsumsinya, dan data minimal yang dibawa. Detail perilaku tetap di spek modul (`modules/<modul>.md`) dan PRD; katalog ini merujuknya.

- Event baru atau perubahan isi event ditambahkan di sini **dalam PR yang sama** dengan spek atau PRD yang memperkenalkannya.
- Semua nama masih **usulan** sampai modulnya diimplementasikan. Struct payload final dideklarasikan di `domain/events.go` modul penerbit (rule `go-events-outbox.md`).

## 2. Modul per Sistem

| Modul | Sistem warehouse (Yuli) | Sistem cafe (Seduhan Jodi) | Spek modul bersama |
|---|---|---|---|
| `org` | Fase 0 | Fase 0 | [org.md](./modules/org.md) |
| `inventory` | Fase 1 | Ya | [inventory.md](./modules/inventory.md) |
| `procurement` | Fase 1 | Ya | [procurement.md](./modules/procurement.md) |
| `distribution` | Fase 1 | Tidak | Tidak ada (khusus warehouse) |
| `finance` | Fase 1 (INV13) | Belum ditentukan | [finance.md](./modules/finance.md) |
| `catalog` | Tidak | Ya | Tidak ada (khusus cafe) |
| `sales` | Tidak | Ya | Tidak ada (khusus cafe) |
| `hr` | Tidak | Ya | Tidak ada (khusus cafe) |

## 3. Konvensi

Ringkasan rule `go-events-outbox.md`:

- Nama: `<modul>.<entitas>_<kata kerja lampau>`, misalnya `procurement.goods_received`.
- Disimpan ke outbox dalam transaksi yang sama dengan perubahan datanya. Pengiriman at-least-once; setiap konsumen idempoten (`processed_events`).
- Payload selalu membawa `event_id` (UUID v7), `event_type`, `version`, `occurred_at` (waktu kejadian bisnis), `company_id`, `outlet_id` (jika ada), `aggregate_id`, dan data yang dibutuhkan konsumen tanpa query balik.
- Jumlah barang sebagai string desimal dalam satuan dasar; nilai uang sebagai rupiah bulat (rule `money-precision.md`).
- Nomor dokumen sumber (`source_number`) ikut dibawa supaya jurnal dan kartu stok bisa menampilkannya.

## 4. Katalog Event

Kolom **Sistem**: W = warehouse, C = cafe.

### 4.1 `org`

| Event | Konsumen | Sistem | Isi utama | Sumber |
|---|---|---|---|---|
| `org.user_deactivated` | Semua modul yang menyimpan user sebagai approver atau penanggung jawab | W, C | `user_id`, `deactivated_by`, `deactivated_at` (versi 1) | [org-contract.md](./modules/org-contract.md) bagian 12 |

### 4.2 `procurement`

| Event | Konsumen | Sistem | Isi utama | Sumber |
|---|---|---|---|---|
| `procurement.purchase_order_approved` | `finance` (item hutang uang muka); fase 2: integrasi antar sistem | W, C | PO, supplier, lokasi, total, `down_payment_amount`, `down_payment_due_date` | [procurement.md](./modules/procurement.md) BR-028 |
| `procurement.goods_received` | `inventory` (mutasi `goods_receipt` +), `finance` (persediaan, barang diterima belum ditagih) | W, C | Penerimaan, sumber (PO atau retur), lokasi, per baris: barang, jumlah satuan dasar, nilai, batch, kadaluarsa | [procurement.md](./modules/procurement.md) BR-025, [RCV](../prd/warehouse/inventory/features/goods-receipt/prd.md) |
| `procurement.goods_receipt_cancelled` | `inventory`, `finance` | W, C | Kebalikan `goods_received`, merujuk penerimaan asal | [procurement.md](./modules/procurement.md) BR-026 |
| `procurement.supplier_invoice_posted` | `finance` (item hutang per termin, PPN masukan, uang muka dipotong), `inventory` (koreksi nilai dari selisih harga) | W, C | Tagihan, supplier, total, PPN, biaya tambahan, uang muka dipotong, jadwal pembayaran, per baris: nilai PO, selisih harga, barang, jumlah satuan dasar | [procurement.md](./modules/procurement.md) BR-037, [SIN](../prd/warehouse/inventory/features/supplier-invoice/prd.md) |
| `procurement.supplier_invoice_cancelled` | `finance`, `inventory` | W, C | Kebalikan `supplier_invoice_posted` | [procurement.md](./modules/procurement.md) BR-036 |
| `procurement.purchase_return_dispatched` | `inventory` (mutasi `purchase_return` −), `finance` (kredit supplier, piutang supplier, atau clearing) | W, C | Retur, supplier, penyelesaian (`credit`, `replacement`, `refund`), sudah ditagih atau belum, per baris: barang, jumlah, batch, harga retur | [procurement.md](./modules/procurement.md) BR-041–045, [RTN](../prd/warehouse/inventory/features/purchase-return/prd.md) |

### 4.3 `inventory`

| Event | Konsumen | Sistem | Isi utama | Sumber |
|---|---|---|---|---|
| `inventory.stock_moved` | `finance` (HPP, persediaan, selisih persediaan, waste, koreksi nilai, clearing retur) | W, C | Satu event per dokumen sumber: lokasi, dokumen sumber, per mutasi: barang, `movement_type`, jumlah bertanda, nilai bertanda | [inventory.md](./modules/inventory.md) bagian 6, [PRD Finance warehouse](../prd/warehouse/finance/prd.md) bagian 7.4 |
| `inventory.stock_below_minimum` | Notifikasi (menyusul) | W, C | Barang, lokasi, stok tersedia, stok minimum | [inventory.md](./modules/inventory.md) BR-041 |

### 4.4 `distribution` (khusus warehouse)

| Event | Konsumen | Sistem | Isi utama | Sumber |
|---|---|---|---|---|
| `distribution.sales_order_confirmed` | `inventory` (reservasi dibuat) | W | Pesanan, lokasi, per baris: barang, jumlah satuan dasar | [PRD Distribution](../prd/warehouse/distribution/prd.md) BR-WRH-DST-006 |
| `distribution.sales_order_cancelled` | `inventory` (sisa reservasi dilepas) | W | Pesanan, baris dan sisa yang dilepas | Sama |
| `distribution.shipment_dispatched` | `inventory` (mutasi `sales_issue` −, reservasi dilepas) | W | Pengiriman, pesanan, lokasi, per baris: barang, jumlah, batch | BR-WRH-DST-007 |
| `distribution.sales_invoice_issued` | `finance` (item piutang, pendapatan, PPN keluaran) | W | Invoice, customer, total, ongkos kirim, PPN, jatuh tempo | BR-WRH-DST-009–011 |
| `distribution.sales_invoice_cancelled` | `finance` | W | Kebalikan invoice | BR-WRH-DST-015 |
| `distribution.sales_return_received` | `inventory` (mutasi `sales_return` +), `finance` (retur penjualan, pengurang piutang atau deposit) | W | Retur, customer, invoice terkait, per baris: barang, jumlah, batch, harga jual | [PRD Distribution](../prd/warehouse/distribution/prd.md) bagian 8.2 |

### 4.5 `finance`

| Event | Konsumen | Sistem | Isi utama | Sumber |
|---|---|---|---|---|
| `finance.payment_paid` | Notifikasi; modul lain menampilkan status bayar lewat interface baca | W, C | Pembayaran, supplier, alokasi per item hutang | [finance.md](./modules/finance.md) bagian 6 |
| `finance.receipt_recorded` | Notifikasi | W, C | Pembayaran masuk, customer, alokasi per item piutang | Sama |

### 4.6 Modul khusus cafe (usulan dari integrations.md)

Isi rinci ditetapkan di PRD sistem cafe.

| Event | Konsumen | Isi utama | Sumber |
|---|---|---|---|
| `sales.order_paid` | `inventory` (mutasi `sale_consumption` sesuai resep), `finance` (jurnal penjualan) | Order, outlet, item, varian, pembayaran | [Integrasi](../prd/integrations.md) alur 4.1 |
| `sales.order_refunded` | `inventory`, `finance` | Order, item yang dikembalikan | Alur 4.3 |
| `sales.cash_movement_recorded`, `sales.cashier_shift_closed` | `finance` | Kas masuk/keluar, setoran, selisih kas | Alur 4.4 |
| `hr.payroll_finalized` | `finance` (jurnal beban gaji) | Periode, total per komponen dan outlet | Alur 7.1 |

## 5. Interface Baca Antar Modul

Membaca data modul lain dilakukan lewat interface baca yang diekspos modul pemiliknya (rule `go-architecture.md` bagian 3), tidak lewat join tabel.

| Modul pemilik | Data yang dibaca | Dipakai oleh | Sumber |
|---|---|---|---|
| `org` | Lookup user, company, lokasi | Semua | [org.md](./modules/org.md) |
| `inventory` | Barang, satuan, konversi, lookup barang | `procurement`, `distribution`, `sales` | NFR-CORE-INVENTORY-004, 005 |
| `inventory` | Stok tersedia, usulan batch FEFO, harga rata-rata | `procurement`, `distribution` | FR-WRH-INV-STK-012 |
| `inventory` | Status pembekuan opname per barang | `procurement`, `distribution` | BR-CORE-INVENTORY-045 |
| `finance` | Status bayar dokumen, saldo piutang per customer | `procurement`, `distribution` (batas kredit) | NFR-CORE-FINANCE-006, BR-WRH-DST-004 |
| `finance` | Ada atau tidaknya pembayaran pada tagihan (syarat pembatalan) | `procurement` | BR-CORE-PROCUREMENT-036 |

## 6. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Apakah event lintas sistem fase 2 (misalnya PO Seduhan Jodi ke Yuli) memakai format payload yang sama dengan event internal, atau kontrak API terpisah? | Kedua pemilik sistem | Terbuka | Diputuskan di ADR integrasi fase 2 |
