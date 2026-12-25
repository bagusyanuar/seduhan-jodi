# Integrasi Antar Area: Seduhan Jodi

| | |
|---|---|
| **Status** | Draft |
| **Versi** | 0.6 |
| **Pemilik dokumen** | Tech lead project |
| **Approver (client)** | Owner |
| **Terakhir diperbarui** | 2026-12-25 |
| **Dokumen terkait** | [Overview produk](./overview.md), [Glossary](./glossary.md), [Persona](./personas.md), [ADR-0002](../architecture/adr/0002-go-modular-monolith.md), [ADR-0004](../architecture/adr/0004-powersync-offline-first-pos.md), [ADR-0010](../architecture/adr/0010-separate-systems-per-management.md) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal |
| 0.2 | 2026-12-25 | Tech lead project | Dua sistem terpisah (ADR-0010): alur dalam tiap sistem, alur Seduhan Jodi ke Yuli menjadi manual di fase awal dan lewat API/webhook di fase 2, laporan gabungan owner ke fase 2 |
| 0.3 | 2026-12-25 | Tech lead project | Area Warehouse diganti nama menjadi Inventory (kode `INV`), dan PRD disusun per sistem (ADR-0013) |
| 0.4 | 2026-12-25 | Tech lead project | Event alur 5.3 disatukan menjadi `inventory.stock_moved` |
| 0.5 | 2026-12-25 | Tech lead project | Piutang dan pembayaran customer Yuli dicatat di Finance, bukan Distribution (PRD Distribution) |
| 0.6 | 2026-12-25 | Tech lead project | Nama event diselaraskan dengan katalog `architecture/modules-and-events.md`; I8 terjawab oleh spek modul `finance` |

---

## 1. Tujuan dan Cara Pakai

Dokumen ini menjelaskan **apa yang otomatis terjadi di area lain** ketika sesuatu terjadi di satu area. PRD area membahas areanya sendiri. Dokumen ini membahas bagian di antaranya.

Yuli dan Seduhan Jodi adalah **dua sistem terpisah** dengan database sendiri (ADR-0010). Alur di bagian 4 sampai 7 terjadi **di dalam** satu sistem. Hubungan antar sistem dibahas di bagian 6.2: manual di fase awal, otomatis lewat API atau webhook di fase 2.

- **PRD area** merujuk alur di sini untuk bagian integrasinya, tanpa menulis ulang.
- **Katalog event teknis** (`docs/architecture/modules-and-events.md`, direncanakan) diturunkan dari dokumen ini. Nama event di sini masih usulan.
- Business rule lintas area memakai ID `BR-SYS-NNN` (lihat [konvensi ID](../templates/README.md#konvensi-id)).
- Istilah mengikuti [glossary](./glossary.md), persona mengikuti [personas](./personas.md).

---

## 2. Peta Integrasi

```mermaid
flowchart LR
    subgraph YL[Sistem Yuli]
        DST[Distribution] -- pengiriman --> WHY[Inventory Yuli<br/>stok gudang]
        DST -- invoice, pembayaran customer --> FINY[Finance Yuli]
        WHY -- penerimaan barang, opname --> FINY
        OFCY[Office Yuli] -. master data .-> DST
    end
    subgraph SJ[Sistem Seduhan Jodi]
        POS[POS] -- penjualan --> WHS[Inventory SJ<br/>stok outlet]
        POS -- penjualan, kas --> FINS[Finance SJ]
        WHS -- penerimaan barang, opname, waste --> FINS
        HR[HRIS] -- payroll --> FINS
        OFCS[Office SJ] -. master data .-> POS
    end
    WHS -. fase 2: PO lewat API/webhook .-> DST
    DST -. fase 2: pengiriman lewat API/webhook .-> WHS
    FINY -. fase 2 .-> OWN[Laporan gabungan owner]
    FINS -. fase 2 .-> OWN
```

Garis putus-putus belum ada di fase awal.

### Matriks ringkas

Baris memicu, kolom terdampak. Nomor merujuk alur di bagian 4 sampai 7.

| Pemicu \ Terdampak | Inventory | Distribution | Finance | HRIS |
|---|---|---|---|---|
| **POS** | 4.1, 4.2, 4.3 | | 4.1, 4.3, 4.4, 4.5 | |
| **Inventory** | 5.4 | 6.2 (fase 2) | 5.1, 5.2, 5.3, 5.4 | |
| **Distribution** | 6.1, 6.2 (fase 2) | | 6.1 | |
| **HRIS** | | | 7.1 | |
| **Office** | master data (bagian 8) | master data | master data | master data |

---

## 3. Aturan Lintas Area

| ID | Aturan |
|---|---|
| BR-SYS-001 | **Setiap data punya satu pemilik.** Stok hanya diubah Inventory, jurnal hanya dibuat Finance, piutang dan pembayaran (customer maupun supplier) hanya di Finance, invoice penjualan Yuli hanya di Distribution. Area lain memicu perubahan lewat event, tidak mengubah data area lain secara langsung (ADR-0002). |
| BR-SYS-002 | **Efek lintas area tidak instan.** Stok dan jurnal diperbarui beberapa saat setelah kejadian. Layar yang menampilkan hasilnya menunjukkan bila masih ada proses yang tertunda. |
| BR-SYS-003 | **Efek lintas sistem selalu berupa draft.** Setelah integrasi fase 2, kejadian di satu sistem tidak pernah langsung mengubah stok atau pembukuan sistem lain. Hasilnya draft yang dikonfirmasi orang di sistem tujuan (ADR-0010). |
| BR-SYS-004 | **Tanggal mengikuti kejadian bisnis, bukan waktu sync.** Penjualan yang terjadi offline dan baru terkirim keesokan hari tetap tercatat di stok dan jurnal pada hari bisnis saat penjualan terjadi. |
| BR-SYS-005 | **Koreksi memakai transaksi pembalik.** Transaksi yang sudah berdampak ke stok atau jurnal tidak diedit atau dihapus. Koreksi dibuat sebagai transaksi baru yang membalik atau menyesuaikan. |
| BR-SYS-006 | **Kegagalan tidak hilang diam-diam.** Proses lintas area yang gagal (barang tanpa resep, barang belum di-mapping, akun belum diatur) masuk daftar tugas pemilik area terkait dan bisa diproses ulang. Kejadian aslinya tetap tersimpan. |
| BR-SYS-007 | **Penjualan POS tidak pernah ditolak karena stok.** POS bisa berjalan offline dan stok dihitung di server, sehingga stok outlet bisa menjadi minus. Stok minus ditandai di laporan untuk ditindaklanjuti (opname atau penerimaan yang belum dicatat). |
| BR-SYS-008 | **Satu kejadian diproses tepat sekali hasilnya.** Kejadian yang terkirim ulang (misalnya upload ulang dari tablet) tidak menggandakan stok, jurnal, atau dokumen. |
| BR-SYS-009 | **Data antar sistem tidak tercampur.** Yuli dan Seduhan Jodi tidak berbagi database. Integrasi fase 2 hanya berlaku untuk supplier atau customer yang ditandai partner terhubung, dan hanya membawa data yang dibutuhkan dokumen tujuan (barang, jumlah, harga, tanggal, referensi dokumen). |

---

## 4. Alur dari POS

### 4.1 Penjualan lunas

**Pemicu:** kasir melunasi bill di POS (pelunasan). Saat offline, alur berjalan ketika data sampai ke server.

```mermaid
sequenceDiagram
    participant POS as POS (tablet)
    participant S as Sales (server)
    participant W as Inventory
    participant F as Finance
    POS->>S: Upload order dan pembayaran
    S->>S: Validasi ulang harga, pajak, diskon, hak akses
    S-->>W: Event: order lunas
    W->>W: Kurangi stok outlet sesuai resep (pemakaian resep)
    W-->>F: Event: pemakaian stok tercatat (nilai HPP)
    S-->>F: Event: order lunas
    F->>F: Jurnal penjualan dan jurnal HPP
```

| Area | Hasil |
|---|---|
| Inventory | Mutasi stok `sale_consumption` per bahan sesuai resep menu, varian, dan modifier, di lokasi outlet |
| Finance | Jurnal penjualan: pendapatan, PB1/PBJT, service charge, diskon, serta kas, bank (QRIS/kartu), atau piutang platform ojol sesuai metode pembayaran |
| Finance | Jurnal HPP: beban pokok penjualan dan pengurangan persediaan, dari nilai stok yang terpakai |

**Event usulan:** `sales.order_paid`, `inventory.stock_moved` (jenis `sale_consumption`).

**Kondisi khusus**
- Menu tanpa resep: penjualan tetap tercatat, pemakaian stok tidak dibuat, dan menu masuk daftar tugas Inventory (BR-SYS-006).
- Harga dari tablet berbeda dengan server: server memakai hasil validasinya sendiri dan mencatat selisihnya (rule `offline-sync.md`).
- Jurnal penjualan dibuat per transaksi atau sebagai ringkasan harian per outlet: lihat pertanyaan I1.

### 4.2 Void dan batal order

**Pemicu:** item di-void atau order dibatalkan **sebelum** dibayar.

| Area | Hasil |
|---|---|
| Inventory | Tidak ada pemakaian stok, karena stok baru dikurangi saat pelunasan. Item yang sudah dibuat dapur bisa dicatat sebagai waste (pertanyaan I2) |
| Finance | Tidak ada jurnal penjualan |
| Audit | Void dan batal order tercatat dengan pelaku, alasan, dan approver |

### 4.3 Refund

**Pemicu:** refund disetujui untuk bill yang sudah lunas.

| Area | Hasil |
|---|---|
| Finance | Jurnal pembalik untuk pendapatan, pajak, dan service charge sesuai nilai refund, serta pengeluaran kas atau bank |
| Inventory | Stok tidak dikembalikan, karena makanan dan minuman sudah dibuat. Pengecualian untuk barang dagang yang dikembalikan utuh (pertanyaan I3) |

**Event usulan:** `sales.order_refunded`.

### 4.4 Shift kasir dan kas

**Pemicu:** kas masuk/keluar dicatat, shift kasir ditutup, atau setoran dilakukan.

| Kejadian | Hasil di Finance |
|---|---|
| Kas keluar (misalnya beli es batu darurat) | Jurnal biaya sesuai kategori kas keluar |
| Kas masuk di luar penjualan | Jurnal sesuai kategori kas masuk |
| Tutup shift dengan selisih kas | Jurnal selisih kas (lebih atau kurang) |
| Setoran ke bank | Pemindahan dari kas outlet ke bank |

**Event usulan:** `sales.cash_movement_recorded`, `sales.cashier_shift_closed`.

### 4.5 Penjualan delivery ojol

**Pemicu:** order delivery lunas dengan metode saldo platform ojol.

| Area | Hasil |
|---|---|
| Inventory | Sama seperti penjualan lunas (4.1) |
| Finance | Pendapatan dan piutang ke platform. Saat dana platform masuk: piutang ditutup, komisi platform dicatat sebagai biaya, selisih ditandai untuk rekonsiliasi ojol |

Cara order ojol masuk ke POS (manual atau integrasi) masih terbuka (overview, pertanyaan 5).

---

## 5. Alur dari Inventory

### 5.1 Pembelian outlet ke supplier lain

**Pemicu:** outlet manager membuat PO untuk outletnya ke supplier selain Yuli.

```mermaid
sequenceDiagram
    participant O as Outlet manager
    participant M as Manajemen SJ
    participant W as Inventory SJ
    participant F as Finance SJ
    O->>W: Buat PO (lokasi tujuan: outlet)
    M->>W: Setujui PO
    O->>W: Catat penerimaan barang saat barang datang
    W->>W: Stok outlet bertambah (satuan beli dikonversi ke satuan dasar)
    W-->>F: Event: barang diterima (nilai persediaan)
    F->>F: Persediaan bertambah, hutang belum ditagih
    F->>F: Tagihan supplier dicatat dan dicocokkan, hutang supplier
    F->>F: Pembayaran ke supplier
```

| Area | Hasil |
|---|---|
| Inventory | Mutasi stok `goods_receipt` di lokasi outlet. Harga beli memperbarui nilai stok sesuai metode valuasi (glossary, G9) |
| Finance | Persediaan bertambah. Hutang supplier dari tagihan supplier, lalu pembayaran |

**Event usulan:** `procurement.purchase_order_approved`, `procurement.goods_received`, `procurement.supplier_invoice_posted`.

**Kondisi khusus**
- Supplier belum terdaftar: outlet mencatat supplier baru dengan status perlu dicek, kantor memverifikasi (glossary, "Supplier baru dari outlet").
- Barang datang kurang atau rusak: penerimaan dicatat sesuai fisik, sisanya menjadi retur pembelian atau PO yang belum terpenuhi.
- Belanja tunai tanpa PO (misalnya ke pasar): lihat pertanyaan I4.

### 5.2 Pembelian Yuli ke supplier

Sama seperti 5.1, dengan lokasi tujuan gudang Yuli, dibuat purchasing Yuli, dan approval sesuai aturan Yuli. Hasilnya masuk stok dan pembukuan **sistem Yuli**.

### 5.3 Stock opname, penyesuaian, dan waste

**Pemicu:** stock opname difinalkan, penyesuaian stok disetujui, atau waste dicatat.

| Area | Hasil |
|---|---|
| Inventory | Mutasi stok `count_adjustment`, `adjustment`, atau `waste` di lokasi terkait |
| Finance | Jurnal selisih persediaan atau beban waste, senilai stok yang berubah |

**Event usulan:** `inventory.stock_moved` dengan jenis mutasi `count_adjustment`, `adjustment`, atau `waste` (spek modul `inventory`).

### 5.4 Transfer stok antar outlet Seduhan Jodi

**Pemicu:** outlet mengirim barang ke outlet lain dalam sistem Seduhan Jodi.

| Area | Hasil |
|---|---|
| Inventory | Stok keluar dari outlet asal saat dikirim, masuk ke outlet tujuan saat diterima. Selisih terima dicatat |
| Finance | Tidak mengubah total persediaan Seduhan Jodi. Perlu tidaknya jurnal antar outlet untuk laporan per outlet: pertanyaan I5 |

Transfer stok hanya berlaku dalam satu sistem. Barang dari Yuli ke Seduhan Jodi selalu lewat alur 6.2 (jual-beli).

---

## 6. Alur Distribution dan Antar Sistem

### 6.1 Penjualan Yuli ke customer

**Pemicu:** admin penjualan Yuli membuat sales order untuk customer, baik cafe lain maupun Seduhan Jodi.

```mermaid
sequenceDiagram
    participant D as Distribution Yuli
    participant WY as Inventory Yuli
    participant FY as Finance Yuli
    D->>D: Sales order dikonfirmasi (harga dari daftar harga customer)
    D->>WY: Barang disiapkan dan dikirim (surat jalan)
    WY->>WY: Stok gudang berkurang
    D->>FY: Invoice penjualan
    FY->>FY: Pendapatan, HPP, piutang customer
    FY->>FY: Pembayaran customer dicatat
    FY->>FY: Piutang berkurang, kas atau bank bertambah
```

| Area | Hasil |
|---|---|
| Distribution | Sales order, pengiriman, konfirmasi diterima, invoice penjualan |
| Inventory Yuli | Stok gudang berkurang saat pengiriman |
| Finance Yuli | Pendapatan, HPP, piutang customer, pembayaran customer |

**Event usulan:** `distribution.sales_order_confirmed`, `distribution.shipment_dispatched`, `distribution.sales_invoice_issued`, `finance.receipt_recorded`. Katalog lengkap: [`architecture/modules-and-events.md`](../architecture/modules-and-events.md).

**Kondisi khusus**
- Stok gudang tidak cukup saat konfirmasi: sales order dikirim sebagian atau ditunda, sesuai aturan di PRD Distribution.
- Customer melewati batas kredit: butuh approval (glossary, batas kredit).
- Barang rusak atau kurang saat diterima customer: mengikuti glossary G18.

### 6.2 Pembelian outlet Seduhan Jodi ke Yuli

**Fase awal (tanpa integrasi):** kedua sistem mencatat transaksinya masing-masing.

| Langkah | Sistem Seduhan Jodi | Sistem Yuli |
|---|---|---|
| 1. Pesan | Outlet membuat PO ke supplier Yuli, disetujui manajemen Seduhan Jodi (alur 5.1) | |
| 2. Terima pesanan | | Admin penjualan membuat sales order untuk customer Seduhan Jodi, alamat kirim outlet, harga khusus. Nomor PO Seduhan Jodi dicatat sebagai referensi eksternal |
| 3. Kirim | | Alur 6.1: pengiriman, stok gudang berkurang, invoice, piutang |
| 4. Terima barang | Outlet mencatat penerimaan barang dari PO, dengan nomor surat jalan atau invoice Yuli sebagai referensi eksternal. Stok outlet bertambah, hutang ke Yuli | |
| 5. Bayar | Finance Seduhan Jodi membayar invoice Yuli | Finance Yuli mencatat pembayaran customer |

**Fase 2 (integrasi lewat API atau webhook):**

```mermaid
sequenceDiagram
    participant P as Sistem Seduhan Jodi
    participant Y as Sistem Yuli
    P->>P: PO outlet ke Yuli disetujui (outbox)
    P->>Y: Kirim PO (API/webhook, idempotency key)
    Y->>Y: Draft sales order, dikonfirmasi admin penjualan Yuli
    Y->>Y: Pengiriman dan invoice (alur 6.1, outbox)
    Y->>P: Kirim data pengiriman dan invoice (API/webhook)
    P->>P: Draft penerimaan barang (barang diterjemahkan lewat mapping), dikonfirmasi staf outlet
    P->>P: Pembayaran ke Yuli (outbox)
    P->>Y: Kirim data pembayaran (API/webhook)
    Y->>Y: Draft penerimaan pembayaran, dikonfirmasi finance Yuli
```

**Kondisi khusus di fase 2**
- Setiap langkah yang menyeberang sistem menghasilkan draft (BR-SYS-003).
- Sistem tujuan sedang tidak bisa dihubungi: kiriman diulang otomatis dari outbox sampai berhasil, tanpa menggandakan dokumen (BR-SYS-008).
- Yuli mengubah jumlah atau harga saat konfirmasi: outlet melihat perubahan itu sebelum menerima barang.
- Barang Yuli belum di-mapping ke barang Seduhan Jodi: draft penerimaan ditandai dan masuk daftar tugas kantor Seduhan Jodi (BR-SYS-006).
- Jumlah diterima berbeda dengan yang dikirim: selisih dicatat di kedua sistem. Penyelesaiannya mengikuti glossary G18.
- PO dibatalkan setelah sales order dikonfirmasi: Yuli menerima pemberitahuan pembatalan sebagai draft.

Desain teknis integrasi ditulis sebagai ADR tersendiri saat fase 2 dimulai.

---

## 7. Alur dari HRIS

### 7.1 Payroll

**Pemicu:** HR memfinalkan payroll satu bisnis untuk satu periode, setelah disetujui owner.

```mermaid
flowchart LR
    A[Absensi, lembur, cuti] --> P[Payroll per bisnis]
    P --> S[Slip gaji di ESS]
    P --> J[Jurnal beban gaji di Finance bisnis itu]
    P --> B[Kewajiban BPJS dan PPh 21]
```

| Area | Hasil |
|---|---|
| HRIS | Slip gaji per karyawan, tampil di ESS |
| Finance (bisnis karyawan) | Jurnal beban gaji dan tunjangan, potongan, hutang gaji, kewajiban BPJS dan PPh 21. Lalu pembayaran gaji |

**Event usulan:** `hr.payroll_finalized`.

- Payroll dan jurnalnya selalu per bisnis. Karyawan Seduhan Jodi masuk pembukuan Seduhan Jodi, karyawan Yuli masuk pembukuan Yuli. Lokasi HRIS untuk karyawan Yuli diputuskan nanti (overview, pertanyaan 14); jika HRIS-nya di sistem Seduhan Jodi, jurnal payroll Yuli dikirim ke sistem Yuli sebagai bagian integrasi.
- Pembagian beban gaji per outlet untuk laporan laba rugi outlet: pertanyaan I6.
- Kasbon: pencairan dicatat sebagai piutang karyawan, lalu dipotong di payroll berikutnya.

---

## 8. Data Master Lintas Area

Data master dikelola satu area dan dipakai area lain **di dalam sistem yang sama**. Area pemakai hanya membaca. Setiap sistem punya data master sendiri.

| Data master | Pemilik | Dipakai oleh | Catatan |
|---|---|---|---|
| Company, outlet, lokasi, perangkat | Office | Semua | Outlet otomatis menjadi lokasi stok |
| User, role, penugasan role | Office | Semua | Per sistem. Role per outlet di sistem Seduhan Jodi |
| Karyawan | HRIS | Office (user), POS (PIN staff) | Karyawan yang perlu login dibuatkan user di Office (pertanyaan I7) |
| Menu, varian, modifier, harga jual | POS (fitur `CAT`) | Finance (akun pendapatan) | Hanya sistem Seduhan Jodi |
| Barang, satuan, resep | Inventory | POS (menu merujuk resep), Distribution (barang Yuli) | Barang per sistem. Resep hanya di Seduhan Jodi |
| Supplier dan mapping barang supplier | Inventory (procurement) | Finance (hutang) | Seduhan Jodi: dikelola kantor untuk semua outlet. Yuli ditandai partner terhubung |
| Customer dan daftar harga Yuli | Distribution | Finance Yuli (piutang) | Seduhan Jodi tercatat sebagai customer yang ditandai partner terhubung, dengan harga khusus |
| COA dan pemetaan akun | Finance | Semua alur yang membuat jurnal | Satu COA per sistem. Alur yang akunnya belum dipetakan masuk daftar tugas finance (BR-SYS-006) |

---

## 9. Laporan untuk Owner

| Laporan | Sumber | Fase |
|---|---|---|
| Laporan per outlet | Sistem Seduhan Jodi: penjualan, HPP, food cost, waste, selisih kas | Awal |
| Laporan per bisnis | Masing-masing sistem: laba rugi, neraca, hutang, piutang | Awal |
| Laporan gabungan owner | Ringkasan yang ditarik dari kedua sistem. Transaksi Yuli ke Seduhan Jodi dikeluarkan supaya tidak terhitung dua kali | Fase 2 |

Di fase awal, owner membuka laporan di masing-masing sistem dengan akunnya sendiri. Aturan laporan gabungan ditetapkan saat fase 2 dirancang.

---

## 10. Pertanyaan Terbuka

| # | Pertanyaan | Alur | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|---|
| I1 | Jurnal penjualan POS dibuat per transaksi, atau ringkasan harian per outlet? (Per transaksi lebih detail, ringkasan harian lebih ringkas di buku besar) | 4.1 | Owner, finance | Terbuka | |
| I2 | Item yang di-void setelah dibuat dapur dicatat sebagai waste (mengurangi stok)? | 4.2 | Owner | Terbuka | |
| I3 | Saat refund, apakah ada barang yang dikembalikan ke stok? | 4.3 | Owner | Terbuka | |
| I4 | Belanja tunai outlet tanpa PO (misalnya ke pasar) dicatat bagaimana: PO yang langsung diterima, atau kas keluar POS? Apakah tetap butuh approval manajemen? | 5.1, 4.4 | Owner | Terbuka | |
| I5 | Apakah transfer stok antar outlet perlu tercatat sebagai biaya/pendapatan antar outlet di laporan per outlet? Seberapa sering transfer antar outlet terjadi? | 5.4 | Owner, finance | Terbuka | |
| I6 | Apakah beban gaji perlu dibagi per outlet (sesuai penempatan karyawan) untuk laporan laba rugi outlet? | 7.1 | Owner, finance | Terbuka | |
| I7 | Siapa yang membuat akun user untuk karyawan baru: HR saat input karyawan, atau admin sistem terpisah? | 8 | Owner | Terbuka | |
| I8 | Transaksi yang baru tercatat setelah periode akuntansi ditutup (misalnya upload tablet yang tertunda lama) masuk ke periode mana? | BR-SYS-004 | Finance | Terjawab | Diposting ke hari pertama periode terbuka berikutnya, tanggal kejadian asli tetap tersimpan (BR-CORE-FINANCE-013, 2026-12-25) |
