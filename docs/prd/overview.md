# Overview Produk: Seduhan Jodi

| | |
|---|---|
| **Status** | Draft |
| **Versi** | 0.7 |
| **Pemilik dokumen** | Tech lead project |
| **Approver (client)** | Owner |
| **Terakhir diperbarui** | 2026-12-29 |
| **Dokumen terkait** | [Index PRD](./README.md), [ADR](../architecture/adr/README.md), [ADR-0010](../architecture/adr/0010-separate-systems-per-management.md) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-24 | Tech lead project | Draft awal |
| 0.2 | 2026-12-25 | Tech lead project | Gudang pusat ternyata bisnis distributor terpisah (Yuli). Struktur dua company, area Distribution, alur, asumsi, dan pertanyaan terbuka direvisi (ADR-0009) |
| 0.3 | 2026-12-25 | Tech lead project | Jawaban owner untuk pertanyaan 4, 11–17: pembelian dan penyimpanan per outlet, pembukuan dipisah, harga khusus Yuli, satu HRIS dan satu tim HR, approval PO oleh manajemen Seduhan Jodi, master supplier di kantor dengan outlet bebas memilih supplier |
| 0.4 | 2026-12-25 | Tech lead project | Yuli dan Seduhan Jodi menjadi dua sistem terpisah dengan database dan deployment sendiri dalam satu monorepo, integrasi menyusul, sistem Yuli dikerjakan lebih dulu (ADR-0010 menggantikan ADR-0009) |
| 0.5 | 2026-12-25 | Tech lead project | Area Warehouse diganti nama menjadi Inventory (kode `INV`), dan PRD disusun per sistem (ADR-0013) |
| 0.6 | 2026-12-29 | Tech lead project | Aplikasi web sistem Seduhan Jodi memakai folder `apps/cafe` dan backend `apps/cafe-api`, sejajar dengan `apps/warehouse` dan `apps/warehouse-api`; nama yang tampil ke user tetap pertanyaan 18 |
| 0.7 | 2026-12-29 | Developer warehouse | Catatan pertanyaan 8: warna utama sistem warehouse dipilih (petrol), logo dan warna cafe masih terbuka |

---

## 1. Ringkasan

Proyek ini membangun **dua sistem terpisah** untuk dua bisnis milik owner yang sama, dari satu kode (monorepo):

- **Sistem Yuli:** distributor bahan dan perlengkapan yang memasok outlet Seduhan Jodi dan cafe lain. **Dikerjakan lebih dulu.**
- **Sistem Seduhan Jodi:** jaringan kafe dengan banyak outlet.

Setiap sistem punya aplikasi, database, dan deployment sendiri. Keduanya belum terhubung di fase awal. Integrasi menyusul (lihat [bagian 6](#6-alur-bisnis-utama)).

Area produk per sistem:

| Area | Sistem Yuli | Sistem Seduhan Jodi |
|---|---|---|
| **Inventory** | Stok gudang, pembelian ke supplier, stock opname | Stok outlet, resep, pembelian outlet ke supplier (termasuk Yuli), stock opname |
| **Distribution** | Penjualan B2B ke customer (cafe lain dan Seduhan Jodi): sales order, pengiriman, invoice, piutang | Tidak dipakai |
| **POS** | Tidak dipakai | Pemesanan dine-in, takeaway, dan delivery, pembayaran, shift kasir, dan tampilan dapur, tetap jalan saat internet putus |
| **Finance** | Pembukuan Yuli | Pembukuan Seduhan Jodi, per outlet dan konsolidasi |
| **HRIS** | Diputuskan nanti | Data karyawan, jadwal, absensi, cuti, payroll, aplikasi ESS |
| **Office** | Company, gudang, user, role, pengaturan | Company, outlet, perangkat, user, role, pengaturan |

## 2. Latar Belakang dan Tujuan

> Belum dikonfirmasi dengan client. Bagian ini diisi setelah diskusi dengan owner.

Hal yang perlu digali:
- Masalah utama dengan cara kerja saat ini (pencatatan manual, data tersebar, selisih stok, laporan terlambat, dan sejenisnya).
- Tujuan bisnis yang ingin dicapai dan cara mengukurnya.

## 3. Struktur Organisasi Client

**Satu owner, dua manajemen, dua sistem.** Yuli (distributor B2B) dan Seduhan Jodi (kafe, banyak outlet) dikelola manajemen yang berbeda, dan Yuli harus benar-benar berdiri sendiri. Keputusan teknisnya ada di [ADR-0010](../architecture/adr/0010-separate-systems-per-management.md).

```mermaid
flowchart TB
    OWN[Owner] --> Y[Sistem Yuli]
    OWN --> SJ[Sistem Seduhan Jodi]
    Y --> G[Gudang Yuli]
    SJ --> O1[Outlet 1]
    SJ --> O2[Outlet 2]
    SJ --> On[Outlet N]
    SUP[Supplier lain] -- jual --> G
    SUP -- jual --> O1
    G -- jual dan kirim --> O1
    G -- jual dan kirim --> O2
    G -- jual dan kirim --> On
    G -- jual dan kirim --> CL[Cafe lain di luar grup]
```

| Unit | Sistem | Peran | Aplikasi yang dipakai |
|---|---|---|---|
| Manajemen dan gudang Yuli | Yuli | Membeli dari supplier, menyimpan di gudang, menjual dan mengirim ke customer B2B. Tidak memproduksi, dan saat ini tidak berjualan eceran | `warehouse` (web) |
| Kantor Seduhan Jodi | Seduhan Jodi | Master data (termasuk daftar supplier dan barang untuk semua outlet), approval PO outlet, keuangan, laporan | `cafe` (web) |
| Outlet Seduhan Jodi | Seduhan Jodi | Melayani pelanggan, membeli barang sendiri ke Yuli dan supplier lain, menerima dan menyimpan stok outlet | POS, KDS, `cafe` |
| Owner | Keduanya | Memantau kedua bisnis, dengan akun di masing-masing sistem | `warehouse` dan `cafe` |
| HR | Diputuskan nanti | Satu tim HR untuk karyawan kedua bisnis | Diputuskan nanti |
| Karyawan | Seduhan Jodi (Yuli diputuskan nanti) | Absensi, jadwal, cuti, slip gaji | ESS |

Data, database, dan pembukuan kedua bisnis **terpisah total**. Bagi Yuli, Seduhan Jodi adalah customer. Bagi Seduhan Jodi, Yuli adalah supplier. Yuli memberi harga khusus untuk Seduhan Jodi. Di fase awal, pesanan di antara keduanya diinput di masing-masing sistem.

Jumlah outlet saat ini dan target ke depan belum diketahui (lihat pertanyaan terbuka).

## 4. Model Layanan

Semua outlet melayani tiga tipe order:

| Tipe | Keterangan |
|---|---|
| **Dine-in** | Order di meja oleh waiter atau di kasir. Bill bisa tetap terbuka sampai pelanggan selesai, dengan split bill dan gabung meja |
| **Takeaway** | Bayar di kasir, pesanan dibawa pulang |
| **Delivery** | Lewat platform ojol (GoFood, GrabFood, dan lainnya). Bisa berbeda harga dan dipotong komisi platform |

## 5. Area Produk dan Aplikasi

| Sistem | Aplikasi | Area | Pengguna utama |
|---|---|---|---|
| Yuli | `warehouse` (web) | Inventory, Distribution, Finance, Office | Staf gudang Yuli, admin penjualan Yuli, purchasing Yuli, finance Yuli, owner |
| Seduhan Jodi | `pos` (tablet) | POS | Kasir, waiter, supervisor |
| Seduhan Jodi | `kds` (tablet dapur) | POS | Dapur dan bar |
| Seduhan Jodi | `cafe` (web) | POS (menu, laporan, shift), Inventory, Finance, HRIS, Office | Outlet manager, finance, HR, admin sistem, owner |
| Seduhan Jodi | `ess` (ponsel) | HRIS | Semua karyawan |

Detail per area ada di [`README.md`](./README.md). Keputusan teknis ada di ADR-0001 sampai ADR-0010.

## 6. Alur Bisnis Utama

```mermaid
flowchart LR
    subgraph Y[Sistem Yuli]
        SY[Supplier] -- PO dan penerimaan barang --> G[Gudang Yuli]
        G -- sales order, pengiriman, invoice --> CY[Customer: cafe lain dan Seduhan Jodi]
        G --> FY[Finance Yuli]
    end
    subgraph SJ[Sistem Seduhan Jodi]
        SS[Supplier, termasuk Yuli] -- PO dan penerimaan barang --> O[Stok outlet]
        O -- bahan terpakai sesuai resep --> POS[Penjualan di POS]
        POS --> FS[Finance Seduhan Jodi]
        HR[HRIS: payroll] --> FS
    end
    CY -. fase 2: integrasi API/webhook .- SS
```

**Fase awal (dua sistem mandiri):**
1. Yuli membeli dari supplier, menyimpan di gudang, lalu menjual ke customer: cafe lain dan outlet Seduhan Jodi.
2. Setiap outlet Seduhan Jodi membeli sendiri ke Yuli dan supplier lain lewat PO yang disetujui manajemen Seduhan Jodi. PO ke Yuli juga dicatat Yuli sebagai sales order di sistem Yuli.
3. Setiap penjualan di POS mengurangi stok outlet sesuai resep menu dan menghasilkan jurnal penjualan.
4. Payroll menghasilkan jurnal beban gaji.
5. Setiap sistem menghasilkan laporannya sendiri.

**Fase 2 (integrasi):** PO outlet ke Yuli otomatis menjadi draft sales order di Yuli, dan pengiriman Yuli otomatis menjadi draft penerimaan barang di outlet, lewat API atau webhook. Laporan gabungan owner menarik ringkasan dari kedua sistem.

Detail alur ada di [`integrations.md`](./integrations.md).

## 7. Prinsip Produk

- **POS tidak boleh berhenti.** Transaksi tetap jalan saat internet putus atau lambat (ADR-0004).
- **Dua sistem yang berdiri sendiri.** Yuli dan Seduhan Jodi punya data, database, dan deployment sendiri. Gangguan di satu sistem tidak menghentikan yang lain.
- **Multi-outlet sejak awal** di sistem Seduhan Jodi. Data operasional terikat ke outlet atau lokasinya, dan laporan bisa per outlet maupun konsolidasi.
- **Satu sumber kebenaran per sistem.** Server memvalidasi ulang semua transaksi dari tablet, dan semua area dalam satu sistem memakai master data yang sama.
- **Otomatis antar area.** Penjualan, pembelian, dan payroll otomatis tercermin di stok dan jurnal dalam sistemnya. Otomasi antar sistem menyusul di fase 2.
- **Jejak audit.** Aksi sensitif (void, refund, diskon, perubahan harga, penyesuaian stok) tercatat beserta pelaku dan approver-nya.

## 8. Stakeholder dan Persetujuan

| Peran | Siapa | Tanggung jawab |
|---|---|---|
| Approver requirement (client) | Owner | Menyetujui PRD area dan fitur untuk kedua sistem |
| Pemilik produk dan teknis (internal) | Tech lead project | Menyusun requirement, arsitektur, dan prioritas teknis |
| Pemilik area (internal) | Ditentukan saat pembagian kerja | Menulis dan menjaga PRD area dan fiturnya |

## 9. Data Awal

Tidak ada data dari sistem lama yang perlu dimigrasi. Meski begitu, setiap sistem membutuhkan **data awal** sebelum go-live:

- Sistem Yuli: company, gudang, user dan role, barang dan satuan, supplier, customer dan daftar harga (termasuk harga khusus Seduhan Jodi).
- Sistem Seduhan Jodi: company, outlet, meja, perangkat, user dan role, kategori dan menu, harga per outlet, barang dan satuan, resep, supplier (termasuk Yuli), dan karyawan.
- Saldo awal per sistem: stok awal per lokasi (stock opname awal), saldo awal akun keuangan, hutang dan piutang yang masih berjalan.

Cara input data awal (manual lewat aplikasi web atau import dari file template) akan diputuskan di PRD area terkait.

## 10. Fase Rilis dan Timeline

**Sistem Yuli dikerjakan lebih dulu** (keputusan owner, ADR-0010): Inventory, Distribution, Finance, dan Office di aplikasi `warehouse`. Sistem Seduhan Jodi menyusul. Integrasi kedua sistem dan laporan gabungan owner masuk fase 2.

Urutan area di dalam sistem Seduhan Jodi dan target go-live masing-masing sistem **belum ditentukan**.

## 11. Asumsi

- Dua bisnis milik owner yang sama, masing-masing dengan sistem sendiri: Yuli dan Seduhan Jodi. Tidak ada kebutuhan multi-brand dalam waktu dekat.
- Yuli memiliki satu gudang, membeli lalu menjual kembali tanpa produksi, dan saat ini hanya berjualan B2B.
- Seduhan Jodi tidak punya gudang sendiri. Setiap outlet membeli, menerima, dan menyimpan barangnya sendiri.
- Pembukuan kedua bisnis terpisah. Lokasi HRIS untuk karyawan Yuli diputuskan nanti.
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
| 7 | Prioritas area, urutan fase rilis, dan target go-live? | Owner | Sebagian dijawab | Sistem Yuli lebih dulu. Urutan area Seduhan Jodi dan target go-live belum ditentukan |
| 8 | Apakah sudah ada identitas brand (logo, warna) untuk aplikasi? | Owner | Terbuka | Warna utama sistem warehouse dipilih developer 2026-12-29: petrol (`web-foundation.md` K4), bisa diganti lewat file seed. Logo dan warna sistem cafe masih terbuka |
| 9 | Apakah printer dapur cukup sebagai cadangan KDS saat internet putus (ADR-0007)? | Owner | Terbuka | |
| 10 | Apakah kebijakan "saat offline, meja hanya dilayani dari tablet yang membukanya" sudah disetujui secara tertulis (ADR-0004)? | Owner | Terbuka | |
| 11 | Apakah Seduhan Jodi punya gudang atau dapur produksi sendiri, atau semua barang dikirim langsung ke outlet? | Owner | Dijawab | Barang dikirim langsung ke outlet dan disimpan di outlet masing-masing |
| 12 | Apakah Yuli badan usaha terpisah dengan pembukuan dan pajak sendiri (NPWP berbeda)? | Owner | Dijawab | Pembukuan tidak dicampur karena manajemennya berbeda |
| 13 | Apakah penjualan Yuli ke Seduhan Jodi memakai harga khusus atau sama dengan cafe lain? | Owner | Dijawab | Ada perlakuan harga khusus untuk Seduhan Jodi. Bentuknya (daftar harga khusus, diskon persen, atau lainnya) dibahas di PRD Distribution |
| 14 | Apakah karyawan Yuli juga memakai HRIS dan payroll di sistem ini? | Owner | Dibuka lagi | Awalnya satu HRIS. Setelah sistem dipisah (ADR-0010), apakah karyawan Yuli memakai HRIS sistem Seduhan Jodi atau HRIS di sistem Yuli diputuskan nanti |
| 15 | Siapa yang mengelola data supplier dan mapping barang Seduhan Jodi: kantor untuk semua outlet, atau tiap outlet sendiri? Apakah tiap outlet bebas memilih supplier? | Owner | Dijawab | Cenderung dikelola kantor untuk semua outlet. Outlet bebas memilih supplier. Cara outlet membeli ke supplier yang belum terdaftar ditetapkan di PRD Inventory |
| 16 | Apakah tim HR satu untuk kedua company, atau tiap company punya HR sendiri? | Owner | Dijawab | Satu tim HR untuk kedua company |
| 17 | Apakah PO dari outlet butuh approval (misalnya di atas nilai tertentu), dan oleh siapa? | Owner | Dijawab | Ya, disetujui manajemen Seduhan Jodi. Batas nilai dan siapa tepatnya ditetapkan di PRD Inventory |
| 18 | Apa nama aplikasi web sistem Seduhan Jodi? | Owner, tech lead | Terbuka | Nama teknis (folder dan package) sudah ditetapkan tech lead: `apps/cafe` dan `apps/cafe-api`. Nama yang tampil ke user menunggu owner |
| 19 | Seberapa beda tampilan (layout, warna, logo) yang diinginkan untuk aplikasi Yuli dan Seduhan Jodi? Apakah butuh alamat web terpisah? | Owner | Terbuka | |
| 20 | Kapan integrasi kedua sistem dan laporan gabungan owner dibutuhkan? | Owner | Terbuka | |
