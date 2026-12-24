# ADR-0007: Stack aplikasi Flutter (Riverpod, Drift + PowerSync, UI kit `S`, package Dart bersama)

| | |
|---|---|
| **Status** | Accepted |
| **Tanggal** | 2026-12-24 |
| **Pengambil keputusan** | Tech lead project |
| **Dikonsultasikan ke** | - |
| **Menggantikan** | - |
| **Terkait** | ADR-0003, ADR-0004, ADR-0006 |

---

## Konteks

ADR-0003 memilih Flutter untuk POS, KDS, dan ESS, tetapi menyisakan tindak lanjut: state management, struktur kode, dan cara berbagi kode antar app. ADR-0004 menetapkan PowerSync untuk POS offline-first.

Tim punya dua project Flutter sebelumnya sebagai referensi:

- **vgreen:** app lapangan berbasis ponsel, online-first (Dio ke API), Riverpod, feature-first Clean Architecture.
- **redneck_pos:** POS F&B offline-first dengan PowerSync + Postgres + backend Go, Riverpod, Drift, dan guardrail offline yang matang (transaksi atomik, ledger append-only, nomor struk per device, auth dua lapis).

Ketiga app seduhan-jodi juga punya bentuk berbeda: POS dan KDS di tablet landscape, ESS di ponsel karyawan dalam posisi portrait.

## Faktor Pertimbangan

1. Memakai pola yang sudah terbukti dan dikuasai tim
2. Cocok dengan offline-first POS (ADR-0004)
3. Kode bersama antar POS, KDS, dan ESS tanpa duplikasi
4. Konsistensi dengan arsitektur Go dan backoffice

## Opsi yang Dipertimbangkan

### Referensi dasar

- **vgreen:** pondasi arsitektur bagus, tapi data layer-nya hanya remote dan desainnya untuk ponsel. Nggak ada pola offline.
- **redneck_pos:** domain dan arsitektur offline-nya hampir sama dengan kebutuhan POS seduhan-jodi.

### State management

- **Riverpod:** dipakai di kedua project referensi, mendukung stream dan DI.
- **Bloc:** nggak ada pengalaman tim di project referensi.

### Database lokal

- **PowerSync SQLite langsung (raw SQL):** lebih sedikit dependensi, tapi query tidak bertipe.
- **Drift di atas PowerSync** (`drift_sqlite_async`): query dan stream bertipe, sudah dipakai di redneck_pos.

## Keputusan

1. **redneck_pos menjadi dasar** rules dan skills Flutter. vgreen menjadi pelengkap untuk ESS (integrasi remote, kompresi foto, bento grid untuk beranda ESS).
2. **State management: Riverpod** (`Notifier`, `AsyncNotifier`, `StreamNotifier`).
3. **Database lokal: Drift di atas PowerSync** untuk POS dan KDS.
4. **Feature-first Clean Architecture** (`domain` / `data` / `presentation`) dengan tiga jenis data source: `local` (POS dan KDS), `remote` (client Dart hasil generate dari OpenAPI), dan `mock` (lewat `MockFlags`).
5. **Package Dart bersama** di `packages/dart/`: `core`, `api_client` (generate), `database`, `hardware`, dan `ui`.
6. **UI kit dengan prefix `S`** (`SButton`, `SCard`, `SMoneyText`, dan seterusnya) di `packages/dart/ui`, semi-headless, dengan tema dari design token bersama backoffice.
7. **Bentuk app:** POS dan KDS untuk tablet landscape (POS memakai layout dua panel), ESS untuk ponsel portrait dan online-first.
8. **KDS saat offline:** selama internet putus, KDS tidak menerima order baru dari tablet kasir, karena sync PowerSync selalu lewat cloud. **Cadangannya printer dapur LAN**: POS selalu mencetak tiket dapur, ada atau tidak ada KDS. KDS menampilkan status sync dengan jelas supaya dapur tahu kapan harus berpegang pada tiket cetak.

Yang tidak dibawa dari redneck_pos: tier Lite/Pro/Enterprise beserta entitlement dan migrasinya, desain mobile portrait untuk POS, brand dan palet Redneck, serta prefix `R`. Kolom `tenant_id` diganti `company_id` / `outlet_id`.

Konvensi detail ada di `.agents/rules/flutter-*.md` dan skill `flutter-scaffold-feature`, `offline-schema-and-sync`, `flutter-api-integration`, `flutter-feature-testing`, `flutter-build-check`, serta `bento-grid-ui`.

## Konsekuensi

### Positif

- Pola offline POS sudah teruji di project sebelumnya, sehingga risiko desain berkurang.
- Kode bersama (database, hardware, UI kit, client API) cukup ditulis sekali untuk tiga app.
- Arsitektur berlapis yang sama di Go, Svelte, dan Flutter memudahkan perpindahan antar bagian.

### Negatif / Trade-off

- Drift menambah langkah codegen (`build_runner`) dan harus diselaraskan dengan schema PowerSync.
- UI kit `S` dibangun dari awal, terpisah dari `packages/ui` milik Svelte. Yang dibagi hanya token desain.
- KDS tidak berguna selama offline. Dapur bergantung pada printer.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Schema Drift dan PowerSync tidak sinkron | Satu skill (`offline-schema-and-sync`) yang memperbarui keduanya, plus test terhadap database in-memory |
| Client keberatan KDS tidak jalan saat offline | Konfirmasi ke client. Jika tidak diterima, tinjau ulang ADR-0004 untuk relay LAN (edge server) |
| Printer dapur gagal saat offline | Antrian cetak lokal dengan retry, dan status printer terlihat di POS |

## Tindak Lanjut

- [ ] Konfirmasi ke client bahwa printer dapur cukup sebagai cadangan KDS saat offline
- [ ] Scaffold `packages/dart/*` dan app POS
- [ ] Tulis skill hardware (printer ESC/POS, cash drawer) setelah model printer ditetapkan
- [ ] Tulis skill `fnb-pricing` beserta fixture bersama dengan Go

## Kapan Ditinjau Ulang

- Jika client mewajibkan KDS tetap menerima order saat offline.
- Jika ESS ternyata harus berjalan di perangkat bersama, bukan ponsel pribadi.

## Referensi

- [Riverpod](https://riverpod.dev)
- [Drift](https://drift.simonbinder.eu)
- [PowerSync Flutter SDK](https://docs.powersync.com/client-sdk-references/flutter)
