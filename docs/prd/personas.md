# Persona Pengguna: Seduhan Jodi

| | |
|---|---|
| **Status** | Draft |
| **Versi** | 0.6 |
| **Pemilik dokumen** | Tech lead project |
| **Approver (client)** | Owner |
| **Terakhir diperbarui** | 2026-12-29 |
| **Dokumen terkait** | [Overview produk](./overview.md), [Glossary](./glossary.md), [Index PRD](./README.md) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal |
| 0.2 | 2026-12-25 | Tech lead project | Dua company (ADR-0009): staf gudang menjadi staf gudang Yuli, persona baru admin penjualan Yuli, purchasing dan finance per company |
| 0.3 | 2026-12-25 | Tech lead project | Pembelian Seduhan Jodi dilakukan outlet manager dengan approval manajemen Seduhan Jodi, purchasing khusus Yuli, satu tim HR untuk kedua company |
| 0.4 | 2026-12-25 | Tech lead project | Dua sistem terpisah (ADR-0010): kolom sistem dan aplikasi per persona, owner punya akun di kedua sistem, lokasi HRIS untuk Yuli diputuskan nanti |
| 0.5 | 2026-12-25 | Tech lead project | Area Warehouse diganti nama menjadi Inventory (kode `INV`), dan PRD disusun per sistem (ADR-0013) |
| 0.6 | 2026-12-29 | Tech lead project | Aplikasi web sistem Seduhan Jodi disebut `cafe` (folder `apps/cafe`) |

---

## 1. Tujuan dan Cara Pakai

Dokumen ini menjelaskan **siapa saja pengguna sistem**: tugasnya, kondisi kerjanya, aplikasi yang dipakai, dan wewenangnya. Persona menjadi acuan bersama untuk:

- **User story:** "Sebagai **kasir**, saya ingin..." memakai nama persona dari dokumen ini.
- **PRD area dan fitur:** bagian "Persona" di template merujuk ke sini, tanpa mendefinisikan ulang.
- **Desain UI:** ukuran target sentuh, jumlah langkah, dan kepadatan informasi menyesuaikan kondisi kerja persona.
- **Role dan permission:** daftar persona menjadi bahan awal daftar role di area Office. Persona **bukan** role: satu orang bisa menjalankan beberapa persona, dan role final ditetapkan di PRD Office.

Owner menjalankan dua bisnis dengan **sistem terpisah** (ADR-0010): sistem Yuli (aplikasi web `warehouse`) dan sistem Seduhan Jodi (POS, KDS, ESS, dan aplikasi web `cafe`). Kecuali owner, setiap persona bekerja di satu sistem. Owner punya akun di masing-masing sistem.

Istilah mengikuti [glossary](./glossary.md). Bagian yang ditandai **Konfirmasi** perlu jawaban owner (lihat [bagian 7](#7-pertanyaan-terbuka)).

---

## 2. Ringkasan Persona

| Kode | Persona | Sistem | Lokasi kerja | Aplikasi utama | Area |
|---|---|---|---|---|---|
| `KSR` | Kasir | Seduhan Jodi | Outlet | POS | POS |
| `WTR` | Waiter | Seduhan Jodi | Outlet | POS | POS |
| `DPR` | Dapur dan bar | Seduhan Jodi | Outlet | KDS, printer dapur | POS |
| `SPV` | Supervisor | Seduhan Jodi | Outlet | POS | POS |
| `OMG` | Outlet manager | Seduhan Jodi | Outlet | POS, `cafe` | POS, Inventory, HRIS |
| `GDG` | Staf gudang Yuli | Yuli | Gudang Yuli | `warehouse` | Inventory, Distribution |
| `SLS` | Admin penjualan Yuli | Yuli | Kantor Yuli | `warehouse` | Distribution |
| `PUR` | Purchasing Yuli | Yuli | Kantor Yuli | `warehouse` | Inventory, Finance |
| `FNC` | Finance | Per sistem | Kantor | `warehouse` atau `cafe` | Finance |
| `HRD` | HR | Diputuskan nanti | Kantor | Diputuskan nanti | HRIS |
| `OWN` | Owner | Keduanya (akun terpisah) | Mana saja | `warehouse` dan `cafe` (laptop dan ponsel) | Semua |
| `ADM` | Admin sistem | Per sistem | Kantor | `warehouse` atau `cafe` | Office |
| `KRY` | Karyawan | Seduhan Jodi (Yuli diputuskan nanti) | Semua unit | ESS | HRIS |

Kode persona dipakai sebagai singkatan di tabel PRD, sengaja dibuat berbeda dari kode area (`OFC`, `INV`, `DST`, `POS`, `FIN`, `HR`) dan kode sistem (`WRH`, `CAF`). Kode tidak pernah dipakai ulang.

---

## 3. Persona Outlet

### 3.1 Kasir (`KSR`)

| | |
|---|---|
| **Peran** | Menerima pesanan takeaway dan dine-in di kasir, memproses pembayaran, mengelola uang di laci selama shift kasir |
| **Perangkat** | Tablet POS di meja kasir (landscape), printer struk, laci uang, EDC terpisah |
| **Frekuensi** | Ratusan transaksi per hari, puncak saat jam makan siang dan sore |
| **Kondisi kerja** | Antrean panjang, berdiri, sering berganti orang dalam satu perangkat, internet bisa putus |

**Tugas utama**
- Buka dan tutup shift kasir, hitung modal awal dan uang fisik.
- Input order, pilih varian dan modifier, kirim ke dapur.
- Terima pembayaran (tunai, QRIS, kartu, campuran), cetak struk.
- Pelunasan open bill dine-in, split bill.
- Catat kas masuk dan kas keluar.

**Kebutuhan**
- Order dan bayar dalam sesedikit mungkin tap. Menu favorit dan pencarian cepat.
- Tidak pernah terhenti karena internet (ADR-0004). Status sync terlihat, tapi tidak mengganggu.
- Ganti kasir cepat dengan PIN, tanpa logout perangkat.
- Total dan kembalian selalu benar dan jelas terbaca.

**Pain point yang dihindari**
- Menunggu loading saat antrean panjang.
- Selisih kas yang tidak bisa dilacak penyebabnya.
- Harus memanggil supervisor untuk hal rutin.

**Wewenang:** tidak bisa void item yang sudah dikirim ke dapur, refund, diskon di atas batas, atau ambil alih bill tanpa PIN supervisor.

> **Konfirmasi:** di outlet kecil, apakah barista merangkap kasir? Jika ya, persona `KSR` dan `DPR` dijalankan orang yang sama dan UI POS perlu mendukung peralihan cepat.

### 3.2 Waiter (`WTR`)

| | |
|---|---|
| **Peran** | Melayani pelanggan dine-in di meja: mencatat pesanan, menambah pesanan, mengantar |
| **Perangkat** | Tablet POS genggam atau tablet bersama di stasiun waiter |
| **Frekuensi** | Puluhan meja per shift kerja |
| **Kondisi kerja** | Berdiri dan berjalan, satu tangan memegang tablet, pelanggan menunggu di depannya |

**Tugas utama**
- Buka order untuk meja, catat pax dan pesanan, kirim ke dapur.
- Tambah pesanan ke open bill, pindah dan gabung meja.
- Lihat status pesanan dapur dan meja mana yang menunggu.

**Kebutuhan**
- Denah meja dengan status jelas (kosong, terisi, menunggu bayar).
- Input pesanan cepat dengan satu tangan, catatan item mudah ditulis.
- Tahu kapan sebuah meja dikunci tablet lain saat offline (kepemilikan bill).

**Wewenang:** tidak menerima pembayaran. Void item sebelum dikirim ke dapur.

> **Konfirmasi:** apakah semua outlet memakai waiter, atau sebagian self-service (pesan dan bayar di kasir)? Apakah waiter juga boleh menerima pembayaran di meja?

### 3.3 Dapur dan Bar (`DPR`)

| | |
|---|---|
| **Peran** | Barista dan cook yang menyiapkan pesanan sesuai station (bar atau kitchen) |
| **Perangkat** | Tablet KDS di dinding atau meja station, printer dapur |
| **Frekuensi** | Terus-menerus selama jam buka |
| **Kondisi kerja** | Tangan basah atau kotor, panas, bising, layar dilihat dari jarak 1–2 meter |

**Tugas utama**
- Melihat antrian tiket dapur per station, urut sesuai waktu masuk.
- Menandai item diproses dan siap.
- Menandai menu habis jika bahan kosong.

**Kebutuhan**
- Tulisan besar, kontras tinggi, catatan item dan modifier menonjol.
- Interaksi minimal: satu tap per perubahan status.
- Penanda waktu tunggu yang jelas untuk pesanan yang lama.
- Saat KDS tidak sinkron, tiket tetap tercetak di printer dapur dan KDS menampilkan status offline dengan jelas (ADR-0007).

**Wewenang:** tidak mengubah order maupun harga. Hanya status dapur dan ketersediaan menu.

> **Konfirmasi:** apakah semua outlet akan memakai KDS, atau sebagian cukup printer dapur?

### 3.4 Supervisor (`SPV`)

| | |
|---|---|
| **Peran** | Penanggung jawab operasional saat shift kerja berjalan, biasanya kasir senior atau kepala shift |
| **Perangkat** | Tablet POS yang sama dengan kasir (approval lewat PIN) |
| **Frekuensi** | Approval beberapa kali per shift kerja |
| **Kondisi kerja** | Sambil ikut melayani, dipanggil ke kasir saat perlu approval |

**Tugas utama**
- Memberi approval dengan PIN supervisor: void setelah kirim ke dapur, diskon di atas batas, refund, ambil alih bill, cetak ulang struk.
- Memeriksa tutup shift kasir dan selisih kas.
- Menyetujui tutup shift saat masih ada antrian upload.

**Kebutuhan**
- Approval cepat di perangkat kasir, tanpa pindah aplikasi.
- Melihat alasan dan nilai aksi yang disetujui sebelum memasukkan PIN.
- Riwayat approval di shift kerja-nya.

**Wewenang:** approval aksi sensitif di outletnya sendiri, tercatat di audit log.

### 3.5 Outlet Manager (`OMG`)

| | |
|---|---|
| **Peran** | Penanggung jawab satu outlet: penjualan, stok outlet, dan tim outlet |
| **Perangkat** | POS (sebagai supervisor), backoffice di laptop atau tablet |
| **Frekuensi** | Harian (laporan, stok), mingguan (jadwal, opname) |
| **Kondisi kerja** | Bergantian antara lantai outlet dan pekerjaan administrasi |

**Tugas utama**
- Memantau penjualan, selisih kas, void, dan diskon outletnya.
- Membuat PO untuk outletnya ke Yuli dan supplier lain dari master supplier kantor (atau mencatat supplier baru jika belum terdaftar), lalu mengonfirmasi penerimaan barang di outlet (termasuk draft penerimaan dari kiriman Yuli).
- Stock opname outlet, mencatat waste.
- Menyusun jadwal shift kerja tim dan menyetujui cuti, izin, dan lembur.
- Tutup hari outlet dan setoran.

**Kebutuhan**
- Dashboard ringkas outlet: penjualan hari ini, menu terlaris, stok di bawah minimum.
- Pemesanan barang yang cepat, berdasarkan stok minimum.
- Selisih antara barang yang dikirim Yuli dan yang diterima mudah dicatat.
- Semua data otomatis terbatas pada outletnya.

**Wewenang:** semua wewenang supervisor di outletnya, plus approval stok dan HR level outlet. Tidak bisa melihat outlet lain kecuali diberi role di outlet itu.

---

## 4. Persona Yuli dan Kantor

### 4.1 Staf Gudang Yuli (`GDG`)

| | |
|---|---|
| **Peran** | Menerima barang dari supplier, menyimpan di gudang Yuli, menyiapkan dan mengirim pesanan customer |
| **Company** | Yuli |
| **Perangkat** | Backoffice di PC atau tablet di gudang |
| **Frekuensi** | Harian (penerimaan, picking, pengiriman), berkala (opname) |
| **Kondisi kerja** | Gudang, sambil memegang barang, sering menghitung dan memindahkan karton |

**Tugas utama**
- Mencatat penerimaan barang dari supplier sesuai PO.
- Menyiapkan barang sesuai sales order dan mencetak surat jalan.
- Mencatat pengiriman barang ke customer.
- Stock opname gudang, mencatat barang rusak.

**Kebutuhan**
- Daftar sales order yang harus disiapkan hari ini, jelas prioritasnya.
- Input cepat per satuan jual (karton, pack).
- Kartu stok untuk melacak selisih.

**Wewenang:** mutasi stok di gudang Yuli. Penyesuaian stok butuh approval. Tidak melihat data Seduhan Jodi.

### 4.2 Admin Penjualan Yuli (`SLS`)

| | |
|---|---|
| **Peran** | Mengelola customer Yuli, sales order, invoice penjualan, dan penagihan |
| **Company** | Yuli |
| **Perangkat** | Backoffice di laptop |
| **Frekuensi** | Harian |

**Tugas utama**
- Mengelola data customer dan daftar harga.
- Menerima pesanan dari cafe lain dan Seduhan Jodi, lalu membuat sales order. Setelah integrasi fase 2, sales order dari PO Seduhan Jodi masuk otomatis sebagai draft untuk dikonfirmasi.
- Menerbitkan invoice penjualan dan memantau piutang customer.
- Menangani retur penjualan B2B.

**Kebutuhan**
- Pesanan dari Seduhan Jodi langsung muncul tanpa input ulang (fase 2).
- Status setiap sales order terlihat: dikonfirmasi, disiapkan, dikirim, ditagih, lunas.
- Daftar piutang jatuh tempo per customer.

**Wewenang:** penjualan B2B Yuli. Perubahan daftar harga dan penjualan di atas batas kredit butuh approval (konfirmasi).

> **Konfirmasi:** apakah admin penjualan, penagihan, dan finance Yuli orang yang berbeda?

### 4.3 Purchasing Yuli (`PUR`)

| | |
|---|---|
| **Peran** | Mengelola supplier Yuli dan pembelian untuk gudang Yuli. Di Seduhan Jodi tidak ada purchasing terpusat: pembelian dilakukan outlet manager tiap outlet |
| **Perangkat** | Backoffice di laptop |
| **Frekuensi** | Harian sampai mingguan |

**Tugas utama**
- Mengelola data supplier Yuli dan harga beli.
- Membuat purchase order berdasarkan stok minimum dan permintaan.
- Mencatat retur pembelian dan tagihan supplier.

**Kebutuhan**
- Usulan pembelian dari stok di bawah minimum.
- Riwayat harga beli per supplier.

**Wewenang:** membuat PO. Approval PO di atas nilai tertentu oleh owner (konfirmasi).

> **Konfirmasi:** apakah purchasing Yuli peran terpisah, atau dirangkap staf gudang, admin penjualan, atau owner?

### 4.4 Finance (`FNC`)

| | |
|---|---|
| **Peran** | Mengelola pembukuan, hutang, piutang, pajak, dan laporan keuangan satu company |
| **Perangkat** | Backoffice di laptop/PC, layar lebar |
| **Frekuensi** | Harian (cek penjualan dan setoran), bulanan (tutup buku, pajak) |
| **Kondisi kerja** | Kantor, sesi kerja panjang, banyak angka |

**Tugas utama**
- Memeriksa jurnal otomatis dari penjualan, pembelian, dan payroll.
- Mencatat jurnal manual dan kas kecil.
- Mengelola hutang supplier dan pembayarannya.
- Rekonsiliasi setoran, bank, dan dana platform ojol.
- Tutup buku bulanan, laporan laba rugi dan neraca per outlet dan konsolidasi.

**Kebutuhan**
- Tabel padat dengan filter, pencarian, dan export.
- Penelusuran dari laporan ke jurnal ke transaksi sumbernya.
- Angka yang konsisten antara POS, Inventory, dan Finance tanpa input ulang.

**Wewenang:** role company untuk area Finance di sistemnya. Tutup buku. Pembukuan bisnis lain ada di sistem lain.

### 4.5 HR (`HRD`)

| | |
|---|---|
| **Peran** | Mengelola data karyawan, absensi, cuti, dan payroll. Satu tim HR untuk kedua bisnis. Lokasi HRIS untuk karyawan Yuli diputuskan nanti |
| **Perangkat** | Backoffice di laptop |
| **Frekuensi** | Harian (absensi, pengajuan), bulanan (payroll) |

**Tugas utama**
- Mengelola data karyawan, jabatan, dan penempatan.
- Mengatur shift kerja dan memantau absensi semua unit.
- Mengelola jatah cuti dan pengajuan.
- Menjalankan payroll dan menerbitkan slip gaji.

**Kebutuhan**
- Rekap absensi per periode dengan pengecualian yang menonjol (terlambat, tidak absen).
- Payroll yang bisa dicek sebelum difinalkan.

**Wewenang:** role company untuk area HRIS. Payroll dijalankan per bisnis, dan jurnalnya masuk ke pembukuan bisnis itu. Data gaji hanya bisa dilihat HR dan owner.

### 4.6 Owner (`OWN`)

| | |
|---|---|
| **Peran** | Pemilik Seduhan Jodi dan Yuli, dan approver requirement |
| **Perangkat** | Backoffice di laptop dan ponsel |
| **Frekuensi** | Harian (cek ringkas), mingguan sampai bulanan (laporan, approval) |
| **Kondisi kerja** | Tidak selalu di outlet, sering membuka dari ponsel |

**Tugas utama**
- Memantau penjualan, food cost, dan kinerja semua outlet Seduhan Jodi.
- Memantau penjualan, piutang, dan stok Yuli.
- Menyetujui hal bernilai besar (PO besar, payroll, perubahan harga) sesuai aturan yang ditetapkan.
- Membaca laporan keuangan di masing-masing sistem. Laporan gabungan owner menyusul di fase 2.

**Kebutuhan**
- Dashboard ringkas yang nyaman di ponsel.
- Perbandingan antar outlet dan antar periode.
- Notifikasi untuk kejadian penting (selisih kas besar, void berlebihan).

**Wewenang:** akses penuh, dengan akun terpisah di setiap sistem.

> **Konfirmasi:** approval apa saja yang harus lewat owner? Apakah owner perlu notifikasi real-time?

### 4.7 Admin Sistem (`ADM`)

| | |
|---|---|
| **Peran** | Mengelola pengaturan sistem: company, outlet, gudang, meja, perangkat, user, role, dan konfigurasi |
| **Perangkat** | Backoffice di laptop |
| **Frekuensi** | Jarang, terutama saat setup awal dan saat ada perubahan |

**Tugas utama**
- Mengisi data awal dan master data organisasi.
- Mendaftarkan dan mencabut perangkat.
- Membuat user dan memberi role per outlet.

**Kebutuhan**
- Proses registrasi perangkat yang sederhana.
- Melihat siapa punya akses ke mana.

**Wewenang:** pengaturan area Office. Tidak otomatis bisa melihat data keuangan atau gaji.

> **Konfirmasi:** siapa yang menjalankan peran ini di client: owner, staf kantor, atau tim kita saat awal?

---

## 5. Persona Semua Unit

### 5.1 Karyawan (`KRY`)

| | |
|---|---|
| **Peran** | Semua karyawan, termasuk yang menjalankan persona lain |
| **Perangkat** | Ponsel pribadi (portrait), Android dan iOS, spesifikasi beragam |
| **Frekuensi** | Dua kali sehari (clock in dan clock out), sesekali untuk cuti dan slip gaji |
| **Kondisi kerja** | Di lokasi kerja, kadang sinyal lemah |

**Tugas utama**
- Clock in dan clock out dengan lokasi dan foto.
- Melihat jadwal shift kerja.
- Mengajukan cuti, izin, dan lembur, lalu melihat statusnya.
- Melihat slip gaji.

**Kebutuhan**
- Aplikasi ringan dan sederhana, bisa dipakai tanpa pelatihan.
- Absen cepat, dengan pesan yang jelas jika gagal (di luar geofence, tidak ada sinyal).
- Data pribadi dan gaji hanya terlihat oleh dirinya.

**Wewenang:** hanya data dirinya sendiri.

---

## 6. Matriks Persona

### 6.1 Persona dan aplikasi

| Persona | POS | KDS | Backoffice Seduhan Jodi | `warehouse` (Yuli) | ESS |
|---|---|---|---|---|---|
| Kasir | Utama | | | | Ya |
| Waiter | Utama | | | | Ya |
| Dapur dan bar | | Utama | | | Ya |
| Supervisor | Utama | | | | Ya |
| Outlet manager | Ya | | Utama | | Ya |
| Staf gudang Yuli | | | | Utama | Diputuskan nanti |
| Admin penjualan Yuli | | | | Utama | Diputuskan nanti |
| Purchasing Yuli | | | | Utama | Diputuskan nanti |
| Finance | | | Utama (finance SJ) | Utama (finance Yuli) | Ya |
| HR | | | Diputuskan nanti | Diputuskan nanti | Ya |
| Owner | | | Utama | Utama | Konfirmasi |
| Admin sistem | | | Utama (admin SJ) | Utama (admin Yuli) | Konfirmasi |
| Karyawan | | | | | Utama |

### 6.2 Usulan approval

Usulan awal sebagai bahan diskusi. Batas nilai dan approver final ditetapkan di PRD area terkait.

| Aksi | Dilakukan oleh | Approval oleh | Area |
|---|---|---|---|
| Void item setelah dikirim ke dapur | Kasir, waiter | Supervisor | POS |
| Diskon penjualan di atas batas | Kasir | Supervisor | POS |
| Refund | Kasir | Supervisor atau outlet manager | POS |
| Ambil alih bill | Kasir, waiter | Supervisor | POS |
| Tutup shift dengan antrian upload | Kasir | Supervisor | POS |
| Selisih kas di atas batas | Kasir | Outlet manager | POS |
| Penyesuaian stok | Outlet manager, staf gudang Yuli | Outlet manager, atau owner untuk Yuli | Inventory |
| Purchase order outlet Seduhan Jodi | Outlet manager | Manajemen Seduhan Jodi (batas nilai di PRD Inventory) | Inventory |
| Purchase order Yuli di atas batas | Purchasing Yuli | Owner atau manajemen Yuli | Inventory |
| Sales order di atas batas kredit customer | Admin penjualan Yuli | Owner | Distribution |
| Perubahan daftar harga Yuli | Admin penjualan Yuli | Owner | Distribution |
| Cuti, izin, lembur | Karyawan | Outlet manager atau atasan, lalu HR | HRIS |
| Finalisasi payroll | HR | Owner | HRIS |
| Tutup buku | Finance | Owner | Finance |
| Perubahan harga jual | Admin sistem atau owner | Owner | POS |

---

## 7. Pertanyaan Terbuka

| # | Pertanyaan | Persona terkait | Status | Jawaban |
|---|---|---|---|---|
| P1 | Di outlet kecil, apakah barista merangkap kasir? | Kasir, dapur dan bar | Terbuka | |
| P2 | Apakah semua outlet memakai waiter, atau sebagian self-service? Apakah waiter boleh menerima pembayaran di meja? | Waiter | Terbuka | |
| P3 | Apakah semua outlet memakai KDS, atau sebagian cukup printer dapur? | Dapur dan bar | Terbuka | |
| P4 | Apakah ada jabatan supervisor / kepala shift di setiap shift kerja? | Supervisor | Terbuka | |
| ~~P5~~ | ~~Apakah staf gudang dan staf produksi central kitchen dibedakan wewenangnya?~~ Tidak berlaku: gudang pusat ternyata Yuli, tanpa produksi | Staf gudang Yuli | Ditutup | |
| P6 | Siapa yang mengurus pembelian: purchasing khusus, staf gudang, finance, atau owner? | Purchasing | Sebagian dijawab | Di Seduhan Jodi, pembelian dilakukan di tiap outlet. Untuk Yuli masih terbuka |
| P7 | Approval apa saja yang harus lewat owner, dan berapa batas nilainya? | Owner | Terbuka | |
| P8 | Siapa yang mengelola pengaturan sistem (user, perangkat, role) di client? | Admin sistem | Terbuka | |
| P9 | Apakah outlet manager bisa memegang lebih dari satu outlet (area manager)? | Outlet manager | Terbuka | |
| P10 | Di Yuli, apakah admin penjualan, penagihan, dan finance dijalankan orang yang berbeda? | Admin penjualan Yuli, finance | Terbuka | |
