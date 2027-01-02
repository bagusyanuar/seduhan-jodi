# Spek Modul Bersama: `inventory` (Barang, Satuan, Stok)

| | |
|---|---|
| **Modul** | `packages/go-core/modules/inventory` |
| **Kode ID** | `CORE-INVENTORY` |
| **Dipakai oleh** | Sistem warehouse (`apps/warehouse-api`) dan sistem cafe (`apps/cafe-api`) |
| **Status** | Draft |
| **Versi** | 0.7 |
| **Pemilik** | Bersama (ADR-0011): ditulis developer sistem warehouse, direview developer sistem cafe |
| **Terakhir diperbarui** | 2027-01-02 |
| **Dokumen terkait** | [ADR-0008](../adr/0008-database-and-migration-strategy.md), [ADR-0010](../adr/0010-separate-systems-per-management.md), [ADR-0013](../adr/0013-docs-per-system.md), rule `money-precision.md`, rule `multi-outlet.md`, [Glossary bagian 7](../../prd/glossary.md#7-inventory-stok-dan-resep), PRD fitur warehouse [Barang dan satuan](../../prd/warehouse/inventory/features/item/prd.md), [Stok dan kartu stok](../../prd/warehouse/inventory/features/stock/prd.md), [Stock opname](../../prd/warehouse/inventory/features/stock-count/prd.md), dan [Penyesuaian stok dan waste](../../prd/warehouse/inventory/features/stock-adjustment/prd.md), [Integrasi](../../prd/integrations.md) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal: barang, kategori, satuan, konversi, barcode, pelacakan kadaluarsa, stok minimum. Aturan stok dan mutasi menyusul bersama PRD fitur `STK` |
| 0.2 | 2026-12-25 | Tech lead project | Bagian stok: mutasi, kebijakan stok minus, reservasi, valuasi rata-rata bergerak, batch dan FEFO, tampilan satuan campuran. Opname dan penyesuaian menyusul bersama `OPN` dan `ADJ` |
| 0.3 | 2026-12-25 | Tech lead project | Bagian stock opname (snapshot, pembekuan, hitung buta, saldo awal) dan penyesuaian stok dan waste (alasan, approval) |
| 0.4 | 2026-12-25 | Tech lead project | Konsumsi event pembatalan penerimaan dari modul `procurement` |
| 0.5 | 2026-12-25 | Tech lead project | Koreksi nilai stok dari selisih harga tagihan supplier (mutasi `cost_adjustment`) dan retur pembelian |
| 0.6 | 2026-12-25 | Tech lead project | Konsumsi retur penjualan; rujukan katalog event |
| 0.7 | 2027-01-02 | Developer sistem warehouse | Aturan perubahan "boleh desimal" (BR-CORE-INVENTORY-060), soft delete barang, `company_id` satuan barang, rujukan [kontrak teknis](./inventory-contract.md) |

---

## 1. Tujuan Dokumen

Spek ini berisi **perilaku modul `inventory` yang sama di kedua sistem**. Kodenya satu, jadi aturannya ditulis sekali di sini (ADR-0013).

- PRD inventory setiap sistem berisi kebutuhan pengguna sistem itu dan **merujuk** aturan di sini.
- Kebutuhan yang hanya dipakai satu sistem (misalnya resep dan pemakaian resep di sistem cafe) **tidak** ditulis di sini, melainkan di PRD sistem itu.
- Jika satu sistem butuh perilaku berbeda, aturannya menjadi **opsi konfigurasi** atau **atribut data** di spek ini. Kode tidak boleh bercabang berdasarkan nama sistem atau company.
- Perubahan spek ini lewat PR yang direview pemilik kedua sistem.

Setiap sistem punya **master barang sendiri** di databasenya (ADR-0010). Tidak ada master barang bersama.

Versi ini mencakup barang, satuan, stok, stock opname, serta penyesuaian stok dan waste.

## 2. Business Rules

### 2.1 Barang

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-001 | Barang milik satu company. **Kode barang** unik di dalam company, dibandingkan tanpa membedakan huruf besar-kecil dan tanpa spasi di awal atau akhir, termasuk terhadap barang nonaktif. | `KPI-001` = ` kpi-001 ` |
| BR-CORE-INVENTORY-002 | Setiap barang punya **tipe barang**: `raw` (bahan baku), `semi_finished` (setengah jadi), `merchandise` (barang dagang), `supply` (perlengkapan). Tipe yang boleh dipilih di satu sistem adalah konfigurasi sistem itu. | Sistem warehouse hanya mengizinkan `merchandise` (Yuli tidak mengolah barang). |
| BR-CORE-INVENTORY-003 | Barang yang sudah dipakai di dokumen atau punya mutasi stok **tidak bisa dihapus**, hanya dinonaktifkan. Barang yang belum pernah dipakai boleh dihapus. | |
| BR-CORE-INVENTORY-004 | Barang nonaktif tidak muncul di lookup dan tidak bisa dipakai di dokumen baru. Dokumen yang sudah ada tetap bisa diproses sampai selesai. | PO yang sudah disetujui tetap bisa diterima walaupun barangnya dinonaktifkan. |
| BR-CORE-INVENTORY-005 | Barang yang masih punya stok di lokasi mana pun tidak bisa dinonaktifkan. Stok harus dikeluarkan atau disesuaikan menjadi nol lebih dulu. | |

### 2.2 Kategori

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-006 | Kategori barang berupa daftar **satu level** (tanpa subkategori), milik satu company, dengan nama unik di dalam company. | Kopi, Susu, Sirup, Kemasan |
| BR-CORE-INVENTORY-007 | Satu barang punya paling banyak satu kategori. Kategori yang masih dipakai barang aktif tidak bisa dinonaktifkan. | |

### 2.3 Satuan dan konversi

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-008 | **Satuan** (UoM) adalah daftar milik company dengan kode unik, misalnya `gr`, `ml`, `pcs`, `ktn`. Setiap satuan punya penanda **boleh desimal**. | `kg` boleh desimal; `pcs` dan `ktn` tidak. |
| BR-CORE-INVENTORY-009 | Setiap barang punya tepat satu **satuan dasar**. Stok, mutasi, dan resep disimpan dalam satuan dasar. | Satuan dasar susu UHT = `pcs` (kotak 1 liter). |
| BR-CORE-INVENTORY-010 | Barang boleh punya **satuan tambahan**, masing-masing dengan **faktor konversi** ke satuan dasar: jumlah satuan dasar dalam 1 satuan tambahan. Faktor lebih dari 0, desimal 4 angka (`NUMERIC(14,4)`). Satuan dasar selalu berfaktor 1. Satu satuan hanya muncul sekali per barang. | Susu UHT: `ktn` faktor 12. Gula: satuan dasar `gr`, `sak` faktor 50.000. |
| BR-CORE-INVENTORY-011 | Konversi ke satuan dasar: `jumlah dasar = jumlah × faktor`. Konversi antar dua satuan tambahan selalu lewat satuan dasar. Hasil dibulatkan ke 4 angka desimal (half up). | Kirim 3 `ktn` + 5 `pcs` susu UHT = 3 × 12 + 5 × 1 = 41 `pcs`. Gula 0,5 `sak` = 0,5 × 50.000 = 25.000 `gr`. |
| BR-CORE-INVENTORY-012 | Jumlah dalam satuan yang tidak boleh desimal harus bilangan bulat, di semua dokumen. | 2,5 `ktn` ditolak. 2,5 `kg` diterima. |
| BR-CORE-INVENTORY-013 | Satuan dasar barang **tidak bisa diubah** setelah barang dipakai di dokumen atau punya mutasi. | |
| BR-CORE-INVENTORY-014 | Faktor konversi satuan tambahan **tidak bisa diubah** setelah satuan itu dipakai di dokumen barang tersebut. Jika isi kemasan berubah, tambahkan satuan baru dan nonaktifkan yang lama. Satuan tambahan yang belum dipakai boleh diubah atau dihapus. | Supplier mengganti karton isi 12 menjadi isi 24: tambah satuan `ktn24` faktor 24, nonaktifkan `ktn`. Dokumen lama tetap terbaca isi 12. |
| BR-CORE-INVENTORY-015 | Barang bisa menandai satu **satuan beli bawaan** dan satu **satuan jual bawaan** dari satuannya (dasar atau tambahan). Keduanya hanya isian awal di dokumen dan boleh diganti pengguna. Satuan beli per supplier diatur di modul `procurement`. | Susu UHT: beli bawaan `ktn`, jual bawaan `pcs`. |
| BR-CORE-INVENTORY-016 | Satuan dari daftar company yang masih dipakai barang aktif tidak bisa dinonaktifkan. | |
| BR-CORE-INVENTORY-060 | Penanda **boleh desimal** pada satuan yang sudah dipakai barang boleh diubah dari tidak ke ya, tetapi tidak dari ya ke tidak. | `sak` yang dipakai barang boleh dibuat desimal. `kg` yang dipakai barang tidak bisa dibuat bulat. |

### 2.4 Barcode

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-017 | Barang boleh punya beberapa **barcode**, masing-masing terikat ke satu satuan barang itu. Barcode unik di dalam company. | Barcode kotak susu → `pcs`; barcode karton → `ktn`. |
| BR-CORE-INVENTORY-018 | Barcode hanya disimpan sebagai teks (angka atau huruf, tanpa validasi format tertentu). Pemindaian dengan scanner atau kamera bukan bagian spek ini. | |

### 2.5 Kadaluarsa dan batch

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-019 | Setiap barang punya penanda **lacak kadaluarsa** (bawaan: tidak). Jika aktif, setiap stok masuk barang itu wajib mencatat **nomor batch** dan **tanggal kadaluarsa**, dan stok disimpan per batch. Aturan stok per batch dan pengeluaran FEFO (kadaluarsa terdekat keluar lebih dulu) ditulis bersama fitur stok. | Susu UHT dilacak; gula pasir tidak. |
| BR-CORE-INVENTORY-020 | Penanda lacak kadaluarsa hanya bisa diubah saat stok barang itu nol di semua lokasi. | |

### 2.6 Stok minimum

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-021 | **Stok minimum** diatur per barang per lokasi, dalam satuan dasar, boleh kosong (tanpa peringatan). Peringatan muncul saat saldo stok di lokasi itu **di bawah** stok minimum. | Stok minimum susu UHT di gudang = 120 `pcs`. Saldo 119 memicu peringatan, saldo 120 tidak. |

### 2.7 Saldo dan mutasi stok

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-022 | Stok disimpan per **barang per lokasi**, dalam satuan dasar. Untuk barang yang dilacak kadaluarsa, stok juga dirinci per **batch** (nomor batch + tanggal kadaluarsa). | Susu UHT di gudang: batch `A12` kadaluarsa 2027-03-01 = 48 `pcs`, batch `B07` kadaluarsa 2027-04-15 = 72 `pcs`, total 120 `pcs`. |
| BR-CORE-INVENTORY-023 | Setiap perubahan stok adalah **mutasi** dengan jenis, jumlah bertanda (+ masuk, − keluar) dalam satuan dasar, nilai rupiah, dokumen sumber (modul, jenis, ID, nomor), dan waktu. Jenis mutasi: `goods_receipt`, `purchase_return`, `sales_issue`, `sales_return`, `count_adjustment`, `adjustment`, `waste`, `transfer_out`, `transfer_in`, `sale_consumption`, `cost_adjustment` (jumlah 0, hanya nilai). Jenis yang dipakai bergantung sistem. | |
| BR-CORE-INVENTORY-024 | Mutasi **append-only**: tidak pernah diedit atau dihapus. Koreksi berupa mutasi baru yang membalik atau menyesuaikan (BR-SYS-005). Saldo stok selalu sama dengan jumlah mutasinya. | |
| BR-CORE-INVENTORY-025 | Satu dokumen sumber menghasilkan mutasinya **tepat sekali**. Event yang terkirim ulang tidak menggandakan mutasi (BR-SYS-008). | |
| BR-CORE-INVENTORY-026 | Waktu mutasi mengikuti **waktu kejadian bisnis** dari dokumen sumber (BR-SYS-004). Tanggal di dokumen fisik (misalnya surat jalan supplier) disimpan sebagai informasi di dokumen sumber. | |

### 2.8 Stok minus dan reservasi

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-027 | Kebijakan **boleh stok minus** adalah konfigurasi per sistem. Jika tidak boleh, dokumen yang mengurangi stok ditolak saat dibuat bila jumlahnya melebihi stok yang ada. Dokumen modul `inventory` (penyesuaian, waste) diperiksa dan dicatat dalam satu transaksi. Dokumen modul lain diperiksa lewat interface baca modul `inventory` sebelum disimpan. | Sistem warehouse: tidak boleh. Sistem cafe: boleh, karena penjualan POS tidak pernah ditolak (BR-SYS-007). |
| BR-CORE-INVENTORY-028 | Mutasi dari event modul lain **selalu dicatat**, walaupun membuat stok minus di sistem yang tidak mengizinkannya (misalnya dua pengiriman diproses hampir bersamaan). Saldo minus ditandai di laporan untuk ditindaklanjuti. | |
| BR-CORE-INVENTORY-029 | **Reservasi**: modul lain bisa mencadangkan stok barang di satu lokasi untuk dokumen tertentu (misalnya pesanan customer yang dikonfirmasi). Reservasi dilepas saat dokumen dipenuhi (barang keluar) atau dibatalkan. Reservasi tidak mengubah stok fisik. | |
| BR-CORE-INVENTORY-030 | **Stok tersedia = stok fisik − stok direservasi**. Di sistem yang tidak mengizinkan stok minus, modul pemilik dokumen memeriksa stok tersedia lewat interface baca sebelum dokumen disimpan, dan reservasi dari event tetap dicatat seperti BR-CORE-INVENTORY-028. | Stok fisik 120 `pcs`, direservasi 50 `pcs`: tersedia 70 `pcs`. Pesanan baru 80 `pcs` tidak bisa dikonfirmasi penuh. |

### 2.9 Valuasi

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-031 | Metode valuasi adalah konfigurasi per sistem, satu metode untuk semua barang. Metode yang tersedia: **rata-rata bergerak** (moving average). Metode lain ditambahkan jika sistem cafe membutuhkannya. | Sistem warehouse: rata-rata bergerak (G9). |
| BR-CORE-INVENTORY-032 | Rata-rata bergerak dihitung **per barang per lokasi**. Yang disimpan adalah jumlah stok dan **total nilai stok** (rupiah bulat). Harga rata-rata = total nilai ÷ jumlah, hanya untuk tampilan. | |
| BR-CORE-INVENTORY-033 | Mutasi masuk dari pembelian menambah total nilai sebesar nilai belinya. Mutasi keluar mengurangi total nilai sebesar `jumlah keluar × total nilai ÷ jumlah stok`, dibulatkan ke rupiah terdekat (half up). Jika mutasi keluar menghabiskan seluruh stok, nilai keluar = seluruh sisa nilai, supaya tidak ada sisa pembulatan. | Stok 0. Masuk 12 `pcs` senilai Rp216.000. Masuk 24 `pcs` senilai Rp444.000: stok 36 `pcs`, nilai Rp660.000 (rata-rata Rp18.333,33). Keluar 10 `pcs`: 10 × 660.000 ÷ 36 = 183.333,33, dibulatkan Rp183.333; sisa 26 `pcs`, Rp476.667. Keluar 26 `pcs`: nilai keluar Rp476.667, sisa 0 `pcs`, Rp0. |
| BR-CORE-INVENTORY-034 | Mutasi masuk yang bukan pembelian (penyesuaian plus, opname plus, retur penjualan) dinilai dengan harga rata-rata saat itu. Jika stok nol dan belum pernah punya nilai, nilainya Rp0 dan ditandai di laporan. | |
| BR-CORE-INVENTORY-035 | Saat stok minus, mutasi keluar dinilai dengan harga rata-rata terakhir. Mutasi masuk berikutnya yang membuat stok kembali positif menghitung ulang rata-rata dari saldo setelah masuk. | |
| BR-CORE-INVENTORY-036 | Valuasi dicatat per barang per lokasi, tidak per batch. Batch hanya untuk jumlah dan kadaluarsa. | |
| BR-CORE-INVENTORY-058 | **Koreksi nilai dari selisih harga** tagihan supplier: bagian yang masih di stok = `selisih × min(stok saat ini, jumlah ditagih dalam satuan dasar) ÷ jumlah ditagih dalam satuan dasar`, dibulatkan ke rupiah (half up), dicatat sebagai mutasi `cost_adjustment` (jumlah 0). Sisanya diteruskan ke `finance` sebagai selisih harga beli. Jika stok saat ini nol atau minus, seluruh selisih ke `finance`. | Selisih Rp96.000 untuk 48 `ktn` (576 `pcs`), stok saat ini 300 `pcs`: 96.000 × 300 ÷ 576 = Rp50.000 ke nilai stok (rata-rata naik), Rp46.000 ke Finance. |
| BR-CORE-INVENTORY-059 | Mutasi `purchase_return` (−) dinilai dengan harga rata-rata seperti mutasi keluar lain (BR-CORE-INVENTORY-033). Selisih antara nilai rata-rata dan harga retur ke supplier diteruskan ke `finance`. | |

### 2.10 Batch dan kadaluarsa

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-037 | Batch diidentifikasi oleh barang, lokasi, nomor batch, dan tanggal kadaluarsa. Nomor batch yang sama dengan tanggal berbeda adalah batch berbeda. | |
| BR-CORE-INVENTORY-038 | Mutasi keluar barang yang dilacak kadaluarsa menyebut batch-nya. Sistem mengisi batch secara **FEFO** (kadaluarsa terdekat lebih dulu) sebagai usulan, dan pengguna boleh memilih batch lain. Pilihan yang menyimpang dari FEFO dicatat. | Keluar 60 `pcs` susu UHT: usulan 48 dari batch `A12` dan 12 dari batch `B07`. |
| BR-CORE-INVENTORY-039 | Batch yang sudah lewat tanggal kadaluarsa tidak diusulkan oleh FEFO. Boleh tidaknya batch kadaluarsa dikeluarkan untuk penjualan adalah konfigurasi per sistem. | |
| BR-CORE-INVENTORY-040 | Batas **hampir kadaluarsa** (jumlah hari sebelum tanggal kadaluarsa) adalah konfigurasi per sistem, untuk peringatan dan laporan. | Batas 30 hari: batch kadaluarsa 2027-03-01 masuk peringatan mulai 2027-01-30. |

### 2.11 Peringatan dan tampilan

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-041 | Peringatan stok minimum (BR-CORE-INVENTORY-021) membandingkan **stok tersedia**, bukan stok fisik. | Stok fisik 150, direservasi 40, minimum 120: tersedia 110, peringatan muncul. |
| BR-CORE-INVENTORY-042 | Jumlah stok bisa ditampilkan dalam **satuan campuran**: dipecah mulai dari satuan aktif dengan faktor bulat terbesar, sisanya dalam satuan dasar. Hanya untuk tampilan; penyimpanan tetap satuan dasar. Satuan berfaktor tidak bulat dilewati. | Susu UHT (`ktn` = 12): 30 `pcs` tampil "2 ktn 6 pcs". Cup (`dus` = 1.000, `pak` = 50): 2.380 `pcs` tampil "2 dus 7 pak 30 pcs". |

### 2.12 Stock opname

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-043 | Stock opname berlaku untuk **satu lokasi** dan mencakup **semua barang** (opname penuh) atau **sebagian barang** yang dipilih per kategori atau per barang (opname parsial). Satu barang di satu lokasi hanya boleh ada di satu opname yang belum selesai. | Opname parsial kategori Susu di gudang, sementara kategori lain beroperasi normal. |
| BR-CORE-INVENTORY-044 | Status opname: `draft` → `counting` → `submitted` → `finalized`, atau `cancelled` sebelum `finalized`. Saat masuk `counting`, sistem menyimpan **snapshot** stok sistem setiap barang (dan batch) di opname itu. | |
| BR-CORE-INVENTORY-045 | **Pembekuan** barang selama opname adalah konfigurasi per sistem. Jika aktif, barang di opname yang berstatus `counting` atau `submitted` tidak bisa dipakai di dokumen baru yang mengubah stok. Modul lain memeriksanya lewat interface baca sebelum dokumen disimpan. | Sistem warehouse: aktif. Sistem cafe: tidak, karena penjualan POS tidak boleh ditolak (BR-SYS-007). |
| BR-CORE-INVENTORY-046 | **Selisih** per baris = hasil hitung − (snapshot + mutasi barang itu yang tercatat setelah snapshot dan sebelum waktu baris itu dihitung). Dengan pembekuan aktif, mutasi di antara keduanya biasanya nol, sehingga selisih = hasil hitung − snapshot. | Snapshot 100 `pcs`, tidak ada mutasi, hasil hitung 97: selisih −3. Tanpa pembekuan: snapshot 100, pengiriman −10 tercatat sebelum baris dihitung, hasil hitung 88: selisih 88 − 90 = −2. |
| BR-CORE-INVENTORY-047 | **Hitung buta** adalah konfigurasi per sistem. Jika aktif, layar penghitungan tidak menampilkan stok sistem, snapshot, atau selisih. Hanya pengguna dengan permission review yang melihatnya. | |
| BR-CORE-INVENTORY-048 | Hasil hitung boleh diisi dalam satuan mana pun milik barang dan dalam beberapa entri yang dijumlahkan, lalu disimpan dalam satuan dasar. Setiap baris wajib diisi sebelum opname diajukan; nol harus diisi eksplisit. | 7 `ktn` + 5 `pcs` = 89 `pcs`. |
| BR-CORE-INVENTORY-049 | Barang yang dilacak kadaluarsa dihitung **per batch**. Batch yang ditemukan tapi tidak ada di sistem boleh ditambahkan dengan nomor batch dan tanggal kadaluarsa. | |
| BR-CORE-INVENTORY-050 | Reviewer boleh meminta **hitung ulang** baris tertentu sebelum opname difinalkan. Hasil hitung sebelumnya tetap tersimpan di riwayat baris. | |
| BR-CORE-INVENTORY-051 | Saat difinalkan, setiap baris dengan selisih menghasilkan mutasi `count_adjustment` sebesar selisihnya, dinilai dengan harga rata-rata saat finalisasi (BR-CORE-INVENTORY-033, 034), dalam satu transaksi. Pembekuan barang dilepas. Apakah finalisasi butuh approval adalah konfigurasi per sistem, diatur lewat permission `inventory.stock_count.approve`. | |
| BR-CORE-INVENTORY-052 | **Opname awal** (saldo awal) adalah opname khusus untuk barang yang belum pernah punya mutasi di lokasi itu. Setiap baris wajib berisi **harga pokok per satuan** selain hasil hitung. Nilai awal = jumlah dalam satuan dasar × harga pokok per satuan dasar, dibulatkan ke rupiah (half up). | Susu UHT 89 `pcs`, harga pokok Rp18.000 per `pcs`: nilai awal Rp1.602.000. Gula 425,5 `kg` × Rp14.250 = Rp6.063.375. |

### 2.13 Penyesuaian stok dan waste

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-INVENTORY-053 | Dokumen penyesuaian berlaku untuk satu lokasi dan punya **jenis**: `adjustment` (koreksi stok, boleh plus atau minus) atau `waste` (barang terbuang, hanya minus). Jenis menentukan jenis mutasi dan perlakuan di Finance (selisih persediaan atau beban waste). | |
| BR-CORE-INVENTORY-054 | Setiap baris wajib punya **alasan** dari daftar alasan milik company per jenis, ditambah catatan bebas opsional. Alasan "Selisih opname" disediakan sistem dan hanya dipakai opname. | Waste: Rusak, Kadaluarsa. Penyesuaian: Salah input, Ditemukan, Hilang. |
| BR-CORE-INVENTORY-055 | Status: `draft` → `submitted` → `approved` (mutasi dibuat) atau `rejected`; `draft` dan `submitted` bisa dibatalkan pembuatnya. Dokumen `approved` tidak bisa diubah; koreksinya dengan dokumen baru. Apakah butuh approval adalah konfigurasi per sistem, diatur lewat permission `inventory.stock_adjustment.approve`. | |
| BR-CORE-INVENTORY-056 | Kecukupan stok (BR-CORE-INVENTORY-027) dan pembekuan opname (BR-CORE-INVENTORY-045) diperiksa saat diajukan **dan** saat disetujui, karena stok bisa berubah di antaranya. | Diajukan saat stok 10 untuk waste 8; saat disetujui stok tinggal 5: persetujuan ditolak. |
| BR-CORE-INVENTORY-057 | Baris minus dinilai dengan harga rata-rata saat disetujui. Baris plus dinilai dengan harga rata-rata saat itu (BR-CORE-INVENTORY-034). Baris barang yang dilacak kadaluarsa wajib menyebut batch; baris plus boleh membuat batch baru. | |

## 3. Non-Functional Requirements

| ID | Kategori | Requirement |
|---|---|---|
| NFR-CORE-INVENTORY-001 | Presisi | Jumlah dan faktor konversi memakai `decimal.Decimal` di Go, `NUMERIC(14,4)` di PostgreSQL, dan string desimal di API (rule `money-precision.md`). Tidak ada `float` untuk jumlah. |
| NFR-CORE-INVENTORY-002 | Audit | Pembuatan dan perubahan barang (nilai sebelum dan sesudah), perubahan satuan dan faktor konversi, perubahan penanda lacak kadaluarsa, serta penonaktifan dan pengaktifan kembali barang, kategori, dan satuan tercatat dengan pelaku dan waktu. |
| NFR-CORE-INVENTORY-003 | Scope | Semua query barang, kategori, satuan, dan barcode difilter `company_id` dari sesi login. Pengaturan per lokasi juga difilter lokasi yang boleh diakses pengguna (rule `multi-outlet.md`). |
| NFR-CORE-INVENTORY-004 | Lookup | Lookup barang (`GET /items/lookup`) hanya berisi barang aktif dengan ID, kode, nama, satuan dasar, dan satuannya, dengan pencarian kode, nama, atau barcode dari server (rule `rbac-lookup.md`). |
| NFR-CORE-INVENTORY-006 | Konsistensi | Perubahan saldo dan mutasinya tersimpan dalam satu transaksi database, dengan penguncian baris saldo supaya dua mutasi bersamaan tidak saling menimpa. |
| NFR-CORE-INVENTORY-007 | Konsistensi | Event dari modul lain yang menghasilkan mutasi diproses idempoten (tabel `processed_events`, rule `go-events-outbox.md`). Layar stok menunjukkan bila ada event yang belum diproses (BR-SYS-002). |
| NFR-CORE-INVENTORY-008 | Akses nilai | Nilai stok dan harga rata-rata hanya tampil untuk pengguna dengan permission `inventory.stock_value.view`, di layar, laporan, dan ekspor. |
| NFR-CORE-INVENTORY-005 | Batas modul | Modul lain merujuk barang dan satuan hanya lewat ID dan lookup atau interface modul `inventory`, tanpa join langsung ke tabelnya (rule `go-architecture.md`). |

## 4. Data

Definisi kolom, constraint, dan index untuk barang dan satuan: [kontrak teknis](./inventory-contract.md) bagian 5.

| Entitas | Atribut kunci | Keterangan |
|---|---|---|
| Satuan (`inventory.uoms`) | `id`, `company_id`, `code`, `name`, `allows_decimal`, `status` | Kode unik per company |
| Kategori (`inventory.item_categories`) | `id`, `company_id`, `name`, `status` | Nama unik per company |
| Barang (`inventory.items`) | `id`, `company_id`, `code`, `name`, `item_type`, `category_id`, `base_uom_id`, `default_purchase_uom_id`, `default_sales_uom_id`, `track_expiry`, `description`, `status`, `created_by`, `updated_by`, `deleted_at` | Unik per (`company_id`, kode tanpa beda huruf besar-kecil) |
| Satuan barang (`inventory.item_uoms`) | `id`, `company_id`, `item_id`, `uom_id`, `conversion_factor` (`NUMERIC(14,4)`), `status` | Baris satuan dasar berfaktor 1. Unik per (`item_id`, `uom_id`) |
| Barcode (`inventory.item_barcodes`) | `id`, `company_id`, `item_id`, `item_uom_id`, `code` | Unik per (`company_id`, `code`) |
| Pengaturan barang per lokasi (`inventory.item_location_settings`) | `item_id`, `location_id`, `company_id`, `min_stock` (`NUMERIC(14,4)`, satuan dasar) | `location_id` merujuk `org.locations` |
| Saldo stok (`inventory.stock_balances`) | `company_id`, `location_id`, `item_id`, `on_hand_qty`, `reserved_qty`, `total_value` (`BIGINT`), `updated_at` | Unik per (`location_id`, `item_id`). Indeks diawali `location_id` |
| Saldo batch (`inventory.stock_batch_balances`) | `company_id`, `location_id`, `item_id`, `batch_no`, `expiry_date`, `on_hand_qty` | Hanya barang yang dilacak kadaluarsa |
| Mutasi stok (`inventory.stock_movements`) | `id`, `company_id`, `location_id`, `item_id`, `movement_type`, `quantity` (bertanda), `value` (`BIGINT`, bertanda), `balance_qty_after`, `balance_value_after`, `batch_no`, `expiry_date`, `source_module`, `source_type`, `source_id`, `source_number`, `occurred_at`, `created_by` | Append-only. Indeks `(location_id, item_id, occurred_at)` |
| Stock opname (`inventory.stock_counts`, `inventory.stock_count_lines`) | Header: `id`, `company_id`, `location_id`, `number`, `scope` (`full`, `partial`), `is_initial`, `status`, `snapshot_at`, `submitted_by`, `finalized_by`, `finalized_at`. Baris: `item_id`, `batch_no`, `expiry_date`, `snapshot_qty`, `counted_qty`, `counted_at`, `counted_by`, `variance_qty`, `unit_cost` (opname awal) | Riwayat hitung ulang di `inventory.stock_count_entries` |
| Penyesuaian (`inventory.stock_adjustments`, `inventory.stock_adjustment_lines`) | Header: `id`, `company_id`, `location_id`, `number`, `kind` (`adjustment`, `waste`), `status`, `submitted_by`, `approved_by`, `approved_at`, `rejection_note`. Baris: `item_id`, `batch_no`, `expiry_date`, `quantity` (bertanda, satuan dasar), `entered_uom_id`, `entered_qty`, `reason_id`, `note` | |
| Alasan (`inventory.adjustment_reasons`) | `id`, `company_id`, `kind`, `name`, `is_system`, `status` | |
| Reservasi (`inventory.stock_reservations`) | `id`, `company_id`, `location_id`, `item_id`, `quantity`, `source_module`, `source_type`, `source_id`, `status` (`active`, `released`) | Satu baris per baris dokumen sumber |

## 5. Permission Modul `inventory`

| Kode | Label |
|---|---|
| `inventory.item.view` | Lihat barang |
| `inventory.item.manage` | Kelola barang (buat, ubah, satuan, barcode, nonaktifkan, aktifkan kembali, hapus yang belum dipakai) |
| `inventory.item.import` | Impor barang dari file |
| `inventory.item_category.manage` | Kelola kategori barang |
| `inventory.uom.manage` | Kelola daftar satuan |
| `inventory.min_stock.manage` | Atur stok minimum per lokasi |
| `inventory.stock.view` | Lihat stok, kartu stok, dan batch |
| `inventory.stock_value.view` | Lihat nilai stok dan harga rata-rata |
| `inventory.stock_count.view` | Lihat stock opname |
| `inventory.stock_count.manage` | Buat opname, isi hasil hitung, ajukan |
| `inventory.stock_count.review` | Lihat stok sistem dan selisih, minta hitung ulang |
| `inventory.stock_count.approve` | Finalisasi opname, termasuk opname awal |
| `inventory.stock_adjustment.view` | Lihat penyesuaian dan waste |
| `inventory.stock_adjustment.manage` | Buat, ubah, ajukan, batalkan penyesuaian dan waste |
| `inventory.stock_adjustment.approve` | Setujui atau tolak penyesuaian dan waste |
| `inventory.adjustment_reason.manage` | Kelola daftar alasan |

## 6. Event

Nama event masih usulan; katalog lengkap di [modules-and-events.md](../modules-and-events.md).

| Event | Arah | Keterangan |
|---|---|---|
| `procurement.goods_received` | Konsumsi | Mutasi `goods_receipt` (+), dengan nilai beli dan batch |
| `procurement.goods_receipt_cancelled` | Konsumsi | Mutasi pembalik `goods_receipt` (−) dengan nilai yang sama |
| `procurement.purchase_return_dispatched` | Konsumsi | Mutasi `purchase_return` (−) per batch |
| `procurement.supplier_invoice_posted`, `procurement.supplier_invoice_cancelled` | Konsumsi | Mutasi `cost_adjustment` dari selisih harga (BR-CORE-INVENTORY-058) dan pembaliknya |
| `distribution.sales_order_confirmed`, `distribution.sales_order_cancelled` | Konsumsi | Membuat dan melepas reservasi (sistem warehouse) |
| `distribution.shipment_dispatched` | Konsumsi | Mutasi `sales_issue` (−) per batch, melepas reservasi terkait |
| `distribution.sales_return_received` | Konsumsi | Mutasi `sales_return` (+) per batch (sistem warehouse) |
| `sales.order_paid` | Konsumsi | Mutasi `sale_consumption` (−) sesuai resep (sistem cafe, detail di PRD cafe) |
| `inventory.stock_moved` | Terbit | Satu event per dokumen sumber (termasuk opname, penyesuaian, waste), berisi jenis mutasi dan nilainya, untuk jurnal Finance (HPP, persediaan, selisih persediaan, beban waste) |
| `inventory.stock_below_minimum` | Terbit | Saat stok tersedia turun di bawah minimum, untuk notifikasi |

Modul lain membaca barang, stok tersedia, dan batch lewat interface baca modul `inventory`.

## 7. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Apakah penanda lacak kadaluarsa perlu bisa diaktifkan untuk barang yang masih punya stok (stok lama dianggap satu batch tanpa tanggal)? | Kedua pemilik sistem | Terbuka | Usulan: tidak, sesuai BR-CORE-INVENTORY-020 |
| 2 | Apakah sistem cafe butuh kategori bertingkat? Jika ya, BR-CORE-INVENTORY-006 diubah menjadi opsi konfigurasi. | Developer sistem cafe | Terbuka | |
| 3 | Apakah sistem cafe membutuhkan FIFO, atau cukup rata-rata bergerak seperti sistem warehouse? | Owner, developer sistem cafe | Terbuka | |
| 4 | Apakah sistem cafe memakai reservasi stok (misalnya untuk transfer antar outlet)? | Developer sistem cafe | Terbuka | Jika tidak, reservasinya selalu nol |
