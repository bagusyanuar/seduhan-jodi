# Integrasi Antar Area: Seduhan Jodi

| | |
|---|---|
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik dokumen** | Tech lead project |
| **Approver (client)** | Owner |
| **Terakhir diperbarui** | 2026-12-25 |
| **Dokumen terkait** | [Overview produk](./overview.md), [Glossary](./glossary.md), [Persona](./personas.md), [ADR-0002](../architecture/adr/0002-go-modular-monolith.md), [ADR-0004](../architecture/adr/0004-powersync-offline-first-pos.md), [ADR-0009](../architecture/adr/0009-multi-company-and-distribution-module.md) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal |

---

## 1. Tujuan dan Cara Pakai

Dokumen ini menjelaskan **apa yang otomatis terjadi di area lain** ketika sesuatu terjadi di satu area, termasuk antara company Seduhan Jodi dan Yuli. PRD area membahas areanya sendiri. Dokumen ini membahas bagian di antaranya.

- **PRD area** merujuk alur di sini untuk bagian integrasinya, tanpa menulis ulang.
- **Katalog event teknis** (`docs/architecture/modules-and-events.md`, direncanakan) diturunkan dari dokumen ini. Nama event di sini masih usulan.
- Business rule lintas area memakai ID `BR-SYS-NNN` (lihat [konvensi ID](../templates/README.md#konvensi-id)).
- Istilah mengikuti [glossary](./glossary.md), persona mengikuti [personas](./personas.md).

---

## 2. Peta Integrasi

```mermaid
flowchart LR
    subgraph SJ[Company: Seduhan Jodi]
        POS[POS] -- penjualan --> WHS[Warehouse SJ<br/>stok outlet]
        POS -- penjualan, kas --> FINS[Finance SJ]
        WHS -- penerimaan barang, opname, waste --> FINS
    end
    subgraph YL[Company: Yuli]
        DST[Distribution] -- pengiriman --> WHY[Warehouse Yuli<br/>stok gudang]
        DST -- invoice, pembayaran customer --> FINY[Finance Yuli]
        WHY -- penerimaan barang, opname --> FINY
    end
    HR[HRIS<br/>satu untuk kedua company] -- payroll SJ --> FINS
    HR -- payroll Yuli --> FINY
    WHS -- PO ke Yuli --> DST
    DST -- pengiriman ke outlet SJ --> WHS
    FINS --> OWN[Laporan gabungan owner]
    FINY --> OWN
    OFC[Office: company, outlet, user, role, perangkat] -. master data .-> POS
    OFC -.-> WHS
    OFC -.-> HR
```

### Matriks ringkas

Baris memicu, kolom terdampak. Nomor merujuk alur di bagian 4 sampai 7.

| Pemicu \ Terdampak | Warehouse | Distribution | Finance | HRIS |
|---|---|---|---|---|
| **POS** | 4.1, 4.2, 4.3 | | 4.1, 4.3, 4.4, 4.5 | |
| **Warehouse** | 5.4 | 6.1 | 5.1, 5.2, 5.3, 5.4 | |
| **Distribution** | 6.1, 6.2 | | 6.1, 6.2 | |
| **HRIS** | | | 7.1 | |
| **Office** | master data (bagian 8) | master data | master data | master data |

---

## 3. Aturan Lintas Area

| ID | Aturan |
|---|---|
| BR-SYS-001 | **Setiap data punya satu pemilik.** Stok hanya diubah Warehouse, jurnal hanya dibuat Finance, piutang customer Yuli hanya di Distribution. Area lain memicu perubahan lewat event, tidak mengubah data area lain secara langsung (ADR-0002). |
| BR-SYS-002 | **Efek lintas area tidak instan.** Stok dan jurnal diperbarui beberapa saat setelah kejadian. Layar yang menampilkan hasilnya menunjukkan bila masih ada proses yang tertunda. |
| BR-SYS-003 | **Efek lintas company selalu berupa draft.** Kejadian di satu company tidak pernah langsung mengubah stok atau pembukuan company lain. Hasilnya draft yang dikonfirmasi orang di company tujuan (ADR-0009). |
| BR-SYS-004 | **Tanggal mengikuti kejadian bisnis, bukan waktu sync.** Penjualan yang terjadi offline dan baru terkirim keesokan hari tetap tercatat di stok dan jurnal pada hari bisnis saat penjualan terjadi. |
| BR-SYS-005 | **Koreksi memakai transaksi pembalik.** Transaksi yang sudah berdampak ke stok atau jurnal tidak diedit atau dihapus. Koreksi dibuat sebagai transaksi baru yang membalik atau menyesuaikan. |
| BR-SYS-006 | **Kegagalan tidak hilang diam-diam.** Proses lintas area yang gagal (barang tanpa resep, barang belum di-mapping, akun belum diatur) masuk daftar tugas pemilik area terkait dan bisa diproses ulang. Kejadian aslinya tetap tersimpan. |
| BR-SYS-007 | **Penjualan POS tidak pernah ditolak karena stok.** POS bisa berjalan offline dan stok dihitung di server, sehingga stok outlet bisa menjadi minus. Stok minus ditandai di laporan untuk ditindaklanjuti (opname atau penerimaan yang belum dicatat). |
| BR-SYS-008 | **Satu kejadian diproses tepat sekali hasilnya.** Kejadian yang terkirim ulang (misalnya upload ulang dari tablet) tidak menggandakan stok, jurnal, atau dokumen. |
| BR-SYS-009 | **Data antar company tidak tercampur.** Integrasi antar company hanya terjadi untuk supplier atau customer yang ditandai sebagai company terkait, dan hanya membawa data yang dibutuhkan dokumen tujuan (barang, jumlah, harga, tanggal). |

---

## 4. Alur dari POS

### 4.1 Penjualan lunas

**Pemicu:** kasir melunasi bill di POS (pelunasan). Saat offline, alur berjalan ketika data sampai ke server.

```mermaid
sequenceDiagram
    participant POS as POS (tablet)
    participant S as Sales (server)
    participant W as Warehouse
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
| Warehouse | Mutasi stok `sale_consumption` per bahan sesuai resep menu, varian, dan modifier, di lokasi outlet |
| Finance | Jurnal penjualan: pendapatan, PB1/PBJT, service charge, diskon, serta kas, bank (QRIS/kartu), atau piutang platform ojol sesuai metode pembayaran |
| Finance | Jurnal HPP: beban pokok penjualan dan pengurangan persediaan, dari nilai stok yang terpakai |

**Event usulan:** `sales.order_paid`, `inventory.stock_consumed`.

**Kondisi khusus**
- Menu tanpa resep: penjualan tetap tercatat, pemakaian stok tidak dibuat, dan menu masuk daftar tugas Warehouse (BR-SYS-006).
- Harga dari tablet berbeda dengan server: server memakai hasil validasinya sendiri dan mencatat selisihnya (rule `offline-sync.md`).
- Jurnal penjualan dibuat per transaksi atau sebagai ringkasan harian per outlet: lihat pertanyaan I1.

### 4.2 Void dan batal order

**Pemicu:** item di-void atau order dibatalkan **sebelum** dibayar.

| Area | Hasil |
|---|---|
| Warehouse | Tidak ada pemakaian stok, karena stok baru dikurangi saat pelunasan. Item yang sudah dibuat dapur bisa dicatat sebagai waste (pertanyaan I2) |
| Finance | Tidak ada jurnal penjualan |
| Audit | Void dan batal order tercatat dengan pelaku, alasan, dan approver |

### 4.3 Refund

**Pemicu:** refund disetujui untuk bill yang sudah lunas.

| Area | Hasil |
|---|---|
| Finance | Jurnal pembalik untuk pendapatan, pajak, dan service charge sesuai nilai refund, serta pengeluaran kas atau bank |
| Warehouse | Stok tidak dikembalikan, karena makanan dan minuman sudah dibuat. Pengecualian untuk barang dagang yang dikembalikan utuh (pertanyaan I3) |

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
| Warehouse | Sama seperti penjualan lunas (4.1) |
| Finance | Pendapatan dan piutang ke platform. Saat dana platform masuk: piutang ditutup, komisi platform dicatat sebagai biaya, selisih ditandai untuk rekonsiliasi ojol |

Cara order ojol masuk ke POS (manual atau integrasi) masih terbuka (overview, pertanyaan 5).

---

## 5. Alur dari Warehouse

### 5.1 Pembelian outlet ke supplier lain

**Pemicu:** outlet manager membuat PO untuk outletnya ke supplier selain Yuli.

```mermaid
sequenceDiagram
    participant O as Outlet manager
    participant M as Manajemen SJ
    participant W as Warehouse SJ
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
| Warehouse | Mutasi stok `goods_receipt` di lokasi outlet. Harga beli memperbarui nilai stok sesuai metode valuasi (glossary, G9) |
| Finance | Persediaan bertambah. Hutang supplier dari tagihan supplier, lalu pembayaran |

**Event usulan:** `procurement.purchase_order_approved`, `procurement.goods_received`, `procurement.supplier_invoice_recorded`.

**Kondisi khusus**
- Supplier belum terdaftar: outlet mencatat supplier baru dengan status perlu dicek, kantor memverifikasi (glossary, "Supplier baru dari outlet").
- Barang datang kurang atau rusak: penerimaan dicatat sesuai fisik, sisanya menjadi retur pembelian atau PO yang belum terpenuhi.
- Belanja tunai tanpa PO (misalnya ke pasar): lihat pertanyaan I4.

### 5.2 Pembelian Yuli ke supplier

Sama seperti 5.1, dengan lokasi tujuan gudang Yuli, dibuat purchasing Yuli, dan approval sesuai aturan Yuli. Hasilnya masuk stok dan pembukuan **company Yuli**.

### 5.3 Stock opname, penyesuaian, dan waste

**Pemicu:** stock opname difinalkan, penyesuaian stok disetujui, atau waste dicatat.

| Area | Hasil |
|---|---|
| Warehouse | Mutasi stok `count_adjustment`, `adjustment`, atau `waste` di lokasi terkait |
| Finance | Jurnal selisih persediaan atau beban waste, senilai stok yang berubah |

**Event usulan:** `inventory.stock_count_finalized`, `inventory.stock_adjusted`, `inventory.waste_recorded`.

### 5.4 Transfer stok antar outlet Seduhan Jodi

**Pemicu:** outlet mengirim barang ke outlet lain dalam company yang sama.

| Area | Hasil |
|---|---|
| Warehouse | Stok keluar dari outlet asal saat dikirim, masuk ke outlet tujuan saat diterima. Selisih terima dicatat |
| Finance | Tidak mengubah total persediaan company. Perlu tidaknya jurnal antar outlet untuk laporan per outlet: pertanyaan I5 |

Transfer stok hanya berlaku dalam satu company. Barang dari Yuli ke Seduhan Jodi selalu lewat alur 6.1.

---

## 6. Alur Distribution dan Antar Company

### 6.1 Pembelian outlet Seduhan Jodi ke Yuli

**Pemicu:** PO outlet Seduhan Jodi ke supplier Yuli disetujui manajemen Seduhan Jodi.

```mermaid
sequenceDiagram
    participant O as Outlet SJ
    participant P as Procurement SJ
    participant D as Distribution Yuli
    participant WY as Warehouse Yuli
    participant FY as Finance Yuli
    participant FS as Finance SJ
    O->>P: PO ke Yuli disetujui
    P-->>D: Event: PO disetujui (supplier = company terkait)
    D->>D: Draft sales order dari customer Seduhan Jodi, alamat kirim outlet, harga khusus SJ
    D->>D: Admin penjualan Yuli konfirmasi sales order
    D->>WY: Barang disiapkan dan dikirim (surat jalan)
    WY->>WY: Stok gudang Yuli berkurang
    D->>FY: Invoice penjualan, piutang ke Seduhan Jodi
    D-->>P: Event: barang dikirim
    P->>P: Draft penerimaan barang di outlet (barang diterjemahkan lewat mapping)
    O->>P: Staf outlet cek fisik dan konfirmasi
    P->>P: Stok outlet bertambah
    P-->>FS: Hutang ke Yuli (dari invoice Yuli)
    FS->>FS: Pembayaran ke Yuli
    FS-->>FY: Event: pembayaran dicatat
    FY->>FY: Draft penerimaan pembayaran, dikonfirmasi finance Yuli
```

| Company | Area | Hasil |
|---|---|---|
| Seduhan Jodi | Warehouse | PO, lalu penerimaan barang di lokasi outlet, stok bertambah |
| Seduhan Jodi | Finance | Persediaan, hutang ke Yuli, pembayaran |
| Yuli | Distribution | Sales order, pengiriman, invoice penjualan, piutang ke Seduhan Jodi |
| Yuli | Warehouse | Stok gudang berkurang saat pengiriman |
| Yuli | Finance | Pendapatan, HPP, piutang, penerimaan pembayaran |

**Event usulan:** `procurement.purchase_order_approved`, `distribution.sales_order_confirmed`, `distribution.shipment_dispatched`, `distribution.sales_invoice_issued`, `finance.supplier_payment_recorded`.

**Kondisi khusus**
- Setiap langkah yang menyeberang company menghasilkan draft (BR-SYS-003).
- Yuli mengubah jumlah atau harga saat konfirmasi (misalnya stok kurang): outlet melihat perubahan itu sebelum menerima barang.
- Barang Yuli belum di-mapping ke barang Seduhan Jodi: draft penerimaan ditandai dan masuk daftar tugas kantor Seduhan Jodi (BR-SYS-006).
- Jumlah diterima berbeda dengan yang dikirim: selisih dicatat di kedua sisi. Penyelesaiannya (retur, potong invoice, atau kirim ulang) mengikuti glossary G18.
- PO yang dibatalkan setelah sales order dikonfirmasi: Yuli menerima pemberitahuan pembatalan sebagai draft.

### 6.2 Penjualan Yuli ke cafe lain

**Pemicu:** admin penjualan Yuli membuat sales order untuk customer di luar grup.

| Area | Hasil |
|---|---|
| Distribution | Sales order, pengiriman, invoice penjualan, piutang customer, pembayaran customer |
| Warehouse Yuli | Stok gudang berkurang saat pengiriman |
| Finance Yuli | Pendapatan, HPP, piutang, penerimaan pembayaran |

Prosesnya sama dengan 6.1 di sisi Yuli, tanpa langkah otomatis ke company lain.

---

## 7. Alur dari HRIS

### 7.1 Payroll

**Pemicu:** HR memfinalkan payroll satu company untuk satu periode, setelah disetujui owner.

```mermaid
flowchart LR
    A[Absensi, lembur, cuti] --> P[Payroll per company]
    P --> S[Slip gaji di ESS]
    P --> J[Jurnal beban gaji di Finance company itu]
    P --> B[Kewajiban BPJS dan PPh 21]
```

| Area | Hasil |
|---|---|
| HRIS | Slip gaji per karyawan, tampil di ESS |
| Finance (company karyawan) | Jurnal beban gaji dan tunjangan, potongan, hutang gaji, kewajiban BPJS dan PPh 21. Lalu pembayaran gaji |

**Event usulan:** `hr.payroll_finalized`.

- Payroll dan jurnalnya selalu per company. Karyawan Seduhan Jodi masuk pembukuan Seduhan Jodi, karyawan Yuli masuk pembukuan Yuli.
- Pembagian beban gaji per outlet untuk laporan laba rugi outlet: pertanyaan I6.
- Kasbon: pencairan dicatat sebagai piutang karyawan, lalu dipotong di payroll berikutnya.

---

## 8. Data Master Lintas Area

Data master dikelola satu area dan dipakai area lain. Area pemakai hanya membaca.

| Data master | Pemilik | Dipakai oleh | Catatan |
|---|---|---|---|
| Company, outlet, lokasi, perangkat | Office | Semua | Outlet otomatis menjadi lokasi stok |
| User, role, penugasan role | Office | Semua | Role per company dan per outlet |
| Karyawan | HRIS | Office (user), POS (PIN staff) | Karyawan yang perlu login dibuatkan user di Office (pertanyaan I7) |
| Menu, varian, modifier, harga jual | POS (fitur `CAT`) | Finance (akun pendapatan) | Per company Seduhan Jodi |
| Barang, satuan, resep | Warehouse | POS (menu merujuk resep), Distribution (barang Yuli) | Barang per company |
| Supplier dan mapping barang supplier | Warehouse (procurement) | Finance (hutang) | Seduhan Jodi: dikelola kantor untuk semua outlet |
| Customer dan daftar harga Yuli | Distribution | Finance Yuli (piutang) | Seduhan Jodi tercatat sebagai customer terkait |
| COA dan pemetaan akun | Finance | Semua alur yang membuat jurnal | Satu COA per company. Alur yang akunnya belum dipetakan masuk daftar tugas finance (BR-SYS-006) |

---

## 9. Laporan Gabungan Owner

| Laporan | Sumber | Catatan |
|---|---|---|
| Laporan per outlet | Seduhan Jodi | Penjualan, HPP, food cost, waste, selisih kas |
| Laporan per company | Seduhan Jodi atau Yuli | Laba rugi, neraca, hutang, piutang |
| Laporan gabungan owner | Kedua company | Transaksi Yuli ke Seduhan Jodi dieliminasi: penjualan Yuli ke Seduhan Jodi dan pembelian Seduhan Jodi dari Yuli, serta piutang dan hutang di antara keduanya |

Aturan eliminasi rinci ditetapkan di PRD Finance. Laporan gabungan hanya bisa dibuka role yang punya akses ke kedua company (BR-SYS-009).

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
| I8 | Transaksi yang baru tercatat setelah periode akuntansi ditutup (misalnya upload tablet yang tertunda lama) masuk ke periode mana? | BR-SYS-004 | Finance | Terbuka | |
