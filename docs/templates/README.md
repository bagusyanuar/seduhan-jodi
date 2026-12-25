# Templates

Template standar untuk dokumen di `docs/`. Salin template ke lokasi tujuan, ganti nama filenya, lalu isi bagian yang relevan.

| Template | Dipakai untuk | Lokasi hasil |
|---|---|---|
| [`prd-area-template.md`](./prd-area-template.md) | PRD global satu area: peta fitur dan aturan lintas fitur | `prd/<area>/prd.md` |
| [`prd-feature-template.md`](./prd-feature-template.md) | PRD detail satu fitur | `prd/<area>/features/<fitur>/prd.md` |
| [`adr-template.md`](./adr-template.md) | Architecture Decision Record: satu keputusan teknis penting | `architecture/adr/NNNN-judul-keputusan.md` |
| [`user-story-template.md`](./user-story-template.md) | Kumpulan user story beserta acceptance criteria | `prd/<area>/features/<fitur>/user-stories.md` |

## Cara Pakai

```bash
# PRD global area baru
cp docs/templates/prd-area-template.md docs/prd/pos/prd.md

# PRD fitur baru (daftarkan kode fiturnya di peta fitur PRD global dulu)
mkdir -p docs/prd/pos/features/payment
cp docs/templates/prd-feature-template.md docs/prd/pos/features/payment/prd.md

# ADR baru (pakai nomor urut berikutnya)
cp docs/templates/adr-template.md docs/architecture/adr/NNNN-judul-keputusan.md

# User story fitur
cp docs/templates/user-story-template.md docs/prd/pos/features/payment/user-stories.md
```

- Hapus teks petunjuk (blok `> ...` dan komentar `<!-- -->`) setelah bagiannya diisi.
- Bagian yang tidak relevan jangan dihapus diam-diam. Tulis "Tidak berlaku" beserta alasan singkatnya.

## Konvensi ID

Setiap requirement diberi ID unik supaya bisa dirujuk dari user story, PR, test, dan issue.

| Level | Format | Contoh | Ditulis di |
|---|---|---|---|
| Fitur | `<JENIS>-<AREA>-<FITUR>-NNN` | `FR-POS-PAY-004`, `BR-WH-RCP-002`, `US-HR-ATT-007` | `prd/<area>/features/<fitur>/` |
| Area (lintas fitur) | `<JENIS>-<AREA>-NNN` | `NFR-POS-003`, `BR-FIN-001` | `prd/<area>/prd.md` |
| Lintas area | `<JENIS>-SYS-NNN` | `NFR-SYS-002` | dokumen di root `prd/` |
| Keputusan teknis | `ADR-NNNN` | `ADR-0004` | `architecture/adr/` |

Jenis: `FR` (functional requirement), `NFR` (non-functional requirement), `BR` (business rule), `US` (user story).

Kode area:

| Kode | Area |
|---|---|
| `POS` | POS: pemesanan, meja, pembayaran, shift, dapur, menu dan harga |
| `WH` | Warehouse: stok, resep dan bahan baku, transfer, opname, pembelian |
| `FIN` | Finance: COA, jurnal, hutang/piutang, pajak, laporan keuangan |
| `HR` | HRIS: karyawan, absensi, jadwal, cuti, payroll, ESS |
| `DST` | Distribution: penjualan B2B distributor Yuli (customer, sales order, pengiriman, invoice, piutang) |
| `OFC` | Office: company, outlet, perangkat, user, role, pengaturan |
| `SYS` | Lintas area: sync, audit, notifikasi, integrasi |

**Kode fitur** terdiri dari 3 huruf (misalnya `ORD`, `TBL`, `PAY`, `SHF`, `CAT` untuk area POS, atau `PRC`, `RCP`, `OPN` untuk Warehouse) dan didaftarkan di peta fitur PRD global area masing-masing.

Aturan ID:

- Nomor urut berjalan per fitur (atau per area untuk ID level area), sehingga dua orang yang menulis fitur berbeda tidak pernah bentrok.
- Kode area dan kode fitur tidak pernah diganti atau dipakai ulang.
- Nomor tidak pernah dipakai ulang. Requirement yang dihapus ditandai `~~coret~~` beserta alasannya, bukan dihapus.
- Satu ID untuk satu hal yang bisa diuji.

## Status Dokumen

| Status | Arti |
|---|---|
| `Draft` | Sedang ditulis, belum siap direview |
| `Review` | Siap direview oleh tim atau client |
| `Approved` | Disetujui dan menjadi acuan pengembangan |
| `Deprecated` | Tidak berlaku lagi. Cantumkan pengganti jika ada |

Status ADR sedikit berbeda: `Proposed`, `Accepted`, `Rejected`, `Superseded`. Lihat [`adr-template.md`](./adr-template.md).
