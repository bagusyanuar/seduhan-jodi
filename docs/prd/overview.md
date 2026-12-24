# Overview Produk: Seduhan Jodi

| | |
|---|---|
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik dokumen** | Tech lead project |
| **Approver (client)** | Owner |
| **Terakhir diperbarui** | 2026-12-24 |
| **Dokumen terkait** | [Index PRD](./README.md), [ADR](../architecture/adr/README.md) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-24 | Tech lead project | Draft awal |

---

## 1. Ringkasan

Seduhan Jodi adalah sistem ERP untuk bisnis F&B (kafe) milik satu perusahaan dengan banyak outlet dan satu central kitchen / gudang pusat. Sistem menyatukan seluruh operasional dalam satu platform:

- **POS:** pemesanan dine-in, takeaway, dan delivery, pembayaran, shift kasir, dan tampilan dapur, berjalan di tablet dan tetap bisa dipakai saat internet putus.
- **Warehouse:** stok bahan baku dan barang jadi di gudang pusat dan outlet, resep, produksi di central kitchen, transfer ke outlet, pembelian ke supplier, dan stock opname.
- **Finance:** jurnal otomatis dari penjualan, pembelian, dan payroll, hutang/piutang, pajak, dan laporan keuangan per outlet maupun konsolidasi.
- **HRIS:** data karyawan, jadwal, absensi, cuti, dan payroll, plus aplikasi self-service di ponsel karyawan.
- **Office:** pengaturan perusahaan, outlet, perangkat, user, role, dan konfigurasi.

## 2. Latar Belakang dan Tujuan

> Belum dikonfirmasi dengan client. Bagian ini diisi setelah diskusi dengan owner.

Hal yang perlu digali:
- Masalah utama dengan cara kerja saat ini (pencatatan manual, data tersebar, selisih stok, laporan terlambat, dan sejenisnya).
- Tujuan bisnis yang ingin dicapai dan cara mengukurnya.

## 3. Struktur Organisasi Client

**Satu company, banyak outlet, satu central kitchen / gudang pusat.**

```mermaid
flowchart TB
    C[Company] --> CK[Central kitchen / gudang pusat]
    C --> O1[Outlet 1]
    C --> O2[Outlet 2]
    C --> On[Outlet N]
    CK -- transfer bahan dan produk setengah jadi --> O1
    CK -- transfer --> O2
    CK -- transfer --> On
```

| Unit | Peran | Aplikasi yang dipakai |
|---|---|---|
| Company (kantor) | Master data, keuangan, HR, laporan konsolidasi | Backoffice |
| Central kitchen / gudang pusat | Menerima barang dari supplier, menyimpan stok, memproduksi bahan setengah jadi, mengirim ke outlet | Backoffice (Warehouse) |
| Outlet | Melayani pelanggan, mengelola stok outlet, meminta barang ke gudang pusat | POS, KDS, Backoffice (Warehouse, laporan outlet) |
| Karyawan (semua unit) | Absensi, jadwal, cuti, slip gaji | ESS |

Jumlah outlet saat ini dan target ke depan belum diketahui (lihat pertanyaan terbuka).

## 4. Model Layanan

Semua outlet melayani tiga tipe order:

| Tipe | Keterangan |
|---|---|
| **Dine-in** | Order di meja oleh waiter atau di kasir. Bill bisa tetap terbuka sampai pelanggan selesai, dengan split bill dan gabung meja |
| **Takeaway** | Bayar di kasir, pesanan dibawa pulang |
| **Delivery** | Lewat platform ojol (GoFood, GrabFood, dan lainnya). Bisa berbeda harga dan dipotong komisi platform |

## 5. Area Produk dan Aplikasi

| Area | Aplikasi | Pengguna utama |
|---|---|---|
| POS | `pos` (tablet, kasir dan waiter), `kds` (tablet dapur), laporan penjualan di `backoffice` | Kasir, waiter, supervisor, dapur, outlet manager |
| Warehouse | `backoffice` | Staf gudang pusat, staf central kitchen, outlet manager |
| Finance | `backoffice` | Finance, owner |
| HRIS | `backoffice` (admin), `ess` (ponsel karyawan) | HR, semua karyawan |
| Office | `backoffice` | Admin, owner |

Detail per area ada di [`README.md`](./README.md). Keputusan teknis ada di ADR-0001 sampai ADR-0008.

## 6. Alur Bisnis Utama

```mermaid
flowchart LR
    S[Supplier] -- purchase order dan penerimaan barang --> CK[Gudang pusat / central kitchen]
    CK -- produksi bahan setengah jadi --> CK
    CK -- transfer --> O[Stok outlet]
    O -- bahan terpakai sesuai resep --> POS[Penjualan di POS]
    POS -- penjualan --> FIN[Finance: jurnal penjualan]
    S -. tagihan supplier .-> FIN
    HR[HRIS: absensi dan payroll] -- beban gaji --> FIN
    FIN --> R[Laporan keuangan per outlet dan konsolidasi]
```

1. Gudang pusat membeli bahan dari supplier, lalu tagihannya menjadi hutang di Finance.
2. Central kitchen mengolah sebagian bahan menjadi produk setengah jadi.
3. Bahan dan produk setengah jadi ditransfer ke outlet sesuai permintaan.
4. Setiap penjualan di POS mengurangi stok outlet sesuai resep menu, dan menghasilkan jurnal penjualan.
5. Absensi dan payroll di HRIS menghasilkan jurnal beban gaji.
6. Finance menghasilkan laporan per outlet dan konsolidasi company.

Detail alur antar area akan ditulis di [`integrations.md`](./integrations.md).

## 7. Prinsip Produk

- **POS tidak boleh berhenti.** Transaksi tetap jalan saat internet putus atau lambat (ADR-0004).
- **Multi-outlet sejak awal.** Setiap data operasional terikat ke outlet atau lokasinya, dan laporan bisa per outlet maupun konsolidasi.
- **Satu sumber kebenaran.** Server memvalidasi ulang semua transaksi dari tablet, dan semua area memakai master data yang sama.
- **Otomatis antar area.** Penjualan, pembelian, dan payroll otomatis tercermin di stok dan jurnal, tanpa input ulang.
- **Jejak audit.** Aksi sensitif (void, refund, diskon, perubahan harga, penyesuaian stok) tercatat beserta pelaku dan approver-nya.

## 8. Stakeholder dan Persetujuan

| Peran | Siapa | Tanggung jawab |
|---|---|---|
| Approver requirement (client) | Owner | Menyetujui PRD area dan fitur |
| Pemilik produk dan teknis (internal) | Tech lead project | Menyusun requirement, arsitektur, dan prioritas teknis |
| Pemilik area (internal) | Ditentukan saat pembagian kerja | Menulis dan menjaga PRD area dan fiturnya |

## 9. Data Awal

Tidak ada data dari sistem lama yang perlu dimigrasi. Meski begitu, sistem tetap membutuhkan **data awal** sebelum go-live:

- Master data: outlet, meja, perangkat, user dan role, kategori dan menu, harga per outlet, bahan baku dan satuan, resep, supplier, dan karyawan.
- Saldo awal: stok awal per lokasi (stock opname awal) dan saldo awal akun keuangan.

Cara input data awal (manual lewat backoffice atau import dari file template) akan diputuskan di PRD area terkait.

## 10. Fase Rilis dan Timeline

Prioritas area, urutan fase rilis, dan target go-live **belum ditentukan**. Bagian ini diisi setelah diskusi dengan owner.

Usulan awal sebagai bahan diskusi (belum keputusan): POS dan Office lebih dulu karena menjadi dasar transaksi, lalu Warehouse, lalu Finance dan HRIS.

## 11. Asumsi

- Satu company. Tidak ada kebutuhan multi-company atau multi-brand dalam waktu dekat.
- Satu central kitchen / gudang pusat.
- Mata uang tunggal: IDR.
- Bahasa antarmuka: Indonesia.

## 12. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Berapa jumlah outlet saat ini, dan berapa targetnya dalam 1–3 tahun? | Owner | Terbuka | |
| 2 | Masalah utama dengan cara kerja saat ini, dan tujuan bisnis yang ingin dicapai? | Owner | Terbuka | |
| 3 | Apakah central kitchen juga melayani pelanggan (punya POS), atau murni gudang dan produksi? | Owner | Terbuka | |
| 4 | Apakah outlet boleh membeli langsung ke supplier, atau semua pembelian lewat gudang pusat? | Owner | Terbuka | |
| 5 | Delivery ojol: order diinput manual di POS, atau perlu integrasi langsung dengan platform? Platform apa saja yang dipakai? | Owner | Terbuka | |
| 6 | Apakah harga menu berbeda per outlet dan per channel (dine-in, takeaway, ojol)? | Owner | Terbuka | |
| 7 | Prioritas area, urutan fase rilis, dan target go-live? | Owner | Terbuka | |
| 8 | Apakah sudah ada identitas brand (logo, warna) untuk aplikasi? | Owner | Terbuka | |
| 9 | Apakah printer dapur cukup sebagai cadangan KDS saat internet putus (ADR-0007)? | Owner | Terbuka | |
| 10 | Apakah kebijakan "saat offline, meja hanya dilayani dari tablet yang membukanya" sudah disetujui secara tertulis (ADR-0004)? | Owner | Terbuka | |
