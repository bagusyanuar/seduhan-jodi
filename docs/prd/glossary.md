# Glossary: Seduhan Jodi

| | |
|---|---|
| **Status** | Draft |
| **Versi** | 0.12 |
| **Pemilik dokumen** | Tech lead project |
| **Approver (client)** | Owner |
| **Terakhir diperbarui** | 2026-12-29 |
| **Dokumen terkait** | [Overview produk](./overview.md), [Index PRD](./README.md), [ADR](../architecture/adr/README.md) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal |
| 0.2 | 2026-12-25 | Tech lead project | Dua company (Seduhan Jodi dan Yuli), istilah Distribution, central kitchen diganti gudang Yuli, format nama event (ADR-0009) |
| 0.3 | 2026-12-25 | Tech lead project | Pembelian per outlet, harga khusus Yuli, satu HRIS. Istilah permintaan barang dihapus karena tidak dipakai |
| 0.4 | 2026-12-25 | Tech lead project | Dua sistem terpisah (ADR-0010): istilah sistem, partner terhubung, referensi eksternal, dan integrasi fase 2. Istilah company terkait dan eliminasi antar company diganti |
| 0.5 | 2026-12-25 | Tech lead project | Tabel lokasi pindah ke schema `org` (`org.locations`), karena dikelola area Office dan dirujuk tabel stok |
| 0.6 | 2026-12-25 | Tech lead project | Area Warehouse diganti nama menjadi Inventory (kode `INV`), dan PRD disusun per sistem (ADR-0013) |
| 0.7 | 2026-12-25 | Tech lead project | G8 terjawab sebagian (kadaluarsa opsional per barang) |
| 0.8 | 2026-12-25 | Tech lead project | G9 terjawab untuk sistem warehouse; istilah stok direservasi dan stok tersedia |
| 0.9 | 2026-12-25 | Tech lead project | Istilah uang muka pembelian, pencocokan tiga arah, jadwal pembayaran, nota retur, selisih harga beli |
| 0.10 | 2026-12-25 | Tech lead project | G17 dan G18 terjawab (PRD Distribution); piutang dan pembayaran customer pindah ke Finance; istilah konfirmasi diterima |
| 0.11 | 2026-12-25 | Tech lead project | G13 terjawab untuk sistem warehouse (PRD Finance warehouse) |
| 0.12 | 2026-12-29 | Tech lead project | Istilah bermakna ganda **Cafe** dan **Warehouse**: sistem, aplikasi (`apps/cafe`, `apps/warehouse`), dan tempat fisik |

---

## 1. Tujuan dan Cara Pakai

Glossary ini adalah **kamus resmi** proyek. Setiap istilah punya satu arti yang sama untuk client, tim, dan AI agent, di PRD, di UI, maupun di kode.

- **PRD dan user story** memakai istilah dari dokumen ini dan cukup merujuknya, tanpa mendefinisikan ulang.
- **Nama di kode** (tabel, entity, field, event) mengikuti kolom "Di kode". Kode memakai bahasa Inggris, sedangkan UI dan dokumen memakai istilah Indonesia.
- **Istilah yang dihindari** jangan dipakai sebagai sinonim, supaya satu hal tidak punya banyak nama.
- Istilah baru atau perubahan arti masuk lewat PR ke dokumen ini **sebelum** dipakai di PRD atau kode.

### Status istilah

| Status | Arti |
|---|---|
| **Final** | Sudah ditetapkan di overview atau ADR. Ubah hanya lewat ADR atau revisi overview |
| **Usulan** | Definisi usulan tim. Difinalkan saat PRD area terkait ditulis |
| **Konfirmasi** | Perlu jawaban client (owner) dulu. Pertanyaannya dikumpulkan di [bagian 14](#14-pertanyaan-terbuka) |

Nama di kode di dokumen ini masih **usulan** sampai tabelnya dibuat lewat migration. Format `schema.tabel` mengikuti modul backend (ADR-0008).

---

## 2. Istilah Bermakna Ganda

Kata-kata berikut paling sering menimbulkan salah paham. Selalu pakai bentuk lengkapnya.

| Kata | Arti 1 | Arti 2 | Aturan |
|---|---|---|---|
| **Shift** | Shift kasir: sesi uang kas di satu POS (modal awal sampai tutup shift) | Shift kerja: jadwal jam kerja karyawan di HRIS | Tulis **shift kasir** atau **shift kerja**. Di kode: `cashier_shift` vs `work_shift` |
| **Transfer** | Transfer stok antar lokasi | Pembayaran via transfer bank | Tulis **transfer stok** atau **transfer bank** |
| **Order** vs **Bill** | Order: pesanan satu kunjungan pelanggan | Bill: tagihan yang dibayar | Lihat [bagian 4](#4-pos-pesanan-dan-pembayaran) |
| **Outlet** vs **Lokasi** | Outlet: tempat jualan ke pelanggan | Lokasi: tempat menyimpan stok (outlet atau gudang Yuli) | Stok memakai **lokasi**, penjualan memakai **outlet** |
| **Void** vs **Refund** | Void: membatalkan item sebelum bill dibayar | Refund: mengembalikan uang setelah bill dibayar | Jangan pakai "cancel" untuk keduanya |
| **Gudang** | Gudang Yuli (lokasi stok di sistem Yuli) | Ruang simpan di outlet | Tulis **gudang Yuli** atau **gudang outlet** |
| **Delivery** vs **Pengiriman** | Delivery: tipe order POS lewat ojol | Pengiriman barang: Yuli mengirim barang ke customer B2B | Tulis **delivery** hanya untuk ojol. Di kode: `delivery` vs `shipment` |
| **Penjualan** | Penjualan POS ke pelanggan outlet | Penjualan B2B Yuli ke customer-nya | Tulis **penjualan POS** atau **penjualan B2B**. Modul `sales` vs `distribution` |
| **Transfer stok** vs **Jual-beli Yuli–Seduhan Jodi** | Pindah barang antar lokasi dalam satu sistem | Yuli menjual ke Seduhan Jodi dengan sales order dan invoice di sistem Yuli, dan Seduhan Jodi membeli dengan PO di sistemnya | Barang dari Yuli ke Seduhan Jodi **selalu** jual-beli, tidak pernah transfer stok |
| **Cafe** / **Warehouse** | Nama sistem (sistem cafe untuk Seduhan Jodi, kode `CAF`; sistem warehouse untuk Yuli, kode `WRH`) dan nama aplikasinya (`apps/cafe`, `apps/cafe-api`, `apps/warehouse`, `apps/warehouse-api`) | Tempat fisik: cafe sebagai tempat jualan, warehouse sebagai gudang | Untuk tempat milik Seduhan Jodi atau Yuli tulis **outlet**, **gudang outlet**, atau **gudang Yuli**. **Cafe lain** tetap dipakai untuk cafe pihak ketiga yang membeli dari Yuli |
| **Sistem** vs **Company** | Sistem: satu deployment dengan database dan aplikasi sendiri (sistem Yuli, sistem Seduhan Jodi) | Company: data perusahaan di dalam satu sistem | Saat ini satu sistem berisi satu company |
| **Harga** | Harga jual menu | Harga beli bahan dari supplier | Tulis **harga jual** atau **harga beli** |
| **Diskon** | Diskon di POS (ke pelanggan) | Diskon dari supplier di pembelian | Tulis **diskon penjualan** atau **diskon pembelian** |

---

## 3. Organisasi dan Lokasi

| Istilah | Definisi | Di kode | Dihindari | Status |
|---|---|---|---|---|
| **Sistem** | Satu deployment Go API dengan database dan aplikasi sendiri. Ada dua: sistem Yuli dan sistem Seduhan Jodi, dari satu kode (ADR-0010) | konfigurasi deployment | Tenant, instance | Final |
| **Company** | Data perusahaan pemilik data di dalam satu sistem. Saat ini setiap sistem berisi satu company | `org.companies`, `company_id` | Perusahaan induk, cabang | Final |
| **Seduhan Jodi** | Bisnis jaringan kafe dengan banyak outlet, dengan sistemnya sendiri | sistem Seduhan Jodi | | Final |
| **Yuli** | Bisnis distributor yang membeli lalu menjual kembali bahan dan perlengkapan ke outlet Seduhan Jodi dan cafe lain, dengan sistemnya sendiri. Saat ini hanya B2B, tanpa produksi | sistem Yuli | Central kitchen, gudang pusat | Final |
| **Partner terhubung** | Supplier atau customer yang sistemnya akan diintegrasikan (fase 2), yaitu Yuli bagi Seduhan Jodi dan Seduhan Jodi bagi Yuli. Kosong sampai integrasi aktif | `partner_link` | Company terkait, intercompany | Final |
| **Referensi eksternal** | Nomor dokumen di sistem lain yang terkait dengan dokumen ini, misalnya nomor PO Seduhan Jodi di sales order Yuli. Diisi manual di fase awal, otomatis setelah integrasi | `external_ref` | | Final |
| **Integrasi fase 2** | Penghubungan kedua sistem lewat API atau webhook: PO menjadi draft sales order, pengiriman menjadi draft penerimaan barang, dan laporan gabungan owner | | Sinkronisasi database | Final |
| **Outlet** | Tempat usaha yang melayani pelanggan dan memakai POS | `org.outlets`, `outlet_id` | Cabang, toko, store | Final |
| **Gudang Yuli** | Lokasi stok milik Yuli tempat barang dari supplier disimpan sebelum dijual | lokasi bertipe `warehouse` | Central kitchen, gudang pusat | Final |
| **Lokasi** | Tempat stok disimpan dan dihitung, milik satu company: outlet (Seduhan Jodi) atau gudang (Yuli). Dasar scoping data Inventory | `org.locations`, `location_id`, `location_type`: `outlet`, `warehouse` | Gudang (tanpa keterangan) | Final |
| **Area meja** | Pengelompokan meja di outlet, misalnya indoor, outdoor, lantai 2 | `sales.table_areas` | Zona, section | Usulan |
| **Meja** | Meja pelanggan di outlet. Dine-in selalu terikat ke meja | `sales.tables` | | Usulan |
| **Perangkat (device)** | Tablet yang terdaftar ke satu outlet (POS atau KDS) | `org.devices`, `device_id` | Terminal, mesin kasir | Final |
| **Registrasi perangkat** | Proses mendaftarkan tablet ke satu outlet sebelum bisa dipakai | `device_session` | Aktivasi | Final |
| **Station** | Bagian dapur yang menerima pesanan tertentu, misalnya bar (minuman) dan kitchen (makanan). Menentukan printer dan layar KDS tujuan | `sales.stations` | Departemen dapur | Usulan |

> Seduhan Jodi tidak punya gudang sendiri: lokasi stoknya hanya outlet. Lokasi bertipe `warehouse` saat ini hanya gudang Yuli.

---

## 4. POS: Pesanan dan Pembayaran

```mermaid
flowchart LR
    O[Order<br/>satu kunjungan] --> OI[Item order]
    OI --> KT[Tiket dapur<br/>per kirim ke dapur]
    O --> B1[Bill 1]
    O --> B2[Bill 2<br/>jika split bill]
    B1 --> P1[Pembayaran]
    B2 --> P2[Pembayaran]
    P1 --> R1[Struk]
    P2 --> R2[Struk]
```

> ADR-0004 dan rule offline memakai kata "bill" untuk order yang masih terbuka (kepemilikan bill, ambil alih bill). Di glossary ini istilah itu dipertahankan, tapi `device_id` pembuka disimpan di **order**, karena order-lah yang dibuka di tablet. Pemisahan order dan bill difinalkan di PRD POS.

| Istilah | Definisi | Di kode | Dihindari | Status |
|---|---|---|---|---|
| **Order** | Pesanan satu kunjungan pelanggan: satu meja dine-in, satu pelanggan takeaway, atau satu pesanan ojol. Menyimpan `device_id` pembukanya (ADR-0004) | `sales.orders` | Transaksi, nota | Usulan |
| **Tipe order** | Dine-in, takeaway, atau delivery | `order_type`: `dine_in`, `takeaway`, `delivery` | Jenis transaksi | Final |
| **Dine-in** | Makan di tempat, order terikat ke meja | `dine_in` | Makan sini | Final |
| **Takeaway** | Dibawa pulang, bayar di kasir | `takeaway` | Bungkus, to go | Final |
| **Delivery** | Pesanan lewat platform ojol | `delivery` | Antar, online order | Final |
| **Item order** | Satu baris menu di order, dengan jumlah, modifier, dan catatan | `sales.order_items` | Detail transaksi, line | Usulan |
| **Operasi order** | Perubahan order yang disimpan berurutan dan tidak ditimpa (`ItemAdded`, `ItemVoided`, `DiscountApplied`, `PaymentAdded`). State order dihitung dari operasi | `sales.order_operations` | Log order | Final |
| **Open bill** | Order dine-in yang belum lunas. Pelanggan masih bisa menambah pesanan | order berstatus `open` | Bon, meja aktif | Usulan |
| **Bill** | Tagihan yang dibayar pelanggan. Satu order punya satu bill, atau beberapa jika split bill | `sales.bills` | Invoice, nota | Usulan |
| **Split bill** | Membagi satu order menjadi beberapa bill, per item atau per nominal | | Pisah bayar | Usulan |
| **Gabung meja** | Menggabungkan order dari beberapa meja menjadi satu order | | Merge table | Usulan |
| **Pindah meja** | Memindahkan order ke meja lain | | | Usulan |
| **Pax** | Jumlah tamu di satu order dine-in | `guest_count` | Cover, jumlah orang | Konfirmasi |
| **Catatan item** | Permintaan khusus pelanggan untuk satu item, misalnya "tanpa es" | `note` | Request | Usulan |
| **Kepemilikan bill** | Saat offline, order hanya bisa diubah dari tablet yang membukanya (ADR-0004) | `device_id` di `sales.orders` | Lock meja | Final |
| **Ambil alih bill** | Memindahkan kepemilikan order ke tablet lain dengan PIN supervisor. Tercatat di audit log | `takeover` | | Final |
| **Void** | Membatalkan item yang sudah dipesan, **sebelum** bill dibayar. Butuh alasan, dan setelah item dikirim ke dapur butuh approval | operasi `ItemVoided` | Cancel item, hapus item | Usulan |
| **Batal order** | Membatalkan seluruh order yang belum dibayar | order berstatus `cancelled` | Void order | Usulan |
| **Refund** | Mengembalikan uang pelanggan **setelah** bill dibayar, sebagian atau penuh. Butuh approval | `sales.refunds` | Retur penjualan, void | Konfirmasi |
| **Complimentary** | Item yang diberikan gratis (jamuan owner, kompensasi komplain). Tetap tercatat dan mengurangi stok | | Free, gratisan | Konfirmasi |
| **Pembayaran** | Satu pembayaran untuk sebuah bill. Satu bill bisa dibayar dengan beberapa metode | `sales.payments` | Tender | Usulan |
| **Metode pembayaran** | Tunai, QRIS, kartu (EDC), transfer bank, atau saldo platform ojol | `payment_method` | Tipe bayar | Konfirmasi |
| **QRIS** | Pembayaran dengan kode QR standar Bank Indonesia. QRIS dinamis butuh internet (ADR-0004) | `qris` | | Final |
| **EDC** | Mesin kartu debit/kredit milik bank, terpisah dari tablet | `card` | Mesin gesek | Konfirmasi |
| **Kembalian** | Selisih uang tunai yang diterima dengan total bill | `change_amount` | | Usulan |
| **Pelunasan** | Penyelesaian bill sampai lunas: menulis pembayaran, menutup bill, mengosongkan meja, dan mencetak struk dalam satu transaksi lokal | `settle` | Checkout, closing bill | Final |
| **Struk** | Bukti pembayaran yang dicetak atau dikirim ke pelanggan, satu per bill | `receipt` | Nota, bon, invoice | Final |
| **Nomor struk** | Nomor unik per perangkat, format `<OUTLET>-<DEVICE>-YYMMDD-NNNN` | `receipt_number` | No. transaksi | Final |
| **Cetak ulang struk** | Mencetak lagi struk yang sudah terbit, ditandai "salinan" | `reprint` | | Usulan |

### Shift kasir dan kas

| Istilah | Definisi | Di kode | Dihindari | Status |
|---|---|---|---|---|
| **Shift kasir** | Sesi uang kas di satu perangkat POS, dari buka shift sampai tutup shift | `sales.cashier_shifts` | Shift (tanpa keterangan), sesi | Usulan |
| **Modal awal** | Uang tunai di laci saat shift kasir dibuka | `opening_cash` | Float, saldo awal kas | Usulan |
| **Kas masuk / kas keluar** | Uang tunai yang masuk atau keluar laci di luar penjualan, misalnya beli es batu darurat. Butuh alasan | `sales.cash_movements` | Petty cash (itu istilah Finance) | Usulan |
| **Tutup shift** | Kasir menghitung uang fisik, sistem membandingkan dengan kas seharusnya, lalu shift dikunci | `close` | Closing | Usulan |
| **Selisih kas** | Beda uang fisik dengan kas seharusnya saat tutup shift | `cash_variance` | Minus kas | Usulan |
| **Setoran** | Uang tunai yang diserahkan dari laci ke outlet manager atau bank | `cash_deposit` | | Konfirmasi |
| **Tutup hari** | Penutupan operasional satu outlet untuk satu hari bisnis, setelah semua shift kasir ditutup | `business_day` | End of day, EOD | Konfirmasi |
| **Hari bisnis** | Tanggal operasional outlet. Bisa lewat tengah malam (misalnya buka 10.00 sampai 02.00 tetap satu hari bisnis) | `business_date` | Tanggal transaksi | Konfirmasi |

---

## 5. POS: Menu, Harga, dan Promo

| Istilah | Definisi | Di kode | Dihindari | Status |
|---|---|---|---|---|
| **Menu** | Produk yang dijual di POS, misalnya "Es Kopi Susu". Berlaku di level company | `catalog.menu_items` | Produk, item, SKU | Usulan |
| **Kategori menu** | Pengelompokan menu di POS, misalnya Kopi, Non-Kopi, Makanan | `catalog.categories` | Grup | Usulan |
| **Varian** | Pilihan yang mengubah menu dan harganya, misalnya ukuran Regular / Large atau Hot / Iced | `catalog.variants` | Size | Konfirmasi |
| **Modifier** | Tambahan atau perubahan pada item, misalnya extra shot, less sugar. Bisa berbayar atau gratis | `catalog.modifiers` | Add-on, topping | Usulan |
| **Grup modifier** | Kumpulan modifier dengan aturan pilih, misalnya "Level gula: pilih 1" | `catalog.modifier_groups` | | Usulan |
| **Paket** | Gabungan beberapa menu dengan satu harga, misalnya kopi + roti | `catalog.bundles` | Combo, bundling | Konfirmasi |
| **Harga jual** | Harga menu ke pelanggan, sebelum pajak dan service charge | `price` | Harga (tanpa keterangan) | Usulan |
| **Harga outlet** | Harga jual khusus satu outlet, menimpa harga company | `catalog.menu_item_outlets` | | Konfirmasi |
| **Harga channel** | Harga jual khusus per tipe order atau platform ojol | `channel_price` | Harga online | Konfirmasi |
| **Ketersediaan menu** | Menu aktif atau habis di satu outlet. "Habis" bisa diset dari POS saat stok bahan kosong | `is_available` | 86, sold out | Usulan |
| **Promo** | Aturan potongan harga otomatis dengan syarat dan periode, misalnya happy hour, beli 2 gratis 1 | `catalog.promotions` | Campaign, voucher | Konfirmasi |
| **Diskon penjualan** | Potongan harga manual oleh kasir, per item atau per bill, nominal atau persen. Butuh approval di atas batas tertentu | operasi `DiscountApplied` | Potongan | Usulan |

---

## 6. Dapur (KDS)

| Istilah | Definisi | Di kode | Dihindari | Status |
|---|---|---|---|---|
| **KDS** | Kitchen Display System: tablet di dapur yang menampilkan pesanan per station | app `kds` | Layar dapur | Final |
| **Tiket dapur** | Kumpulan item yang dikirim ke dapur sekaligus dari satu order. Order dine-in bisa punya beberapa tiket | `sales.kitchen_tickets` | Order dapur, KOT | Usulan |
| **Kirim ke dapur** | Aksi kasir/waiter mengirim item baru ke station terkait, lewat KDS dan printer dapur | `send_to_kitchen` | Fire | Usulan |
| **Printer dapur** | Printer LAN di station. Selalu mencetak tiket dapur dan menjadi cadangan saat KDS tidak sinkron (ADR-0007) | | | Final |
| **Status item dapur** | Antri, diproses, siap, disajikan | `kitchen_status`: `queued`, `in_progress`, `ready`, `served` | | Usulan |

---

## 7. Inventory: Stok dan Resep

| Istilah | Definisi | Di kode | Dihindari | Status |
|---|---|---|---|---|
| **Barang** | Semua yang dicatat stoknya: bahan baku, barang setengah jadi, barang dagang, dan perlengkapan. Setiap sistem punya master barang sendiri, kode unik per company | `inventory.items` | Material, produk | Final |
| **Bahan baku** | Barang dari supplier yang dipakai di resep, misalnya biji kopi, susu, gula | `item_type`: `raw` | Raw material, RM | Usulan |
| **Barang setengah jadi** | Barang olahan yang dibuat sendiri lalu dipakai lagi di resep, misalnya sirup gula aren yang dibuat di outlet | `item_type`: `semi_finished` | WIP, prep | Konfirmasi |
| **Barang dagang** | Barang yang dijual apa adanya tanpa diolah: semua barang Yuli, dan di outlet misalnya air mineral botol | `item_type`: `merchandise` | Retail item | Usulan |
| **Perlengkapan** | Barang habis pakai non-makanan, misalnya cup, sedotan, tisu. Bisa ikut resep (cup per minuman) | `item_type`: `supply` | Packaging, consumable | Konfirmasi |
| **Satuan (UoM)** | Unit ukuran barang, misalnya gram, ml, pcs, kg, liter, karton | `inventory.uoms` | Unit | Usulan |
| **Satuan dasar** | Satuan terkecil barang untuk menyimpan stok dan resep, misalnya gram | `base_uom` | Satuan stok | Usulan |
| **Satuan beli** | Satuan saat membeli ke supplier, misalnya karton isi 12 liter | `purchase_uom` | | Usulan |
| **Konversi satuan** | Faktor dari satuan lain ke satuan dasar, misalnya 1 karton = 12.000 ml. Disimpan sebagai desimal | `conversion_factor` (`NUMERIC(14,4)`) | | Usulan |
| **Resep** | Daftar barang dan takaran untuk membuat satu porsi menu atau satu batch barang setengah jadi | `inventory.recipes` | BOM, komposisi | Usulan |
| **Takaran** | Jumlah satu barang di resep, dalam satuan dasar | `quantity` | Porsi, dosis | Usulan |
| **Yield** | Persentase hasil pakai setelah susut olah, misalnya 1 kg buah menjadi 800 g setelah dikupas (yield 80%) | `yield_pct` | Rendemen | Konfirmasi |
| **Stok** | Jumlah barang di satu lokasi, dalam satuan dasar | `inventory.stock_balances` | Persediaan (itu istilah Finance) | Usulan |
| **Mutasi stok** | Setiap perubahan stok, dengan sumber (penjualan, penerimaan, transfer, produksi, opname, waste, penyesuaian). Append-only | `inventory.stock_movements` | Kartu stok, log stok | Usulan |
| **Kartu stok** | Laporan mutasi stok satu barang di satu lokasi dalam satu periode | laporan | | Usulan |
| **Pemakaian resep** | Pengurangan stok outlet otomatis dari penjualan, sesuai resep menu. Dibuat di server, tidak di tablet | mutasi `sale_consumption` | Backflush | Final |
| **Produksi** | Mengolah bahan baku menjadi barang setengah jadi. Mengurangi bahan dan menambah hasil. Yuli tidak memproduksi; perlu tidaknya di outlet Seduhan Jodi belum dikonfirmasi | `inventory.productions` | Batch masak | Konfirmasi |
| **Transfer stok** | Pemindahan barang antar lokasi **dalam satu company**, misalnya antar outlet Seduhan Jodi. Stok keluar saat dikirim dan masuk saat diterima | `inventory.stock_transfers` | Mutasi gudang, DO | Usulan |
| **Dalam perjalanan** | Barang transfer stok yang sudah dikirim tapi belum diterima lokasi tujuan | status `in_transit` | | Usulan |
| **Selisih terima** | Beda jumlah dikirim dan diterima pada transfer stok | `received_variance` | | Usulan |
| **Stock opname** | Penghitungan fisik stok di satu lokasi, lalu sistem menyesuaikan stok ke hasil hitung | `inventory.stock_counts` | Stock take, SO | Usulan |
| **Penyesuaian stok** | Koreksi stok manual di luar opname, dengan alasan dan approval | `adjustment` | Adjust | Usulan |
| **Waste** | Barang terbuang yang dicatat, misalnya basi, tumpah, kadaluarsa. Mengurangi stok dan menjadi biaya | `waste` | Rusak, spoil | Usulan |
| **Stok direservasi** | Jumlah stok yang dicadangkan untuk dokumen yang belum dipenuhi, misalnya pesanan customer yang dikonfirmasi tapi belum dikirim. Tidak mengubah stok fisik | `reserved_qty` | Booked, allocated | Usulan |
| **Stok tersedia** | Stok fisik dikurangi stok direservasi: jumlah yang masih bisa dijanjikan | `available_qty` | Free stock | Usulan |
| **Stok minimum** | Batas stok yang memicu peringatan untuk membeli barang | `min_stock` | Reorder point, ROP | Usulan |
| **Kadaluarsa** | Tanggal batas pakai barang. Menentukan perlu tidaknya pencatatan per batch | `expiry_date` | Expired | Konfirmasi |
| **Metode valuasi** | Cara menghitung nilai stok dan HPP: rata-rata bergerak (moving average) atau FIFO. Sistem warehouse memakai rata-rata bergerak | `valuation_method` | | Konfirmasi |

---

## 8. Inventory: Pembelian

| Istilah | Definisi | Di kode | Dihindari | Status |
|---|---|---|---|---|
| **Supplier** | Pihak yang menjual barang ke company. Bagi Seduhan Jodi, Yuli adalah supplier biasa yang ditandai partner terhubung | `procurement.suppliers` | Vendor, pemasok | Final |
| **Mapping barang supplier** | Hubungan barang company dengan barang yang dijual supplier: kode barang di supplier, satuan beli, faktor konversi, harga beli terakhir. Untuk Yuli, kode barang Yuli dipakai integrasi fase 2 untuk menerjemahkan barang | `procurement.supplier_items`, `supplier_item_code` | Konversi supplier | Final |
| **Purchase order (PO)** | Dokumen pesanan pembelian ke supplier, untuk satu lokasi tujuan: dibuat tiap outlet Seduhan Jodi untuk outletnya, atau oleh Yuli untuk gudangnya | `procurement.purchase_orders`, `location_id` | Order pembelian | Usulan |
| **Penerimaan barang** | Pencatatan barang yang diterima dari supplier, berdasarkan PO atau tanpa PO. Menambah stok. Setelah integrasi fase 2, kiriman Yuli dibuat otomatis sebagai draft lalu dikonfirmasi staf penerima | `procurement.goods_receipts` | GR, GRN, barang masuk | Usulan |
| **Harga beli** | Harga barang dari supplier per satuan beli | `unit_cost` | Harga (tanpa keterangan), modal | Usulan |
| **Retur pembelian** | Pengembalian barang yang sudah masuk stok ke supplier, diselesaikan dengan potong tagihan, barang diganti, atau uang kembali. Barang yang ditolak saat datang bukan retur, melainkan dicatat di penerimaan | `procurement.purchase_returns`, `settlement` | Retur | Usulan |
| **Nota retur** | Nilai retur yang mengurangi hutang ke supplier (penyelesaian potong tagihan setelah tagihan dicatat) | `credit` | Debit note, nota debit | Usulan |
| **Uang muka pembelian** | Sebagian pembayaran ke supplier sebelum barang diterima, tercantum di PO dan dipotong di tagihan | `down_payment_amount` | DP | Usulan |
| **Pencocokan tiga arah** | Pemeriksaan tagihan supplier terhadap PO (harga) dan penerimaan (jumlah) sebelum menjadi hutang | | 3-way matching | Usulan |
| **Jadwal pembayaran** | Satu atau beberapa termin (jatuh tempo, nominal) untuk melunasi satu tagihan supplier | `procurement.supplier_invoice_schedules` | Cicilan | Usulan |
| **Selisih harga beli** | Beda harga di tagihan supplier dengan harga di PO. Bagian untuk barang yang masih di stok mengoreksi nilai stok, sisanya dicatat Finance | `price_variance` | | Usulan |
| **Tagihan supplier** | Invoice dari supplier yang menjadi hutang di Finance | `procurement.supplier_invoices` | Faktur | Usulan |
| **Pembelian outlet** | Cara beli Seduhan Jodi: setiap outlet memesan dan menerima barangnya sendiri, ke Yuli maupun supplier lain. Outlet bebas memilih supplier, PO disetujui manajemen Seduhan Jodi | | Beli sendiri | Final |
| **Master supplier** | Daftar supplier dan mapping barang supplier satu company. Di Seduhan Jodi dikelola kantor dan dipakai semua outlet | `procurement.suppliers`, `procurement.supplier_items` | Daftar vendor | Usulan |
| **Supplier baru dari outlet** | Supplier yang belum terdaftar tapi dipakai outlet, misalnya belanja darurat ke pasar. Usulan: outlet boleh mencatatnya supaya pembelian tidak terhambat, lalu kantor memverifikasi dan menggabungkan jika ternyata duplikat | status `pending_review` | | Konfirmasi |

---

## 9. Distribution (Penjualan B2B Yuli)

| Istilah | Definisi | Di kode | Dihindari | Status |
|---|---|---|---|---|
| **Customer** | Pihak yang membeli dari Yuli: cafe lain dan Seduhan Jodi (customer biasa yang ditandai partner terhubung, dengan outlet sebagai alamat kirim) | `distribution.customers` | Pelanggan (itu istilah POS), klien, toko | Final |
| **Sales order** | Pesanan customer ke Yuli. Untuk Seduhan Jodi diinput manual di fase awal (nomor PO disimpan sebagai referensi eksternal), dan dibuat otomatis sebagai draft setelah integrasi fase 2 | `distribution.sales_orders` | SO, order (tanpa keterangan) | Usulan |
| **Pengiriman barang** | Pengiriman barang dari gudang Yuli ke customer. Mengurangi stok Yuli | `distribution.shipments` | Delivery (itu tipe order POS), DO | Usulan |
| **Surat jalan** | Dokumen cetak yang menyertai pengiriman barang | dokumen dari `shipment` | Delivery order | Usulan |
| **Invoice penjualan** | Tagihan Yuli ke customer atas barang yang dikirim. Menjadi piutang di Yuli | `distribution.sales_invoices` | Faktur, nota | Usulan |
| **Piutang customer** | Tagihan Yuli yang belum dibayar customer. Dicatat di Finance dari invoice penjualan | `receivable` (modul `finance`) | AR | Usulan |
| **Pembayaran customer** | Pembayaran dari customer atas invoice penjualan. Dicatat di Finance | modul `finance` | Pelunasan (itu istilah POS) | Usulan |
| **Konfirmasi diterima** | Pencatatan hasil pengiriman di sisi customer: jumlah diterima baik, rusak, dan kurang, dengan tanggal dan nama penerima. Invoice ditagih dari jumlah diterima baik | `delivered_qty`, `damaged_qty`, `short_qty` | POD | Usulan |
| **Daftar harga** | Harga jual Yuli per barang, bisa berbeda per customer atau kelompok customer. Seduhan Jodi mendapat perlakuan harga khusus | `distribution.price_lists` | Pricelist | Usulan |
| **Termin pembayaran** | Jangka waktu bayar invoice, misalnya tunai atau 30 hari | `payment_terms` | TOP | Konfirmasi |
| **Batas kredit** | Nilai piutang maksimal yang diizinkan untuk satu customer | `credit_limit` | Plafon | Konfirmasi |
| **Retur penjualan B2B** | Barang yang dikembalikan customer ke Yuli, misalnya karena rusak saat pengiriman | `distribution.sales_returns` | Refund (itu istilah POS) | Konfirmasi |

---

## 10. Finance

| Istilah | Definisi | Di kode | Dihindari | Status |
|---|---|---|---|---|
| **Chart of accounts (COA)** | Daftar akun keuangan, satu set per sistem | `finance.accounts` | Daftar perkiraan, bagan akun | Usulan |
| **Akun** | Satu pos di COA, misalnya Kas, Persediaan, Pendapatan Penjualan | `account` | Perkiraan, rekening | Usulan |
| **Jurnal** | Catatan transaksi keuangan dengan debit dan kredit yang seimbang | `finance.journal_entries`, `finance.journal_lines` | Entry | Usulan |
| **Jurnal otomatis** | Jurnal yang dibuat sistem dari event area lain (penjualan, penerimaan barang, payroll) | `source_type` | Auto posting | Final |
| **Jurnal manual** | Jurnal yang diinput finance langsung, misalnya koreksi atau biaya sewa | | Jurnal umum | Usulan |
| **Buku besar** | Kumpulan semua mutasi per akun | laporan | General ledger, GL | Usulan |
| **Periode akuntansi** | Rentang waktu pembukuan, biasanya bulanan | `finance.periods` | | Usulan |
| **Tutup buku** | Mengunci periode akuntansi sehingga jurnal di periode itu tidak bisa diubah | `period close` | Closing | Usulan |
| **Hutang (AP)** | Kewajiban bayar ke supplier dari tagihan supplier | `payable` | Payable | Usulan |
| **Piutang (AR)** | Tagihan yang belum diterima company: di Yuli dari invoice penjualan ke customer, di Seduhan Jodi misalnya dana dari platform ojol | `receivable` | Receivable | Usulan |
| **HPP** | Harga pokok penjualan. Di Seduhan Jodi: biaya bahan dari menu yang terjual, dihitung dari resep dan nilai stok. Di Yuli: nilai beli barang yang terjual | `cogs` | COGS, modal menu | Usulan |
| **Food cost** | HPP dibagi penjualan, dalam persen. Ukuran efisiensi dapur | laporan | | Usulan |
| **Kas kecil** | Uang tunai operasional outlet atau kantor untuk pengeluaran kecil, dicatat di Finance | `petty_cash` | Kas keluar (itu istilah POS) | Konfirmasi |
| **Rekonsiliasi bank** | Mencocokkan mutasi bank dengan catatan sistem | | | Konfirmasi |
| **Rekonsiliasi ojol** | Mencocokkan penjualan ojol di POS dengan dana yang ditransfer platform setelah komisi | | | Konfirmasi |
| **Komisi platform** | Potongan platform ojol dari penjualan delivery | `platform_fee` | Fee ojol | Konfirmasi |
| **MDR** | Merchant discount rate: potongan bank atau penyedia untuk pembayaran QRIS dan kartu | `mdr` | Fee bank | Konfirmasi |
| **Laporan laba rugi** | Pendapatan dikurangi biaya dalam satu periode | laporan | P&L, income statement | Usulan |
| **Neraca** | Posisi aset, kewajiban, dan modal pada satu tanggal | laporan | Balance sheet | Usulan |
| **Laporan arus kas** | Pergerakan kas masuk dan keluar dalam satu periode | laporan | Cash flow | Konfirmasi |
| **Konsolidasi** | Laporan gabungan semua outlet dalam satu company | laporan | | Final |
| **Laporan gabungan owner** | Ringkasan Seduhan Jodi dan Yuli untuk owner, ditarik dari kedua sistem. Transaksi Yuli ke Seduhan Jodi dikeluarkan supaya tidak terhitung dua kali. Fase 2 | laporan | Konsolidasi grup | Usulan |
| **Saldo awal** | Saldo akun dan stok saat sistem mulai dipakai | `opening_balance` | | Final |
| **Aset tetap** | Peralatan bernilai besar (mesin kopi, kulkas) yang disusutkan | | Inventaris | Konfirmasi |

---

## 11. Pajak dan Biaya Tambahan

| Istilah | Definisi | Di kode | Dihindari | Status |
|---|---|---|---|---|
| **PB1 / PBJT** | Pajak restoran daerah atas penjualan makanan dan minuman (Pajak Barang dan Jasa Tertentu, dulu Pajak Restoran / PB1). Tarif ditetapkan pemerintah daerah | `tax`, `tax_amount` | Pajak (tanpa keterangan) | Konfirmasi |
| **PPN** | Pajak pertambahan nilai. Umumnya tidak dikenakan pada penjualan restoran yang sudah kena PBJT, tapi bisa berlaku pada pembelian | `vat` | | Konfirmasi |
| **Service charge** | Biaya layanan dalam persen dari penjualan. Bisa berlaku hanya untuk dine-in | `service_charge` | Biaya layanan, SC | Konfirmasi |
| **Harga termasuk pajak** | Harga jual sudah termasuk pajak (inclusive) atau belum (exclusive) | `tax_inclusive` | | Konfirmasi |
| **Pembulatan** | Aturan pembulatan nominal, misalnya per item atau per bill, dan pembulatan tunai ke ratusan terdekat. Ditetapkan di PRD, tidak ad hoc (`money-precision.md`) | `rounding` | | Konfirmasi |
| **Urutan perhitungan** | Urutan diskon, service charge, dan pajak dihitung pada bill. Ditulis sebagai business rule dan diuji dengan fixture bersama Go dan Dart | | | Konfirmasi |

---

## 12. HRIS

| Istilah | Definisi | Di kode | Dihindari | Status |
|---|---|---|---|---|
| **Karyawan** | Orang yang bekerja di Seduhan Jodi atau Yuli. Lokasi HRIS untuk karyawan Yuli diputuskan nanti (overview, pertanyaan 14) | `hr.employees` | Pegawai, staff, crew | Usulan |
| **User** | Akun login ke sistem. Satu karyawan bisa punya satu user. Tidak semua user harus karyawan | `org.users` | Akun | Usulan |
| **PIN staff** | PIN pendek untuk berganti kasir dan memberi approval di POS, bekerja offline | `pin_hash` | Password POS | Final |
| **Jabatan** | Posisi kerja, misalnya barista, kasir, cook, outlet manager | `hr.positions` | Posisi, title | Usulan |
| **Penempatan** | Outlet atau lokasi tempat karyawan bekerja | `placement` | Homebase | Konfirmasi |
| **Status kerja** | Tetap (PKWTT), kontrak (PKWT), harian lepas, atau magang | `employment_type` | | Konfirmasi |
| **Shift kerja** | Template jam kerja, misalnya pagi 07.00–15.00 | `hr.work_shifts` | Shift (tanpa keterangan) | Usulan |
| **Jadwal** | Penugasan shift kerja ke karyawan per tanggal | `hr.schedules` | Roster | Usulan |
| **Absensi** | Catatan masuk dan pulang karyawan lewat ESS, dengan lokasi GPS dan foto | `hr.attendances` | Presensi, kehadiran | Usulan |
| **Clock in / clock out** | Aksi absen masuk dan absen pulang | `clock_in`, `clock_out` | Check in | Usulan |
| **Geofence** | Radius lokasi tempat absensi dianggap sah | `geofence_radius` | | Konfirmasi |
| **Terlambat** | Clock in setelah jam mulai shift kerja melewati toleransi | `late_minutes` | | Konfirmasi |
| **Lembur** | Jam kerja di luar jadwal yang disetujui dan dibayar | `hr.overtimes` | OT | Konfirmasi |
| **Cuti** | Ketidakhadiran yang direncanakan dan mengurangi jatah, misalnya cuti tahunan | `hr.leaves` | Libur | Usulan |
| **Izin** | Ketidakhadiran dengan alasan tertentu yang tidak selalu mengurangi jatah cuti, termasuk sakit | `leave_type` | | Konfirmasi |
| **Jatah cuti** | Sisa hak cuti karyawan dalam satu periode | `leave_balance` | Saldo cuti | Usulan |
| **Payroll** | Proses menghitung gaji karyawan dalam satu periode, lalu menghasilkan slip gaji dan jurnal beban gaji di pembukuan bisnis karyawan itu | `hr.payroll_runs` | Penggajian | Usulan |
| **Komponen gaji** | Pendapatan atau potongan di slip gaji, misalnya gaji pokok, tunjangan, uang makan, potongan terlambat | `hr.salary_components` | | Konfirmasi |
| **Slip gaji** | Rincian gaji satu karyawan untuk satu periode, bisa dilihat di ESS | `payslip` | Payslip | Usulan |
| **BPJS** | Iuran jaminan sosial: BPJS Kesehatan dan BPJS Ketenagakerjaan | `bpjs` | | Konfirmasi |
| **PPh 21** | Pajak penghasilan karyawan yang dipotong dari gaji | `pph21` | Pajak gaji | Konfirmasi |
| **THR** | Tunjangan hari raya | `thr` | | Konfirmasi |
| **Kasbon** | Pinjaman karyawan yang dipotong dari gaji berikutnya | `hr.loans` | Pinjaman, cash advance | Konfirmasi |
| **Pembagian service charge** | Pembagian uang service charge ke karyawan | | Uang service | Konfirmasi |
| **ESS** | Employee Self-Service: aplikasi ponsel karyawan untuk absensi, jadwal, cuti, dan slip gaji | app `ess` | | Final |

---

## 13. Akses dan Sistem

| Istilah | Definisi | Di kode | Dihindari | Status |
|---|---|---|---|---|
| **Role** | Kumpulan permission, misalnya kasir, supervisor, outlet manager, finance. Berlaku di dalam satu sistem | `org.roles` | Jabatan (itu istilah HR), level | Final |
| **Permission** | Hak melakukan satu aksi, misalnya `sales.order.void` | `permission code` | Akses, hak | Final |
| **Penugasan role** | Role user di satu outlet. User bisa jadi kasir di outlet A dan supervisor di outlet B | `user_outlet_roles` | | Final |
| **Role company** | Role yang berlaku di semua outlet satu company, misalnya finance, HR. Diberikan secara eksplisit. Owner punya akun terpisah di setiap sistem | | | Final |
| **Approval** | Persetujuan atasan untuk aksi sensitif. Di POS memakai PIN supervisor | `approved_by` | Otorisasi | Usulan |
| **Audit log** | Catatan aksi sensitif beserta pelaku, approver, waktu, dan nilai sebelum/sesudah | `audit_logs` | History | Final |
| **Online / offline** | Status koneksi tablet ke server. POS tetap jalan saat offline (ADR-0004) | | | Final |
| **Sync** | Penyelarasan data antara server dan SQLite di tablet lewat PowerSync | | | Final |
| **Antrian upload** | Perubahan di tablet yang belum terkirim ke server | `upload queue` | Pending | Final |
| **Idempotency key** | ID unik per operasi sehingga kiriman ulang tidak menggandakan data | UUID operasi | | Final |
| **Event** | Kabar bahwa sesuatu sudah terjadi di satu modul, misalnya pesanan lunas, lalu ditangani modul lain | `<module>.<entity>_<past_tense_verb>`, misalnya `sales.order_paid` | | Final |
| **Outbox** | Tabel tempat event disimpan di transaksi yang sama dengan datanya, lalu dikirim oleh worker | `outbox` | | Final |
| **Data awal** | Master data dan saldo awal per sistem yang diisi sebelum go-live | | Migrasi data | Final |

---

## 14. Pertanyaan Terbuka

Istilah berstatus **Konfirmasi** dikelompokkan menjadi pertanyaan untuk owner. Jawabannya menentukan definisi final dan dicatat di PRD area terkait. Pertanyaan yang sama dengan [overview](./overview.md#12-pertanyaan-terbuka) tidak diulang.

| # | Pertanyaan | Istilah terkait | Area | Status | Jawaban |
|---|---|---|---|---|---|
| G1 | Apakah jumlah tamu (pax) perlu dicatat di setiap order dine-in? | Pax | POS | Terbuka | |
| G2 | Apakah outlet buka lewat tengah malam? Kapan satu hari bisnis dimulai dan berakhir? | Hari bisnis, tutup hari | POS, FIN | Terbuka | |
| G3 | Bagaimana alur setoran uang tunai: dari kasir ke outlet manager, ke kantor, atau langsung ke bank? | Setoran, kas kecil | POS, FIN | Terbuka | |
| G4 | Apakah refund dan complimentary terjadi di operasional? Siapa yang boleh menyetujui? | Refund, complimentary | POS | Terbuka | |
| G5 | Metode pembayaran apa saja yang diterima? Apakah ada EDC dan dari bank mana? | Metode pembayaran, EDC, MDR | POS, FIN | Terbuka | |
| G6 | Apakah ada varian ukuran/suhu, paket, dan promo otomatis (happy hour, beli X gratis Y)? | Varian, paket, promo | POS | Terbuka | |
| G7 | Apakah ada barang dagang (dijual tanpa diolah) dan apakah cup/sedotan ikut dihitung stoknya per resep? | Barang dagang, perlengkapan | INV | Terbuka | |
| G8 | Apakah perlu mencatat yield bahan dan tanggal kadaluarsa per batch? | Yield, kadaluarsa | INV | Sebagian | Kadaluarsa: dilacak per batch hanya untuk barang yang ditandai (Yuli, 2026-12-25; BR-CORE-INVENTORY-019). Yield: belum dijawab, khusus sistem cafe |
| G9 | Metode valuasi stok yang diinginkan: rata-rata bergerak atau FIFO? | Metode valuasi, HPP | INV, FIN | Sebagian | Sistem warehouse: rata-rata bergerak (2026-12-25, BR-CORE-INVENTORY-031). Sistem cafe: belum |
| G10 | Apakah company PKP (kena PPN)? Berapa tarif PB1/PBJT di daerah tiap outlet? | PB1/PBJT, PPN | FIN | Terbuka | |
| G11 | Apakah ada service charge? Berlaku untuk tipe order apa? Apakah dibagikan ke karyawan? | Service charge, pembagian service charge | POS, HR | Terbuka | |
| G12 | Harga menu termasuk pajak atau belum? Bagaimana aturan pembulatannya? | Harga termasuk pajak, pembulatan | POS, FIN | Terbuka | |
| G13 | Apakah perlu laporan arus kas, rekonsiliasi bank dan ojol, serta pencatatan aset tetap di fase awal? | Arus kas, rekonsiliasi, aset tetap | FIN | Sebagian | Sistem warehouse: arus kas sederhana fase 1, rekonsiliasi bank Should di fase 1, aset tetap fase 2 (2026-12-25, PRD Finance warehouse). Rekonsiliasi ojol dan sistem cafe: belum |
| G14 | Status kerja karyawan apa saja yang ada, dan apakah karyawan bisa bekerja di lebih dari satu outlet? | Status kerja, penempatan | HR | Terbuka | |
| G15 | Komponen gaji apa saja yang dipakai (tunjangan, uang makan, lembur, potongan terlambat, BPJS, PPh 21, THR, kasbon)? | Komponen gaji, lembur, BPJS, PPh 21, THR, kasbon | HR | Terbuka | |
| G16 | Aturan absensi: radius geofence, toleransi terlambat, dan jenis izin apa saja? | Geofence, terlambat, izin | HR | Terbuka | |
| G17 | Apakah Yuli memakai daftar harga, termin pembayaran, dan batas kredit per customer? | Daftar harga, termin pembayaran, batas kredit | DST | Terjawab | Ya: harga standar + daftar harga khusus per customer, termin per customer, batas kredit dengan approval owner (2026-12-25, PRD Distribution) |
| G18 | Bagaimana penanganan barang rusak atau kurang saat pengiriman Yuli: retur, potong invoice, atau kirim ulang? | Retur penjualan B2B, penerimaan barang | DST, INV | Terjawab | Dipilih per kasus: invoice dari jumlah diterima baik, barang rusak dibawa kembali lewat retur penjualan, barang kurang dikirim ulang atau tidak ditagih (2026-12-25, PRD Distribution) |
