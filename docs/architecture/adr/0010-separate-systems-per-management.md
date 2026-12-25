# ADR-0010: Sistem terpisah per manajemen (Seduhan Jodi dan Yuli) dalam satu monorepo, integrasi menyusul

| | |
|---|---|
| **Status** | Accepted, bagian struktur backend digantikan oleh ADR-0012 |
| **Tanggal** | 2026-12-25 |
| **Pengambil keputusan** | Tech lead project, owner |
| **Dikonsultasikan ke** | Owner |
| **Menggantikan** | ADR-0009 |
| **Terkait** | ADR-0001, ADR-0002, ADR-0006, ADR-0008 |

---

## Konteks

ADR-0009 menempatkan Seduhan Jodi dan Yuli sebagai dua company di **satu database** dan satu deployment, dengan alur antar company otomatis lewat event internal.

Setelah diskusi lanjutan, owner menegaskan bahwa **Yuli harus benar-benar berdiri sendiri**. Yuli dan Seduhan Jodi dikelola dua manajemen yang berbeda, dan sistemnya tidak boleh saling bergantung. Fakta lain dari ADR-0009 tetap berlaku:

- Yuli adalah distributor B2B yang membeli lalu menjual kembali, tanpa produksi dan tanpa POS. Customer-nya outlet Seduhan Jodi dan cafe lain.
- Seduhan Jodi membeli dari Yuli dan supplier lain. Pembelian dan penyimpanan dilakukan di setiap outlet.
- Yuli memberi harga khusus untuk Seduhan Jodi.

Owner juga memutuskan bahwa **sistem Yuli (warehouse) dikerjakan lebih dulu**, dan integrasi antar kedua sistem boleh menyusul di kemudian hari, misalnya lewat webhook.

Pertanyaannya: bagaimana memisahkan kedua sistem tanpa menulis kode yang sama dua kali, dan bagaimana menyiapkan integrasi yang akan datang.

## Faktor Pertimbangan

1. Yuli berdiri sendiri: data, database, deployment, dan ketersediaannya tidak bergantung pada Seduhan Jodi
2. Kode yang dipakai kedua sistem (auth, user dan role, stok, pembelian, finance) tidak ditulis dua kali
3. Integrasi di masa depan bisa ditambahkan tanpa membongkar desain
4. Tim bisa fokus per aplikasi
5. Sistem Yuli bisa dipisah ke repo sendiri kelak tanpa memisahkan data
6. Konsisten dengan ADR-0001 (monorepo), ADR-0002 (modular monolith), dan ADR-0008 (schema dan migration per modul)

## Opsi yang Dipertimbangkan

### Opsi 1: Tetap satu database, multi-company (ADR-0009)

- **Kelebihan:** alur antar company dan laporan gabungan paling mudah.
- **Kekurangan:** Yuli tidak berdiri sendiri. Gangguan, maintenance, atau backup satu database berdampak ke kedua bisnis. Memisahkan Yuli kelak berarti memisahkan data yang sudah bercampur.

### Opsi 2: Dua sistem di dua repo terpisah

- **Kelebihan:** pemisahan paling tegas, termasuk kode dan tim.
- **Kekurangan:** auth, user dan role, stok, pembelian, dan finance ditulis atau disalin dua kali. Perbaikan bug dan perubahan aturan harus dilakukan di dua tempat. Kontrak API dan UI kit juga harus dibagi lewat package yang dipublikasikan sejak hari pertama.

### Opsi 3: Dua sistem terpisah dalam satu monorepo

Satu kode Go API yang di-deploy dua kali dengan konfigurasi berbeda, masing-masing dengan database sendiri. Frontend per aplikasi. Integrasi antar sistem menyusul lewat API atau webhook.

- **Kelebihan:** data dan deployment terpisah sejak awal, kode dipakai bersama, dan repo masih bisa dipisah kelak.
- **Kekurangan:** konfigurasi modul per deployment harus dikelola. Laporan gabungan owner dan otomasi antar sistem baru tersedia setelah integrasi dibangun.

## Keputusan

Kami memilih **Opsi 3: dua sistem terpisah dalam satu monorepo**.

### Dua sistem

| | Sistem Yuli | Sistem Seduhan Jodi |
|---|---|---|
| Pengguna | Manajemen dan staf Yuli | Manajemen, outlet, dan staf Seduhan Jodi |
| Database | Database PostgreSQL sendiri | Database PostgreSQL sendiri |
| Deployment | Go API dan worker sendiri, domain sendiri | Go API dan worker sendiri, domain sendiri |
| Modul backend aktif | `org`, `inventory`, `procurement`, `distribution`, `finance` | `org`, `catalog`, `sales`, `inventory`, `procurement`, `finance`, `hr` |
| Aplikasi | `apps/warehouse` (web) | Backoffice cafe (web, nama diputuskan nanti), `pos`, `kds`, `ess` |
| PowerSync | Tidak dipakai | Dipakai untuk POS (ADR-0004) |

- Di production, kedua database sebaiknya di **instance terpisah** supaya backup, restore, dan maintenance benar-benar mandiri. Di development, keduanya boleh di satu server PostgreSQL lokal sebagai dua database.
- Setiap sistem tetap mengikuti ADR-0008 di dalam database-nya: schema per modul, migration per modul. Runner migration hanya menjalankan modul yang aktif di deployment itu.
- Tabel tetap membawa `company_id`. Saat ini setiap sistem hanya berisi satu company, tapi kolom ini menjaga konsistensi rule dan membuka kemungkinan multi-company di dalam satu sistem.
- Modul `distribution` (penjualan B2B: customer, sales order, pengiriman, invoice, piutang) tetap ada seperti di ADR-0009, dan hanya aktif di sistem Yuli.
- HRIS: modul `hr` aktif di sistem Seduhan Jodi. Apakah karyawan Yuli memakai HRIS sistem Seduhan Jodi atau modul `hr` di sistem Yuli **diputuskan nanti**.

### Kode bersama dalam satu monorepo

```text
apps/
├── api/                 # satu kode Go API, di-deploy sebagai sistem Yuli dan sistem Seduhan Jodi
├── warehouse/           # web app sistem Yuli
├── backoffice/          # web app sistem Seduhan Jodi (nama final diputuskan nanti)
├── pos/  kds/  ess/     # Flutter, sistem Seduhan Jodi
packages/
├── ui/                  # komponen UI bersama (presentational)
├── api-client/          # client hasil generate dari api-spec
├── backoffice-core/     # auth/session, konteks company dan outlet, helper API, guard
└── domain/<modul>/      # logika frontend tanpa UI: entity, mapper, repository, use-case
```

- **Backend per modul, bukan per aplikasi.** Modul yang sama (misalnya `inventory`) dipakai kedua sistem, hanya datanya yang beda.
- **Frontend per aplikasi.** Setiap aplikasi memiliki route, shell, menu, tema, dan halamannya sendiri. Tidak ada percabangan `if company` di kode.
- **Logika frontend yang dipakai dua aplikasi** dipindah ke `packages/domain/<modul>` (tanpa UI) ketika aplikasi kedua membutuhkannya, tidak sebelumnya.
- Arah dependensi: `apps → packages`. Aplikasi tidak saling import, dan package tidak import aplikasi.
- Stack backoffice di ADR-0006 (SvelteKit SPA, UI library sendiri, client hasil generate) berlaku untuk **kedua** web app.

### Integrasi menyusul (fase 2)

Di fase awal, kedua sistem **tidak terhubung**. Seduhan Jodi mencatat Yuli sebagai supplier biasa, dan Yuli mencatat Seduhan Jodi sebagai customer biasa. PO dan sales order diinput di sistem masing-masing.

Integrasi nanti berjalan lewat **API antar sistem atau webhook**, bukan database bersama:

```mermaid
sequenceDiagram
    participant SJ as Sistem Seduhan Jodi
    participant Y as Sistem Yuli
    SJ->>SJ: PO outlet ke Yuli disetujui (outbox)
    SJ->>Y: Kirim PO lewat API/webhook (idempotency key)
    Y->>Y: Draft sales order, dikonfirmasi admin penjualan Yuli
    Y->>Y: Pengiriman dan invoice (outbox)
    Y->>SJ: Kirim data pengiriman lewat API/webhook
    SJ->>SJ: Draft penerimaan barang, dikonfirmasi staf outlet
```

Yang disiapkan **sejak sekarang** supaya integrasi tidak membongkar desain:

| Disiapkan | Kegunaan saat integrasi |
|---|---|
| Master barang per sistem, plus mapping barang supplier di Seduhan Jodi (`procurement.supplier_items`) | Menerjemahkan barang Yuli ke barang Seduhan Jodi |
| Kolom referensi eksternal (`external_ref`) di PO, sales order, pengiriman, dan invoice | Menghubungkan dokumen di dua sistem |
| Penanda partner terhubung di supplier dan customer (`partner_link`, kosong sampai integrasi aktif) | Hanya partner terhubung yang diotomasi |
| Outbox dan event (rule `go-events-outbox.md`) | Sumber data webhook keluar |
| Idempotency key di setiap endpoint tulis | Kiriman ulang tidak membuat dokumen dobel |
| Hasil integrasi selalu draft yang dikonfirmasi manusia | Satu sistem tidak pernah langsung mengubah data sistem lain |

Laporan gabungan owner juga masuk fase 2, dengan menarik ringkasan dari kedua sistem.

### Urutan pengerjaan

**Sistem Yuli lebih dulu**: modul `org`, `inventory`, `procurement`, `distribution`, `finance`, dan web app `apps/warehouse`. Sistem Seduhan Jodi menyusul.

## Konsekuensi

### Positif

- Yuli berdiri sendiri: gangguan atau maintenance di satu sistem tidak menghentikan sistem lain.
- Data kedua manajemen terpisah secara fisik.
- Kode stok, pembelian, finance, auth, dan UI dipakai bersama.
- Memisahkan sistem Yuli ke repo lain kelak hanya memindah kode, bukan memisahkan data.
- Tim bisa fokus: satu aplikasi, satu sistem.

### Negatif / Trade-off

- Dua deployment, dua database, dan dua backup yang harus dioperasikan.
- Fase awal tanpa integrasi: pesanan Seduhan Jodi ke Yuli diinput dua kali, dan owner melihat dua sistem terpisah.
- Konfigurasi modul per deployment dan migration per sistem harus dijaga.
- Perubahan modul bersama (misalnya `inventory`) berdampak ke dua sistem, sehingga butuh pengujian untuk keduanya.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Perubahan modul bersama merusak salah satu sistem | Test dijalankan untuk kedua konfigurasi deployment di CI. Fitur khusus satu sistem diaktifkan lewat konfigurasi, bukan percabangan nama company |
| Integrasi fase 2 ternyata butuh perubahan besar | Kolom referensi eksternal, partner link, mapping, idempotency, dan pola draft disiapkan sejak awal |
| Duplikasi kode frontend antar web app | Logika dipindah ke `packages/domain/<modul>` begitu dipakai dua aplikasi |
| Migration modul berjalan di sistem yang tidak memakainya | Runner migration membaca daftar modul aktif dari konfigurasi deployment |

## Tindak Lanjut

- [ ] Revisi overview, glossary, personas, dan integrations untuk dua sistem dan integrasi fase 2
- [ ] Perbarui rule `multi-outlet.md`, rule frontend (glob `apps/warehouse/**`), `AGENTS.md`, dan skill terkait
- [ ] Putuskan nama web app sistem Seduhan Jodi
- [ ] Putuskan lokasi HRIS untuk karyawan Yuli
- [ ] Rancang konfigurasi modul per deployment dan runner migration per sistem saat scaffold
- [ ] PRD area Warehouse dan Distribution untuk sistem Yuli
- [ ] ADR integrasi antar sistem saat fase 2 dimulai

## Kapan Ditinjau Ulang

- Jika Yuli dijual atau dikembangkan tim lain (pertimbangkan memisah repo).
- Jika kebutuhan laporan gabungan owner menjadi mendesak sebelum integrasi fase 2.
- Jika perbedaan kebutuhan kedua sistem membuat modul bersama penuh pengecualian (pertimbangkan memisah modul).

## Referensi

- [ADR-0009](./0009-multi-company-and-distribution-module.md) (digantikan)
- [ADR-0006](./0006-backoffice-svelte-spa.md), [ADR-0008](./0008-database-and-migration-strategy.md)
