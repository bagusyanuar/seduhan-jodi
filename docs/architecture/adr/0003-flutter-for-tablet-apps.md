# ADR-0003: Flutter untuk aplikasi tablet (POS, KDS, ESS)

| | |
|---|---|
| **Status** | Accepted |
| **Tanggal** | 2026-12-24 |
| **Pengambil keputusan** | Tech lead project |
| **Dikonsultasikan ke** | - |
| **Menggantikan** | - |
| **Terkait** | ADR-0001, ADR-0004 |

---

## Konteks

POS berjalan di **tablet Android dan iPad**, dipakai beberapa kasir sekaligus, mendukung order di meja oleh waiter, serta melayani dine-in dan takeaway. POS harus:

- Tetap berjalan saat internet putus (offline-first, lihat ADR-0004)
- Mencetak struk dan order dapur ke printer thermal, serta membuka cash drawer
- Membaca barcode
- Responsif untuk traffic kafe yang cepat

Selain POS, ada kebutuhan Kitchen Display System (KDS) dan Employee Self-Service (ESS) untuk absensi, cuti, dan slip gaji yang memerlukan kamera dan GPS.

Backoffice tetap berbasis web (SvelteKit) karena dipakai staf kantor di desktop.

## Faktor Pertimbangan

1. Satu codebase untuk Android dan iOS
2. Dukungan offline dan database lokal yang matang
3. Akses hardware: printer (LAN/Bluetooth), kamera, GPS
4. Performa UI di tablet
5. Dukungan SDK sync offline (PowerSync)

## Opsi yang Dipertimbangkan

### Opsi 1: PWA (SvelteKit)

- **Kelebihan:** satu stack dengan backoffice, distribusi tanpa app store.
- **Kekurangan:** akses printer dan hardware terbatas (terutama di iOS), penyimpanan offline di browser kurang andal, proses background dibatasi.

### Opsi 2: Native (Kotlin + Swift)

- **Kelebihan:** akses hardware dan performa terbaik.
- **Kekurangan:** dua codebase, biaya pengembangan dan perawatan dua kali lipat.

### Opsi 3: Flutter

- **Kelebihan:** satu codebase untuk Android dan iOS, ekosistem offline matang (`drift`, SQLite), plugin printer ESC/POS tersedia, SDK PowerSync resmi, performa UI baik.
- **Kekurangan:** stack ketiga di monorepo, komponen UI tidak bisa dibagi dengan backoffice Svelte.

### Opsi 4: React Native

- **Kelebihan:** satu codebase, berbasis JS/TS.
- **Kekurangan:** tidak memberi keuntungan berbagi kode dengan backoffice (Svelte, bukan React), dan tim memilih Flutter.

## Keputusan

Kami memilih **Opsi 3: Flutter** untuk semua aplikasi tablet dan mobile: `apps/pos`, `apps/kds`, dan `apps/ess`.

Kode Dart bersama ditempatkan di `packages/dart/` (client API hasil generate dari OpenAPI, model, theme, auth) dan dikelola dengan pub workspace.

Panduan hardware:

- **Printer:** utamakan printer thermal LAN/WiFi (ESC/POS via TCP 9100) karena berjalan sama baiknya di Android dan iPad, dan bisa dipakai beberapa tablet.
- **Cash drawer:** terhubung ke printer, dibuka dengan perintah ESC/POS.
- **Barcode:** scanner Bluetooth mode HID atau kamera tablet.

## Konsekuensi

### Positif

- Satu codebase untuk Android dan iPad.
- Akses hardware dan penyimpanan offline jauh lebih andal dibanding PWA.
- POS, KDS, dan ESS berbagi package Dart yang sama.

### Negatif / Trade-off

- **Design system dibuat dua kali** (Svelte dan Flutter). Mitigasi: satu sumber design token (JSON) yang di-generate ke CSS variable dan `ThemeData` Dart.
- **Logika perhitungan POS** (pajak, diskon, service charge) ada di Dart dan Go. Server tetap menjadi sumber kebenaran, dan kedua implementasi diuji dengan fixture test bersama.
- Build iOS membutuhkan runner macOS dan proses distribusi app store atau MDM.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Hasil hitung harga berbeda antara tablet dan server | Fixture test bersama (JSON kasus dan hasil) dijalankan di test Go dan Dart. Server memvalidasi ulang setiap transaksi |
| Printer tertentu tidak kompatibel | Tetapkan model printer standar dan uji di kedua platform sebelum pengembangan berjalan jauh |
| Perbedaan perilaku Android dan iPad | Definition of Done mewajibkan pengujian di kedua platform |

## Tindak Lanjut

- [ ] Tentukan model tablet dan printer standar, lalu lakukan uji cetak di Android dan iPad
- [ ] Tentukan state management Flutter (Riverpod atau Bloc) beserta struktur folder
- [ ] Siapkan design token bersama untuk Svelte dan Flutter
- [ ] Tentukan strategi distribusi aplikasi ke tablet outlet (store, TestFlight, atau MDM)

## Kapan Ditinjau Ulang

- Jika client beralih ke perangkat POS khusus dengan SDK yang tidak didukung Flutter.
- Jika kebutuhan KDS atau ESS ternyata lebih cocok sebagai web app.

## Referensi

- [Flutter](https://flutter.dev)
- [PowerSync Flutter SDK](https://docs.powersync.com/client-sdk-references/flutter)
