# Overview Produk: Seduhan Jodi

| | |
|---|---|
| **Status** | Draft |
| **Versi** | 0.3 |
| **Pemilik dokumen** | Tech lead project |
| **Approver (client)** | Owner |
| **Terakhir diperbarui** | 2026-12-25 |
| **Dokumen terkait** | [Index PRD](./README.md), [ADR](../architecture/adr/README.md) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-24 | Tech lead project | Draft awal |
| 0.3 | 2026-12-25 | Tech lead project | Jawaban owner untuk pertanyaan 4, 11–17: pembelian dan penyimpanan per outlet, pembukuan dipisah, harga khusus Yuli, satu HRIS dan satu tim HR, approval PO oleh manajemen Seduhan Jodi, master supplier di kantor dengan outlet bebas memilih supplier |
| 0.2 | 2026-12-25 | Tech lead project | Gudang pusat ternyata bisnis distributor terpisah (Yuli). Struktur dua company, area Distribution, alur, asumsi, dan pertanyaan terbuka direvisi (ADR-0009) |

---

## 1. Ringkasan

Seduhan Jodi adalah sistem ERP untuk dua bisnis milik owner yang sama: **Seduhan Jodi**, jaringan kafe dengan banyak outlet, dan **Yuli**, distributor bahan dan perlengkapan yang memasok outlet Seduhan Jodi dan cafe lain. Sistem menyatukan operasional keduanya dalam satu platform, dengan data tiap bisnis tetap terpisah:

- **POS:** pemesanan dine-in, takeaway, dan delivery, pembayaran, shift kasir, dan tampilan dapur, berjalan di tablet dan tetap bisa dipakai saat internet putus.
- **Warehouse:** stok di outlet Seduhan Jodi dan gudang Yuli, resep, pembelian ke supplier, dan stock opname.
- **Distribution:** penjualan B2B Yuli ke customer-nya (outlet Seduhan Jodi dan cafe lain): sales order, pengiriman, invoice, dan piutang.
- **Finance:** jurnal otomatis dari penjualan, pembelian, dan payroll, hutang/piutang, pajak, dan laporan keuangan per company dan per outlet, plus laporan gabungan untuk owner.
- **HRIS:** data karyawan, jadwal, absensi, cuti, dan payroll, plus aplikasi self-service di ponsel karyawan.
- **Office:** pengaturan company, outlet, gudang, perangkat, user, role, dan konfigurasi.

## 2. Latar Belakang dan Tujuan

> Belum dikonfirmasi dengan client. Bagian ini diisi setelah diskusi dengan owner.

Hal yang perlu digali:
- Masalah utama dengan cara kerja saat ini (pencatatan manual, data tersebar, selisih stok, laporan terlambat, dan sejenisnya).
- Tujuan bisnis yang ingin dicapai dan cara mengukurnya.

## 3. Struktur Organisasi Client

**Satu owner, dua company:** Seduhan Jodi (kafe, banyak outlet) dan Yuli (distributor B2B). Keduanya dikelola manajemen yang berbeda. Keputusan teknisnya ada di [ADR-0009](../architecture/adr/0009-multi-company-and-distribution-module.md).

```mermaid
flowchart TB
    OWN[Owner] --> SJ[Company: Seduhan Jodi]
    OWN --> Y[Company: Yuli]
    SJ --> O1[Outlet 1]
    SJ --> O2[Outlet 2]
    SJ --> On[Outlet N]
    Y --> G[Gudang Yuli]
    SUP[Supplier lain] -- jual --> Y
    SUP -- jual --> SJ
    G -- jual dan kirim --> O1
    G -- jual dan kirim --> O2
    G -- jual dan kirim --> On
    G -- jual dan kirim --> CL[Cafe lain di luar grup]
```

| Unit | Peran | Aplikasi yang dipakai |
|---|---|---|
| Kantor Seduhan Jodi | Master data (termasuk daftar supplier dan barang untuk semua outlet), approval PO outlet, keuangan, laporan Seduhan Jodi | Backoffice |
| Outlet Seduhan Jodi | Melayani pelanggan, membeli barang sendiri ke Yuli dan supplier lain, menerima dan menyimpan stok outlet | POS, KDS, Backoffice (Warehouse, laporan outlet) |
| Yuli | Membeli dari supplier, menyimpan di gudang, menjual dan mengirim ke customer B2B. Tidak memproduksi, dan saat ini tidak berjualan eceran | Backoffice (Warehouse, Distribution, Finance) |
| Owner | Memantau kedua bisnis, laporan per company dan gabungan | Backoffice |
| HR | Satu tim HR dan satu HRIS untuk karyawan kedua company | Backoffice |
| Karyawan (semua unit) | Absensi, jadwal, cuti, slip gaji | ESS |

Data dan pembukuan kedua company **tidak dicampur**. Hubungan Yuli dan Seduhan Jodi adalah **jual-beli antar company**, bukan transfer stok internal, dan Yuli memberi harga khusus untuk Seduhan Jodi. Bagi Yuli, Seduhan Jodi adalah customer. Bagi Seduhan Jodi, Yuli adalah supplier. Bedanya dengan pihak luar, pesanan di antara keduanya bisa mengalir otomatis tanpa input ulang.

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
| Warehouse | `backoffice` | Outlet manager, purchasing Seduhan Jodi, staf gudang Yuli |
| Distribution | `backoffice` | Admin penjualan Yuli, staf gudang Yuli |
| Finance | `backoffice` | Finance, owner |
| HRIS | `backoffice` (admin), `ess` (ponsel karyawan) | HR, semua karyawan |
| Office | `backoffice` | Admin sistem, owner |

Detail per area ada di [`README.md`](./README.md). Keputusan teknis ada di ADR-0001 sampai ADR-0009.

## 6. Alur Bisnis Utama

```mermaid
flowchart LR
    S[Supplier] -- PO dan penerimaan barang --> Y[Gudang Yuli]
    Y -- sales order, pengiriman, invoice --> O[Stok outlet Seduhan Jodi]
    Y -- sales order, pengiriman, invoice --> CL[Cafe lain]
    S -- PO dan penerimaan barang --> O
    O -- bahan terpakai sesuai resep --> POS[Penjualan di POS]
    POS -- penjualan --> FSJ[Finance Seduhan Jodi]
    Y -- penjualan dan piutang --> FY[Finance Yuli]
    HR[HRIS: absensi dan payroll] -- beban gaji --> FSJ
    HR -- beban gaji --> FY
    FSJ --> R[Laporan per company dan gabungan owner]
    FY --> R
```

1. Yuli membeli dari supplier. Tagihannya menjadi hutang di Finance Yuli.
2. Setiap outlet Seduhan Jodi memesan sendiri ke Yuli lewat PO. Pesanan otomatis masuk sebagai sales order di Yuli, dengan harga khusus untuk Seduhan Jodi.
3. Yuli mengirim barang dan menerbitkan invoice. Outlet Seduhan Jodi menerima barang, lalu stok outlet bertambah dan tercatat hutang ke Yuli.
4. Yuli juga menjual ke cafe lain dengan proses yang sama.
5. Outlet Seduhan Jodi juga membeli sendiri dari supplier lain.
6. Setiap penjualan di POS mengurangi stok outlet sesuai resep menu dan menghasilkan jurnal penjualan.
7. Absensi dan payroll di HRIS menghasilkan jurnal beban gaji di company masing-masing.
8. Finance menghasilkan laporan per company dan per outlet. Laporan gabungan owner mengeliminasi transaksi antar company.

Detail alur antar area akan ditulis di [`integrations.md`](./integrations.md).

## 7. Prinsip Produk

- **POS tidak boleh berhenti.** Transaksi tetap jalan saat internet putus atau lambat (ADR-0004).
- **Multi-company dan multi-outlet sejak awal.** Setiap data terikat ke company-nya, dan data operasional ke outlet atau lokasinya. Manajemen satu company tidak bisa melihat data company lain. Laporan bisa per outlet, per company, maupun gabungan untuk owner.
- **Satu sumber kebenaran.** Server memvalidasi ulang semua transaksi dari tablet, dan semua area memakai master data yang sama.
- **Otomatis antar area dan antar company.** Penjualan, pembelian, dan payroll otomatis tercermin di stok dan jurnal. Pesanan Seduhan Jodi ke Yuli cukup diinput sekali.
- **Jejak audit.** Aksi sensitif (void, refund, diskon, perubahan harga, penyesuaian stok) tercatat beserta pelaku dan approver-nya.

## 8. Stakeholder dan Persetujuan

| Peran | Siapa | Tanggung jawab |
|---|---|---|
| Approver requirement (client) | Owner | Menyetujui PRD area dan fitur untuk kedua company |
| Pemilik produk dan teknis (internal) | Tech lead project | Menyusun requirement, arsitektur, dan prioritas teknis |
| Pemilik area (internal) | Ditentukan saat pembagian kerja | Menulis dan menjaga PRD area dan fiturnya |

## 9. Data Awal

Tidak ada data dari sistem lama yang perlu dimigrasi. Meski begitu, sistem tetap membutuhkan **data awal** sebelum go-live:

- Master data: company, outlet, gudang, meja, perangkat, user dan role, kategori dan menu, harga per outlet, barang dan satuan per company, resep, supplier, customer Yuli, mapping barang Seduhan Jodi ke barang Yuli, dan karyawan.
- Saldo awal: stok awal per lokasi (stock opname awal), saldo awal akun keuangan, hutang dan piutang yang masih berjalan, per company.

Cara input data awal (manual lewat backoffice atau import dari file template) akan diputuskan di PRD area terkait.

## 10. Fase Rilis dan Timeline

Prioritas area, urutan fase rilis, dan target go-live **belum ditentukan**. Bagian ini diisi setelah diskusi dengan owner.

Usulan awal sebagai bahan diskusi (belum keputusan): POS dan Office lebih dulu karena menjadi dasar transaksi, lalu Warehouse dan Distribution, lalu Finance dan HRIS.

## 11. Asumsi

- Dua company milik owner yang sama: Seduhan Jodi dan Yuli. Tidak ada kebutuhan multi-brand dalam waktu dekat.
- Yuli memiliki satu gudang, membeli lalu menjual kembali tanpa produksi, dan saat ini hanya berjualan B2B.
- Seduhan Jodi tidak punya gudang sendiri. Setiap outlet membeli, menerima, dan menyimpan barangnya sendiri.
- Pembukuan kedua company terpisah. Satu HRIS untuk karyawan kedua company.
- Mata uang tunggal: IDR.
- Bahasa antarmuka: Indonesia.

## 12. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Berapa jumlah outlet saat ini, dan berapa targetnya dalam 1–3 tahun? | Owner | Terbuka | |
| 2 | Masalah utama dengan cara kerja saat ini, dan tujuan bisnis yang ingin dicapai? | Owner | Terbuka | |
| ~~3~~ | ~~Apakah central kitchen juga melayani pelanggan (punya POS), atau murni gudang dan produksi?~~ Tidak berlaku: gudang pusat ternyata bisnis distributor terpisah (Yuli) | Owner | Ditutup | Yuli hanya B2B, tanpa POS dan tanpa produksi |
| 4 | Apakah outlet boleh membeli langsung ke supplier, atau semua pembelian lewat gudang pusat? | Owner | Dijawab | Pembelian dilakukan di setiap outlet, ke Yuli maupun supplier lain |
| 5 | Delivery ojol: order diinput manual di POS, atau perlu integrasi langsung dengan platform? Platform apa saja yang dipakai? | Owner | Terbuka | |
| 6 | Apakah harga menu berbeda per outlet dan per channel (dine-in, takeaway, ojol)? | Owner | Terbuka | |
| 7 | Prioritas area, urutan fase rilis, dan target go-live? | Owner | Terbuka | |
| 8 | Apakah sudah ada identitas brand (logo, warna) untuk aplikasi? | Owner | Terbuka | |
| 9 | Apakah printer dapur cukup sebagai cadangan KDS saat internet putus (ADR-0007)? | Owner | Terbuka | |
| 10 | Apakah kebijakan "saat offline, meja hanya dilayani dari tablet yang membukanya" sudah disetujui secara tertulis (ADR-0004)? | Owner | Terbuka | |
| 11 | Apakah Seduhan Jodi punya gudang atau dapur produksi sendiri, atau semua barang dikirim langsung ke outlet? | Owner | Dijawab | Barang dikirim langsung ke outlet dan disimpan di outlet masing-masing |
| 12 | Apakah Yuli badan usaha terpisah dengan pembukuan dan pajak sendiri (NPWP berbeda)? | Owner | Dijawab | Pembukuan tidak dicampur karena manajemennya berbeda |
| 13 | Apakah penjualan Yuli ke Seduhan Jodi memakai harga khusus atau sama dengan cafe lain? | Owner | Dijawab | Ada perlakuan harga khusus untuk Seduhan Jodi. Bentuknya (daftar harga khusus, diskon persen, atau lainnya) dibahas di PRD Distribution |
| 14 | Apakah karyawan Yuli juga memakai HRIS dan payroll di sistem ini? | Owner | Dijawab | Ya, direncanakan dalam satu HRIS |
| 15 | Siapa yang mengelola data supplier dan mapping barang Seduhan Jodi: kantor untuk semua outlet, atau tiap outlet sendiri? Apakah tiap outlet bebas memilih supplier? | Owner | Dijawab | Cenderung dikelola kantor untuk semua outlet. Outlet bebas memilih supplier. Cara outlet membeli ke supplier yang belum terdaftar ditetapkan di PRD Warehouse |
| 16 | Apakah tim HR satu untuk kedua company, atau tiap company punya HR sendiri? | Owner | Dijawab | Satu tim HR untuk kedua company |
| 17 | Apakah PO dari outlet butuh approval (misalnya di atas nilai tertentu), dan oleh siapa? | Owner | Dijawab | Ya, disetujui manajemen Seduhan Jodi. Batas nilai dan siapa tepatnya ditetapkan di PRD Warehouse |
