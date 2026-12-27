# ADR-0014: Inti modul `org` dibangun developer sistem warehouse

| | |
|---|---|
| **Status** | Accepted |
| **Tanggal** | 2026-12-27 |
| **Pengambil keputusan** | Tech lead project |
| **Dikonsultasikan ke** | Belum; developer sistem cafe dikabari setelah keputusan ini |
| **Menggantikan** | ADR-0011, sebagian: pemegang modul `org` dan `platform/middleware` di fase 0, dan definisi selesai fase 0 |
| **Terkait** | ADR-0010, ADR-0011, ADR-0012, [spek modul `org`](../modules/org.md), [PRD Office warehouse](../../prd/warehouse/office/prd.md) |

---

## Konteks

ADR-0011 membagi fondasi fase 0: `pkg/`, `platform/`, dan kerangka `apps/warehouse-api` dipegang developer sistem warehouse, sedangkan modul `org` (auth, user, role, permission, company, lokasi) dan `platform/middleware` dipegang developer sistem cafe. Fase 0 dinyatakan selesai ketika **kedua** aplikasi sistem bisa login, menjalankan migration `org`, dan memanggil satu endpoint contoh.

Kondisi per 2026-12-27:

- Bagian developer warehouse di fase 0 sudah selesai: `go.work`, `packages/go-core` (`pkg/`, `platform/`), dan kerangka `apps/warehouse-api` (epic #27 ditutup).
- Modul `org` dan `platform/middleware` belum dimulai. `apps/cafe-api` belum ada.
- Sistem warehouse dikerjakan lebih dulu (ADR-0010). Semua fitur fase 1 warehouse (barang, stok, pembelian, distribusi, finance) butuh login, scope `company_id`, pemeriksaan permission, dan lokasi gudang dari `org`.
- PRD fitur Office warehouse (`AUT`, `USR`, `ROL`, `CMP`) dan spek modul `org` sudah ditulis.

Dengan pembagian ADR-0011, seluruh fase 1 warehouse menunggu modul yang dipegang developer sistem lain, dan definisi selesai fase 0 juga menunggu kerangka `apps/cafe-api`.

## Faktor Pertimbangan

1. Jalur kritis sistem warehouse tidak tertahan
2. Satu versi modul `org` untuk kedua sistem (ADR-0012)
3. Kebutuhan khusus sistem cafe tetap dipegang developer yang memahaminya
4. Kode bersama tetap direview developer lainnya
5. Konteks fondasi (`pkg/`, `platform/`) tidak perlu diserahterimakan

## Opsi yang Dipertimbangkan

### Opsi 1: Tetap sesuai ADR-0011, menunggu developer sistem cafe

- **Kelebihan:** pembagian kerja tidak berubah; developer cafe memahami `org` sejak awal.
- **Kekurangan:** fase 1 warehouse tertahan sampai developer cafe mulai dan menyelesaikan `org`; definisi selesai fase 0 juga menunggu `apps/cafe-api`.

### Opsi 2: Developer warehouse membangun seluruh modul `org`, termasuk kebutuhan cafe

- **Kelebihan:** satu orang, satu desain, tidak ada yang ditunggu.
- **Kekurangan:** developer warehouse harus memutuskan kebutuhan cafe (penugasan role per outlet, PIN staff, perangkat POS) tanpa PRD cafe yang matang, dan beban kerjanya bertambah.

### Opsi 3: Developer warehouse membangun inti `org`; ekstensi khusus cafe tetap di developer cafe

Inti yang dibutuhkan kedua sistem (auth, sesi, user, role, permission, company, lokasi, perintah setup, query interface untuk modul lain, `platform/middleware`) dibangun developer warehouse mengikuti spek modul `org`. Ekstensi yang hanya dibutuhkan sistem cafe ditambahkan developer cafe di atas inti itu.

- **Kelebihan:** jalur kritis warehouse terbuka; kebutuhan cafe tetap di tangan developer cafe; inti sudah menyiapkan ruang untuk ekstensi (misalnya `outlet_id` di `org.user_roles`).
- **Kekurangan:** developer cafe mewarisi desain inti yang tidak ia buat; perlu batas yang jelas antara inti dan ekstensi.

## Keputusan

Kami memilih **Opsi 3**, karena membuka jalur kritis warehouse (faktor 1) tanpa memindahkan keputusan khusus cafe ke developer warehouse (faktor 3), dan memakai konteks fondasi yang sudah dipegang developer warehouse (faktor 5).

### Pemegang modul `org` (menggantikan baris `modules/org` di tabel fase 0 ADR-0011)

| Bagian | Pemegang |
|---|---|
| Inti `packages/go-core/modules/org`: auth (`user_identities` siap SSO), sesi, user, role, permission, company, lokasi, perintah setup, query interface untuk modul lain, migration `org`; dan `platform/middleware` (auth, scope company, permission) | Developer sistem warehouse |
| Ekstensi `org` khusus sistem cafe: penugasan role per outlet, PIN staff, registrasi perangkat POS, dan scope outlet di middleware | Developer sistem cafe, lewat PR yang direview developer warehouse |

### Definisi selesai fase 0 (menggantikan kalimat definisi selesai di ADR-0011)

Fase 0 dinilai **per sistem**:

- **Sistem warehouse** selesai ketika `apps/warehouse-api` bisa login, menjalankan migration `org`, dan memanggil satu endpoint contoh dengan response, error, dan pagination standar. Fase 1 warehouse boleh dimulai setelah itu.
- **Sistem cafe** selesai dengan kriteria yang sama untuk `apps/cafe-api`, saat developer cafe memulainya.

### Yang tidak berubah

- `packages/go-core/modules/org` tetap **bersama** setelah fase 0: PR wajib direview developer lainnya (ADR-0011).
- Perubahan di `packages/go-core` tetap harus lolos build dan test untuk setiap aplikasi sistem yang ada (ADR-0012).
- Aturan yang sama di kedua sistem tetap ditulis sekali di spek modul `org`; kebutuhan khusus satu sistem tetap di PRD sistem itu (ADR-0013).
- Sisa ADR-0011 (kepemilikan modul lain, `finance`, `CODEOWNERS`) tetap berlaku.

## Konsekuensi

### Positif

- Fase 1 warehouse bisa dimulai setelah inti `org` selesai, tanpa menunggu sistem cafe.
- Inti `org` dibangun di atas `platform/` oleh orang yang sama, sehingga konvensi auth, error, audit, dan event langsung konsisten.
- Developer cafe mulai dari inti yang sudah jalan dan tinggal menambah kebutuhan khusus cafe.

### Negatif / Trade-off

- Beban developer warehouse bertambah sebelum fitur fase 1.
- Developer cafe perlu mempelajari desain inti yang dibuat orang lain.
- Selama developer cafe belum aktif di repo, review kode bersama hanya dari AI reviewer (skill `pr-review`), bukan dari developer lainnya.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Inti `org` tidak cocok dengan kebutuhan cafe | Inti mengikuti spek modul `org` yang sudah memisahkan aturan bersama dan kebutuhan per sistem; titik ekstensi cafe (`outlet_id` di penugasan role, scope outlet di middleware) disiapkan di design task epic `org` |
| Kode bersama tidak direview developer lainnya | `pr-review` oleh agent selain penulis untuk setiap PR; developer cafe membaca ulang desain dan kode `org` saat bergabung, dan koreksinya lewat PR |
| Batas inti dan ekstensi kabur | Tabel pemegang di atas; ekstensi cafe ditulis di PRD Office cafe, bukan di spek modul `org` |

## Tindak Lanjut

- [x] Ubah status ADR-0011 menjadi digantikan sebagian oleh ADR-0014, dan perbarui index ADR
- [x] Perbarui pemilik di spek modul `org`, catatan fase di PRD Office warehouse, dan `AGENTS.md`
- [ ] Breakdown epic `CORE-ORG` (inti `org` dan `platform/middleware`) dengan developer warehouse sebagai assignee
- [ ] Kabari developer cafe tentang perubahan ini dan titik ekstensi untuk sistem cafe

## Kapan Ditinjau Ulang

- Jika developer cafe mulai aktif sebelum inti `org` selesai: pembagian sisa task bisa dibahas ulang.
- Jika kebutuhan cafe ternyata menuntut perubahan besar pada inti `org`.
- Jika jumlah developer bertambah.

## Referensi

- [ADR-0010](./0010-separate-systems-per-management.md), [ADR-0011](./0011-team-split-and-module-ownership.md), [ADR-0012](./0012-backend-apps-per-system-and-go-core.md), [ADR-0013](./0013-docs-per-system.md)
- [Spek modul `org`](../modules/org.md)
- Epic #27 CORE-PLATFORM (selesai)
