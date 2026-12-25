# Spek Modul Bersama: `procurement` (Supplier, Purchase Order, Penerimaan Barang)

| | |
|---|---|
| **Modul** | `packages/go-core/modules/procurement` |
| **Kode ID** | `CORE-PROCUREMENT` |
| **Dipakai oleh** | Sistem warehouse (`apps/warehouse-api`) dan sistem cafe (`apps/cafe-api`) |
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik** | Bersama (ADR-0011): ditulis developer sistem warehouse, direview developer sistem cafe |
| **Terakhir diperbarui** | 2026-12-25 |
| **Dokumen terkait** | [ADR-0010](../adr/0010-separate-systems-per-management.md), [ADR-0013](../adr/0013-docs-per-system.md), [spek modul `inventory`](./inventory.md), rule `money-precision.md`, rule `multi-outlet.md`, [Glossary bagian 8](../../prd/glossary.md#8-inventory-pembelian), PRD fitur warehouse [Supplier](../../prd/warehouse/inventory/features/supplier/prd.md), [Purchase order](../../prd/warehouse/inventory/features/purchase-order/prd.md), dan [Penerimaan barang](../../prd/warehouse/inventory/features/goods-receipt/prd.md), [Integrasi](../../prd/integrations.md) alur 5.1 dan 5.2 |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal: supplier, mapping barang supplier, riwayat harga, purchase order dengan approval, penerimaan barang. Tagihan supplier dan retur pembelian menyusul bersama `SIN` dan `RTN` |

---

## 1. Tujuan Dokumen

Spek ini berisi **perilaku modul `procurement` yang sama di kedua sistem**. Aturan yang berbeda antar sistem menjadi **opsi konfigurasi** atau **permission**, tidak bercabang berdasarkan nama sistem (ADR-0013). Kebutuhan khusus satu sistem (misalnya supplier baru dari outlet di sistem cafe) ditulis di PRD sistem itu.

Setiap sistem punya supplier dan dokumen pembeliannya sendiri (ADR-0010). Hubungan antar sistem hanya lewat penanda **partner terhubung** dan **referensi eksternal**, diisi manual sampai integrasi fase 2.

Modul ini **tidak mengubah stok secara langsung**. Penerimaan barang menerbitkan event yang dikonsumsi modul `inventory` (spek `inventory` bagian 6).

## 2. Business Rules

### 2.1 Supplier

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-PROCUREMENT-001 | Supplier milik satu company. **Kode supplier** unik di dalam company (tanpa beda huruf besar-kecil, termasuk supplier nonaktif). | `SUP-001` |
| BR-CORE-PROCUREMENT-002 | Supplier yang sudah dipakai di dokumen tidak bisa dihapus, hanya dinonaktifkan. Supplier nonaktif tidak bisa dipakai di PO baru; PO yang sudah ada tetap bisa diproses. | |
| BR-CORE-PROCUREMENT-003 | Supplier punya penanda **partner terhubung** (`partner_link`, opsional) yang menandai bahwa supplier itu adalah sistem lain milik owner (ADR-0010). Di fase 1 hanya informasi. | Di sistem cafe, supplier Yuli ditandai partner terhubung. |
| BR-CORE-PROCUREMENT-004 | **Termin pembayaran** supplier (jumlah hari) disimpan sebagai isian awal untuk PO dan tagihan supplier. | Termin 30 hari |

### 2.2 Mapping barang supplier dan harga

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-PROCUREMENT-005 | **Mapping barang supplier** menghubungkan satu barang dengan satu supplier: kode dan nama barang di supplier (opsional), **satuan beli** (salah satu satuan aktif barang di modul `inventory`), dan penanda supplier utama. Satu barang dan supplier hanya punya satu mapping. | Susu UHT × PT Susu Segar: kode `UHT-FC-1000`, satuan beli `ktn` (12 `pcs`). Susu UHT × CV Distribusi: satuan beli `ktn24` (24 `pcs`). |
| BR-CORE-PROCUREMENT-006 | Kemasan supplier yang belum ada di barang ditambahkan dulu sebagai satuan barang di modul `inventory` (BR-CORE-INVENTORY-010), supaya konversinya satu sumber. | Supplier jual karton isi 24: tambah satuan `ktn24` faktor 24 di barang. |
| BR-CORE-PROCUREMENT-007 | Barang boleh dipesan ke supplier yang belum punya mapping. Saat PO disetujui, sistem membuat mapping dengan satuan yang dipakai di PO. | |
| BR-CORE-PROCUREMENT-008 | **Riwayat harga beli** dibentuk otomatis dari baris PO yang disetujui: barang, supplier, satuan, harga per satuan, tanggal, nomor PO. Tidak ada input harga terpisah. | |
| BR-CORE-PROCUREMENT-009 | **Harga beli terakhir** per barang dan supplier adalah harga di PO disetujui terbaru, dan menjadi isian awal baris PO baru. Jika satuan berbeda, harga dikonversi lewat satuan dasar dan dibulatkan ke rupiah (half up). | Harga terakhir Rp216.000 per `ktn` (12 `pcs`); PO baru per `pcs`: 216.000 ÷ 12 = Rp18.000 per `pcs`. |
| BR-CORE-PROCUREMENT-010 | Baris PO yang harganya melebihi harga beli terakhir lebih dari **batas kenaikan harga** (konfigurasi per sistem, persen) ditandai untuk pembuat dan approver. | Batas 10%, harga terakhir Rp216.000: Rp240.000 (naik 11,1%) ditandai. |

### 2.3 Purchase order

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-PROCUREMENT-011 | PO berlaku untuk **satu supplier** dan **satu lokasi tujuan**. Lokasi tujuan dari lokasi yang boleh diakses pembuat (rule `multi-outlet.md`). | |
| BR-CORE-PROCUREMENT-012 | Baris PO berisi barang aktif, satuan (salah satu satuan aktif barang), jumlah lebih dari 0, dan harga per satuan (rupiah bulat, boleh 0 untuk barang bonus). Nilai baris = jumlah × harga, dibulatkan ke rupiah (half up). Total PO = jumlah nilai baris. | 50 `ktn` × Rp216.000 = Rp10.800.000. 2,5 `kg` × Rp14.250 = 35.625 → Rp35.625. |
| BR-CORE-PROCUREMENT-013 | Status PO: `draft` → `pending_approval` → `approved` → `partially_received` → `received`, dengan cabang `rejected` (dari `pending_approval`, kembali bisa diubah dan diajukan ulang), `cancelled`, dan `closed` (ditutup sebelum diterima penuh). | |
| BR-CORE-PROCUREMENT-014 | Apakah PO butuh approval adalah konfigurasi per sistem, diatur lewat permission `procurement.purchase_order.approve`. Jika butuh, PO hanya bisa diterima setelah `approved`. | |
| BR-CORE-PROCUREMENT-015 | PO `approved` yang belum punya penerimaan boleh **direvisi**: kembali ke `draft`, nomor revisi bertambah, dan harus disetujui ulang. PO yang sudah punya penerimaan tidak bisa direvisi. | `PO-2701-0003` revisi 1 |
| BR-CORE-PROCUREMENT-016 | PO bisa **dibatalkan** selama belum punya penerimaan. PO `draft` dan `pending_approval` dibatalkan pembuatnya; PO `approved` dibatalkan pemegang permission approve. Wajib alasan. | |
| BR-CORE-PROCUREMENT-017 | PO `partially_received` bisa **ditutup** (`closed`) jika sisa barang tidak akan dikirim supplier. Wajib alasan. Sisa yang belum diterima tidak bisa diterima lagi. | Pesan 50, datang 48, supplier tidak sanggup kirim 2: PO ditutup. |
| BR-CORE-PROCUREMENT-018 | PO menjadi `received` otomatis saat semua barisnya diterima penuh. | |

### 2.4 Penerimaan barang

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-PROCUREMENT-019 | Apakah penerimaan **tanpa PO** diperbolehkan adalah konfigurasi per sistem. Jika tidak, setiap penerimaan merujuk satu PO `approved` atau `partially_received`. | Sistem warehouse: wajib PO. |
| BR-CORE-PROCUREMENT-020 | Satu PO boleh diterima dalam beberapa penerimaan (**penerimaan sebagian**). Satu penerimaan hanya untuk satu PO. | |
| BR-CORE-PROCUREMENT-021 | Per baris dicatat jumlah **diterima** (masuk stok) dan jumlah **ditolak** (tidak masuk stok, misalnya rusak saat datang) dengan alasan. Jumlah diterima + ditolak tidak boleh melebihi sisa baris PO, kecuali **toleransi kelebihan** (konfigurasi per sistem, persen, bawaan 0). Jumlah ditolak tetap menjadi sisa PO. | PO 50 `ktn`, sudah diterima 30. Penerimaan kedua: diterima 18, ditolak 2 (penyok): sisa PO 2 `ktn`. |
| BR-CORE-PROCUREMENT-022 | Satuan dan harga penerimaan mengikuti baris PO. Nilai baris = jumlah diterima × harga per satuan PO, dibulatkan ke rupiah (half up). Jumlah dikonversi ke satuan dasar untuk stok. | 18 `ktn` × Rp216.000 = Rp3.888.000; stok +216 `pcs`. |
| BR-CORE-PROCUREMENT-023 | Barang yang dilacak kadaluarsa wajib nomor batch dan tanggal kadaluarsa di setiap baris; satu baris PO boleh dipecah ke beberapa batch (BR-CORE-INVENTORY-019). | 18 `ktn` = 10 `ktn` batch `C01` + 8 `ktn` batch `C02`. |
| BR-CORE-PROCUREMENT-024 | Penerimaan menyimpan **referensi eksternal** (nomor surat jalan supplier) dan tanggal surat jalan sebagai informasi. Waktu mutasi stok = waktu penerimaan disimpan (BR-CORE-INVENTORY-026). | |
| BR-CORE-PROCUREMENT-025 | Saat disimpan, penerimaan diperiksa terhadap pembekuan opname (BR-CORE-INVENTORY-045) dan barang aktif, lalu menerbitkan `procurement.goods_received`. Penerimaan yang tersimpan tidak bisa diubah. | |
| BR-CORE-PROCUREMENT-026 | Penerimaan yang salah dikoreksi dengan **pembatalan penerimaan**: dokumen pembalik yang mengurangi stok sebesar penerimaan itu dan mengembalikan sisa PO. Hanya bisa jika stok cukup (BR-CORE-INVENTORY-027) dan penerimaan belum dicocokkan dengan tagihan supplier. Butuh permission `procurement.goods_receipt.cancel`. | |

## 3. Non-Functional Requirements

| ID | Kategori | Requirement |
|---|---|---|
| NFR-CORE-PROCUREMENT-001 | Presisi | Harga dan nilai: `money.Money` (rupiah bulat) di Go, `BIGINT` di PostgreSQL. Jumlah: `decimal.Decimal`, `NUMERIC(14,4)`, string desimal di API (rule `money-precision.md`). |
| NFR-CORE-PROCUREMENT-002 | Scope | Semua query difilter `company_id` dari sesi login; PO dan penerimaan juga difilter lokasi yang boleh diakses (rule `multi-outlet.md`). |
| NFR-CORE-PROCUREMENT-003 | Audit | Perubahan supplier dan mapping, pengajuan, persetujuan, penolakan, revisi, pembatalan, dan penutupan PO, serta penerimaan dan pembatalannya tercatat dengan pelaku, waktu, dan nilai sebelum dan sesudah. |
| NFR-CORE-PROCUREMENT-004 | Konsistensi | Penerimaan dan event `procurement.goods_received` disimpan dalam satu transaksi lewat outbox (rule `go-events-outbox.md`). Event membawa ID penerimaan sebagai kunci idempoten. |
| NFR-CORE-PROCUREMENT-005 | Batas modul | Data barang, satuan, konversi, stok, dan pembekuan dibaca lewat interface baca modul `inventory`, tanpa join ke tabelnya. |
| NFR-CORE-PROCUREMENT-006 | Konkurensi | Dua penerimaan bersamaan untuk PO yang sama tidak boleh melebihi sisa PO (penguncian baris PO saat menyimpan penerimaan). |

## 4. Data

| Entitas | Atribut kunci | Keterangan |
|---|---|---|
| Supplier (`procurement.suppliers`) | `id`, `company_id`, `code`, `name`, `contact_name`, `phone`, `email`, `address`, `tax_id`, `payment_term_days`, `partner_link`, `notes`, `status` | |
| Mapping barang supplier (`procurement.supplier_items`) | `id`, `company_id`, `supplier_id`, `item_id`, `supplier_item_code`, `supplier_item_name`, `purchase_uom_id`, `is_preferred`, `status` | Unik per (`supplier_id`, `item_id`). Harga terakhir dibaca dari riwayat |
| Riwayat harga (`procurement.purchase_price_history`) | `company_id`, `supplier_id`, `item_id`, `uom_id`, `unit_price` (`BIGINT`), `purchase_order_id`, `approved_at` | Ditulis saat PO disetujui |
| Purchase order (`procurement.purchase_orders`, `procurement.purchase_order_lines`) | Header: `id`, `company_id`, `location_id`, `supplier_id`, `number`, `revision`, `status`, `order_date`, `expected_date`, `payment_term_days`, `external_ref`, `notes`, `total` (`BIGINT`), `submitted_by`, `approved_by`, `approved_at`, `status_reason`. Baris: `item_id`, `uom_id`, `quantity`, `unit_price`, `line_total`, `received_qty`, `rejected_qty` | `received_qty` dan `rejected_qty` dalam satuan baris |
| Penerimaan (`procurement.goods_receipts`, `procurement.goods_receipt_lines`) | Header: `id`, `company_id`, `location_id`, `purchase_order_id`, `supplier_id`, `number`, `status` (`posted`, `cancelled`), `external_ref`, `delivery_note_date`, `received_at`, `received_by`, `notes`. Baris: `purchase_order_line_id`, `item_id`, `uom_id`, `received_qty`, `rejected_qty`, `rejection_reason`, `batch_no`, `expiry_date`, `unit_price`, `line_value` | |

## 5. Permission Modul `procurement`

| Kode | Label |
|---|---|
| `procurement.supplier.view` | Lihat supplier dan mapping barang |
| `procurement.supplier.manage` | Kelola supplier dan mapping barang |
| `procurement.purchase_price.view` | Lihat harga beli dan riwayat harga |
| `procurement.purchase_order.view` | Lihat PO |
| `procurement.purchase_order.manage` | Buat, ubah, ajukan, revisi, batalkan PO sendiri yang belum disetujui, tutup PO |
| `procurement.purchase_order.approve` | Setujui, tolak, dan batalkan PO yang sudah disetujui |
| `procurement.goods_receipt.view` | Lihat penerimaan barang |
| `procurement.goods_receipt.manage` | Catat penerimaan barang |
| `procurement.goods_receipt.cancel` | Batalkan penerimaan barang |

## 6. Event

Nama event masih usulan.

| Event | Arah | Keterangan |
|---|---|---|
| `procurement.purchase_order_approved` | Terbit | PO disetujui; sumber integrasi fase 2 dan notifikasi |
| `procurement.goods_received` | Terbit | Per baris: barang, lokasi, jumlah dalam satuan dasar, nilai, batch. Dikonsumsi `inventory` (stok +) dan `finance` (persediaan, barang diterima belum ditagih) |
| `procurement.goods_receipt_cancelled` | Terbit | Kebalikan `goods_received` |

## 7. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Apakah sistem cafe membutuhkan penerimaan tanpa PO (misalnya belanja darurat ke pasar)? | Developer sistem cafe | Terbuka | Konfigurasi BR-CORE-PROCUREMENT-019 sudah disiapkan |
| 2 | Apakah PPN dan diskon dihitung di PO dan penerimaan, atau hanya di tagihan supplier? Bergantung G10. | Owner, finance | Terbuka | Versi ini belum menghitung PPN dan diskon |
