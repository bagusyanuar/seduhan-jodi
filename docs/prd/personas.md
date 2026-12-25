# Persona Pengguna: Seduhan Jodi

| | |
|---|---|
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik dokumen** | Tech lead project |
| **Approver (client)** | Owner |
| **Terakhir diperbarui** | 2026-12-25 |
| **Dokumen terkait** | [Overview produk](./overview.md), [Glossary](./glossary.md), [Index PRD](./README.md) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal |

---

## 1. Tujuan dan Cara Pakai

Dokumen ini menjelaskan **siapa saja pengguna sistem**: tugasnya, kondisi kerjanya, aplikasi yang dipakai, dan wewenangnya. Persona menjadi acuan bersama untuk:

- **User story:** "Sebagai **kasir**, saya ingin..." memakai nama persona dari dokumen ini.
- **PRD area dan fitur:** bagian "Persona" di template merujuk ke sini, tanpa mendefinisikan ulang.
- **Desain UI:** ukuran target sentuh, jumlah langkah, dan kepadatan informasi menyesuaikan kondisi kerja persona.
- **Role dan permission:** daftar persona menjadi bahan awal daftar role di area Office. Persona **bukan** role: satu orang bisa menjalankan beberapa persona, dan role final ditetapkan di PRD Office.

Istilah mengikuti [glossary](./glossary.md). Bagian yang ditandai **Konfirmasi** perlu jawaban owner (lihat [bagian 7](#7-pertanyaan-terbuka)).

---

## 2. Ringkasan Persona

| Kode | Persona | Lokasi kerja | Aplikasi utama | Area |
|---|---|---|---|---|
| `KSR` | Kasir | Outlet | POS | POS |
| `WTR` | Waiter | Outlet | POS | POS |
| `DPR` | Dapur dan bar | Outlet | KDS, printer dapur | POS |
| `SPV` | Supervisor | Outlet | POS | POS |
| `OMG` | Outlet manager | Outlet | POS, Backoffice | POS, Warehouse, HRIS |
| `GDG` | Staf gudang / central kitchen | Central kitchen | Backoffice | Warehouse |
| `PUR` | Purchasing | Kantor / central kitchen | Backoffice | Warehouse, Finance |
| `FNC` | Finance | Kantor | Backoffice | Finance |
| `HRD` | HR | Kantor | Backoffice | HRIS |
| `OWN` | Owner | Mana saja | Backoffice (laptop dan ponsel) | Semua |
| `ADM` | Admin sistem | Kantor | Backoffice | Office |
| `KRY` | Karyawan | Semua unit | ESS | HRIS |

Kode persona dipakai sebagai singkatan di tabel PRD, sengaja dibuat berbeda dari kode area (`POS`, `WH`, `FIN`, `HR`, `OFC`, `SYS`). Kode tidak pernah dipakai ulang.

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
- Meminta barang ke central kitchen dan menerima transfer stok.
- Stock opname outlet, mencatat waste.
- Menyusun jadwal shift kerja tim dan menyetujui cuti, izin, dan lembur.
- Tutup hari outlet dan setoran.

**Kebutuhan**
- Dashboard ringkas outlet: penjualan hari ini, menu terlaris, stok di bawah minimum.
- Permintaan barang yang cepat, berdasarkan stok minimum.
- Semua data otomatis terbatas pada outletnya.

**Wewenang:** semua wewenang supervisor di outletnya, plus approval stok dan HR level outlet. Tidak bisa melihat outlet lain kecuali diberi role di outlet itu.

---

## 4. Persona Central Kitchen dan Kantor

### 4.1 Staf Gudang / Central Kitchen (`GDG`)

| | |
|---|---|
| **Peran** | Menerima barang dari supplier, menyimpan, memproduksi barang setengah jadi, dan mengirim ke outlet |
| **Perangkat** | Backoffice di PC atau tablet di gudang |
| **Frekuensi** | Harian (penerimaan, produksi, pengiriman), berkala (opname) |
| **Kondisi kerja** | Gudang dan dapur produksi, sambil memegang barang, sering menghitung dan menimbang |

**Tugas utama**
- Mencatat penerimaan barang dari supplier sesuai PO.
- Mencatat produksi: bahan yang dipakai dan hasil.
- Memproses permintaan barang outlet menjadi transfer stok.
- Stock opname central kitchen, mencatat waste.

**Kebutuhan**
- Form input yang cepat dengan satuan yang sesuai (beli per karton, simpan per gram).
- Daftar permintaan outlet yang jelas prioritasnya.
- Kartu stok untuk melacak selisih.

**Wewenang:** mutasi stok di lokasi central kitchen. Penyesuaian stok butuh approval.

> **Konfirmasi:** apakah staf gudang dan staf produksi central kitchen orang yang berbeda dengan wewenang berbeda?

### 4.2 Purchasing (`PUR`)

| | |
|---|---|
| **Peran** | Mengelola supplier dan pembelian |
| **Perangkat** | Backoffice di laptop |
| **Frekuensi** | Harian sampai mingguan |

**Tugas utama**
- Mengelola data supplier dan harga beli.
- Membuat purchase order berdasarkan stok minimum dan permintaan.
- Mencatat retur pembelian dan tagihan supplier.

**Kebutuhan**
- Usulan pembelian dari stok di bawah minimum.
- Riwayat harga beli per supplier.

**Wewenang:** membuat PO. Approval PO di atas nilai tertentu oleh owner (konfirmasi).

> **Konfirmasi:** apakah purchasing peran terpisah, atau dirangkap staf gudang, finance, atau owner?

### 4.3 Finance (`FNC`)

| | |
|---|---|
| **Peran** | Mengelola pembukuan, hutang, pajak, dan laporan keuangan company |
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
- Angka yang konsisten antara POS, Warehouse, dan Finance tanpa input ulang.

**Wewenang:** role company (semua outlet) untuk area Finance. Tutup buku.

### 4.4 HR (`HRD`)

| | |
|---|---|
| **Peran** | Mengelola data karyawan, absensi, cuti, dan payroll |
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

**Wewenang:** role company untuk area HRIS. Data gaji hanya bisa dilihat HR dan owner.

### 4.5 Owner (`OWN`)

| | |
|---|---|
| **Peran** | Pemilik bisnis dan approver requirement |
| **Perangkat** | Backoffice di laptop dan ponsel |
| **Frekuensi** | Harian (cek ringkas), mingguan sampai bulanan (laporan, approval) |
| **Kondisi kerja** | Tidak selalu di outlet, sering membuka dari ponsel |

**Tugas utama**
- Memantau penjualan, food cost, dan kinerja semua outlet.
- Menyetujui hal bernilai besar (PO besar, payroll, perubahan harga) sesuai aturan yang ditetapkan.
- Membaca laporan keuangan konsolidasi.

**Kebutuhan**
- Dashboard ringkas yang nyaman di ponsel.
- Perbandingan antar outlet dan antar periode.
- Notifikasi untuk kejadian penting (selisih kas besar, void berlebihan).

**Wewenang:** role company dengan akses penuh.

> **Konfirmasi:** approval apa saja yang harus lewat owner? Apakah owner perlu notifikasi real-time?

### 4.6 Admin Sistem (`ADM`)

| | |
|---|---|
| **Peran** | Mengelola pengaturan sistem: outlet, meja, perangkat, user, role, dan konfigurasi |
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

| Persona | POS | KDS | Backoffice | ESS |
|---|---|---|---|---|
| Kasir | Utama | | | Ya |
| Waiter | Utama | | | Ya |
| Dapur dan bar | | Utama | | Ya |
| Supervisor | Utama | | | Ya |
| Outlet manager | Ya | | Utama | Ya |
| Staf gudang / CK | | | Utama | Ya |
| Purchasing | | | Utama | Ya |
| Finance | | | Utama | Ya |
| HR | | | Utama | Ya |
| Owner | | | Utama | Konfirmasi |
| Admin sistem | | | Utama | Konfirmasi |
| Karyawan | | | | Utama |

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
| Penyesuaian stok | Outlet manager, staf gudang | Outlet manager atau owner | Warehouse |
| Purchase order di atas batas | Purchasing | Owner | Warehouse |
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
| P5 | Apakah staf gudang dan staf produksi central kitchen dibedakan wewenangnya? | Staf gudang / CK | Terbuka | |
| P6 | Siapa yang mengurus pembelian: purchasing khusus, staf gudang, finance, atau owner? | Purchasing | Terbuka | |
| P7 | Approval apa saja yang harus lewat owner, dan berapa batas nilainya? | Owner | Terbuka | |
| P8 | Siapa yang mengelola pengaturan sistem (user, perangkat, role) di client? | Admin sistem | Terbuka | |
| P9 | Apakah outlet manager bisa memegang lebih dari satu outlet (area manager)? | Outlet manager | Terbuka | |
