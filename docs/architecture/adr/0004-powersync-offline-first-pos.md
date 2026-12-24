# ADR-0004: PowerSync untuk POS offline-first

| | |
|---|---|
| **Status** | Accepted |
| **Tanggal** | 2026-12-24 |
| **Pengambil keputusan** | Tech lead project |
| **Dikonsultasikan ke** | Client (kebijakan kepemilikan meja saat offline) |
| **Menggantikan** | - |
| **Terkait** | ADR-0002, ADR-0003 |

---

## Konteks

Outlet client adalah kafe dengan traffic cepat. Internet di outlet tidak sering putus, tetapi ketika putus atau lambat, transaksi tidak boleh berhenti. Mati lampu juga perlu diantisipasi.

Kebutuhan POS:

- Beberapa kasir dalam satu outlet
- Waiter mengambil order di meja dari tablet
- Dine-in dan takeaway
- Tablet Android dan iPad (Flutter, ADR-0003)

Pertanyaan utamanya: bagaimana POS tetap berjalan tanpa internet, dan bagaimana data antar tablet disinkronkan.

## Faktor Pertimbangan

1. Transaksi tetap berjalan saat internet putus atau lambat
2. Tetap berjalan saat mati lampu
3. Kecepatan UI kasir
4. Kompleksitas implementasi dan operasional
5. Server tetap menjadi sumber kebenaran untuk validasi bisnis
6. Biaya hardware per outlet

## Opsi yang Dipertimbangkan

### Opsi 1: Cloud-only

Semua tablet langsung memanggil API cloud.

- **Kelebihan:** paling sederhana.
- **Kekurangan:** POS berhenti saat internet putus, dan terasa lambat saat internet lambat.

### Opsi 2: Edge server per outlet

Mini PC di outlet menjalankan service Go dengan SQLite. Tablet berkomunikasi lewat LAN, dan edge yang melakukan sync ke cloud.

- **Kelebihan:** semua tablet tetap sinkron lewat LAN saat internet putus.
- **Kekurangan:** mekanisme sync dan resolusi konflik harus dibangun sendiri, ada hardware tambahan per outlet, dan saat mati lampu edge serta LAN ikut mati tanpa UPS.

### Opsi 3: PowerSync

Postgres disinkronkan ke SQLite lokal di setiap tablet. Penulisan masuk ke SQLite lokal lebih dulu, lalu di-upload lewat Go API.

- **Kelebihan:** sync dan antrian upload sudah tersedia, SDK Flutter matang, UI selalu cepat karena membaca dan menulis lokal, tiap tablet tetap berjalan dengan baterai saat mati lampu, tanpa hardware tambahan.
- **Kekurangan:** saat internet putus, tablet tidak saling melihat perubahan karena sync selalu lewat cloud. Ada ketergantungan pada layanan PowerSync (Cloud atau self-hosted).

### Opsi 4: PowerSync + edge server

- **Kelebihan:** paling lengkap.
- **Kekurangan:** dua jalur sync yang harus dijaga konsisten, kompleksitas naik tajam.

## Keputusan

Kami memilih **Opsi 3: PowerSync saja**, tanpa edge server untuk saat ini.

Client menyetujui kebijakan berikut: **saat internet putus, sebuah meja atau bill hanya dilayani dari tablet yang membukanya.**

Aturan desain yang mengikuti keputusan ini:

1. **Local-first:** semua aksi POS membaca dan menulis SQLite lokal. Tidak ada "mode offline" yang dipilih kasir. UI hanya menampilkan indikator status sync dan jumlah antrian upload.
2. **Kepemilikan bill:** setiap bill menyimpan `device_id` pembukanya. Saat offline, tablet lain hanya bisa membaca bill tersebut. Ambil alih bill membutuhkan PIN supervisor dan dicatat di audit log.
3. **Operasi append-only:** order disimpan sebagai rangkaian operasi (`ItemAdded`, `ItemVoided`, `DiscountApplied`, `PaymentAdded`), bukan menimpa state, sehingga konflik saat sync minimal.
4. **ID dari client:** semua entitas yang dibuat di tablet memakai UUID v7.
5. **Upload idempotent:** endpoint upload di Go API aman dipanggil berulang dengan ID yang sama. Server memvalidasi ulang harga, pajak, dan diskon.
6. **Sync per outlet:** sync rules memfilter data per `outlet_id`. Data sensitif (HPP, harga modal, margin) tidak pernah dikirim ke tablet.
7. **Cetak dapur langsung** dari tablet ke printer LAN, sehingga dapur tetap menerima order saat internet putus.
8. **Pembayaran saat offline:** hanya tunai dan EDC. QRIS dinonaktifkan otomatis karena membutuhkan internet.
9. **Batas offline:** tablet boleh offline maksimal dalam jangka waktu tertentu (usulan 24 jam) sebelum wajib sync. Nilai pastinya ditetapkan di PRD POS.
10. **Setup awal tablet** membutuhkan internet untuk sync data master pertama kali.
11. **UPS kecil** untuk router, modem, dan printer masuk daftar hardware standar outlet.

Desain ini sengaja dibuat agar edge server bisa ditambahkan kelak sebagai relay LAN tanpa merombak aplikasi POS: semua akses data POS melalui satu lapisan repository di Flutter, dan format operasi tidak bergantung pada jalur sync.

## Konsekuensi

### Positif

- Kasir tetap cepat, baik saat internet lancar, lambat, maupun putus.
- POS tetap berjalan saat mati lampu, selama baterai tablet cukup.
- Tidak perlu membangun mekanisme sync sendiri.
- Tidak ada hardware server tambahan di outlet.

### Negatif / Trade-off

- Saat offline, status meja antar tablet tidak sinkron. Waiter dan kasir harus mengikuti kebijakan kepemilikan bill.
- QRIS tidak tersedia saat offline.
- Laporan penjualan real-time di backoffice tertunda sampai tablet kembali online.
- Ketergantungan pada PowerSync. Pilihan antara PowerSync Cloud dan self-hosted (Open Edition) masih perlu diputuskan.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Dua tablet mengubah bill yang sama saat offline | Kepemilikan bill per device, ambil alih dengan PIN, dan operasi append-only |
| Upload ganda saat koneksi tidak stabil | Endpoint upload idempotent berdasarkan ID dari client |
| Harga atau promo di tablet basi karena terlalu lama offline | Batas maksimal offline dan validasi ulang di server |
| Data sensitif bocor ke tablet | Sync rules di-review sebagai batas keamanan |
| Tablet hilang atau rusak sebelum sempat sync | Indikator antrian upload yang jelas, dan prosedur tutup shift mewajibkan sync |

## Tindak Lanjut

- [ ] Putuskan PowerSync Cloud atau self-hosted (biaya, lisensi, operasional)
- [ ] Rancang skema data POS dan sync rules per outlet
- [ ] Rancang endpoint upload idempotent di Go API
- [ ] Tetapkan batas maksimal offline dan perilaku tutup shift di PRD POS
- [ ] Minta konfirmasi tertulis client atas kebijakan kepemilikan meja saat offline
- [ ] Tambahkan UPS ke spesifikasi hardware outlet di `operations/`

## Kapan Ditinjau Ulang

- Jika internet di outlet ternyata sering putus dan pelayanan dine-in terganggu oleh kebijakan kepemilikan bill. Pertimbangkan edge server sebagai relay LAN (Opsi 4).
- Jika biaya atau lisensi PowerSync tidak lagi sesuai.

## Referensi

- [PowerSync documentation](https://docs.powersync.com)
- [PowerSync Flutter SDK](https://docs.powersync.com/client-sdk-references/flutter)
