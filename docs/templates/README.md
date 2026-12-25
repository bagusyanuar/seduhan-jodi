# Templates

Template standar untuk dokumen di `docs/`. Salin template ke lokasi tujuan, ganti nama filenya, lalu isi bagian yang relevan.

| Template | Dipakai untuk | Lokasi hasil |
|---|---|---|
| [`prd-area-template.md`](./prd-area-template.md) | PRD global satu area di satu sistem: peta fitur dan aturan lintas fitur | `prd/<sistem>/<area>/prd.md` |
| [`prd-feature-template.md`](./prd-feature-template.md) | PRD detail satu fitur | `prd/<sistem>/<area>/features/<fitur>/prd.md` |
| [`adr-template.md`](./adr-template.md) | Architecture Decision Record: satu keputusan teknis penting | `architecture/adr/NNNN-judul-keputusan.md` |
| [`user-story-template.md`](./user-story-template.md) | Kumpulan user story beserta acceptance criteria | `prd/<sistem>/<area>/features/<fitur>/user-stories.md` |

## Cara Pakai

```bash
# PRD global area baru
cp docs/templates/prd-area-template.md docs/prd/cafe/pos/prd.md

# PRD fitur baru (daftarkan kode fiturnya di peta fitur PRD global dulu)
mkdir -p docs/prd/cafe/pos/features/payment
cp docs/templates/prd-feature-template.md docs/prd/cafe/pos/features/payment/prd.md

# ADR baru (pakai nomor urut berikutnya)
cp docs/templates/adr-template.md docs/architecture/adr/NNNN-judul-keputusan.md

# User story fitur
cp docs/templates/user-story-template.md docs/prd/cafe/pos/features/payment/user-stories.md
```

- Hapus teks petunjuk (blok `> ...` dan komentar `<!-- -->`) setelah bagiannya diisi.
- Bagian yang tidak relevan jangan dihapus diam-diam. Tulis "Tidak berlaku" beserta alasan singkatnya.

## Konvensi ID

Setiap requirement diberi ID unik supaya bisa dirujuk dari user story, PR, test, dan issue. Dokumen disusun per sistem (ADR-0013), sehingga ID diawali kode sistem dan tidak pernah bentrok antar sistem.

| Level | Format | Contoh | Ditulis di |
|---|---|---|---|
| Fitur | `<JENIS>-<SISTEM>-<AREA>-<FITUR>-NNN` | `FR-WRH-INV-PRC-004`, `BR-CAF-POS-PAY-002`, `US-CAF-HR-ATT-007` | `prd/<sistem>/<area>/features/<fitur>/` |
| Area (lintas fitur) | `<JENIS>-<SISTEM>-<AREA>-NNN` | `NFR-CAF-POS-003`, `BR-WRH-INV-001` | `prd/<sistem>/<area>/prd.md` |
| Spek modul bersama | `<JENIS>-CORE-<MODUL>-NNN` | `BR-CORE-ORG-004` | `architecture/modules/<modul>.md` |
| Lintas sistem | `<JENIS>-SYS-NNN` | `BR-SYS-007` | dokumen di root `prd/` |
| Keputusan teknis | `ADR-NNNN` | `ADR-0004` | `architecture/adr/` |

Jenis: `FR` (functional requirement), `NFR` (non-functional requirement), `BR` (business rule), `US` (user story).

Kode sistem:

| Kode | Sistem | Folder |
|---|---|---|
| `WRH` | Warehouse (bisnis Yuli) | `prd/warehouse/` |
| `CAF` | Cafe (bisnis Seduhan Jodi) | `prd/cafe/` |

Kode area:

| Kode | Area | Dipakai di sistem |
|---|---|---|
| `OFC` | Office: company, lokasi, outlet, perangkat, user, role, pengaturan | Warehouse, cafe |
| `INV` | Inventory: barang, satuan, stok, opname, pembelian, resep, transfer | Warehouse, cafe |
| `DST` | Distribution: penjualan B2B (customer, sales order, pengiriman, invoice, piutang) | Warehouse |
| `POS` | POS: pemesanan, meja, pembayaran, shift, dapur, menu dan harga | Cafe |
| `FIN` | Finance: COA, jurnal, hutang/piutang, pajak, laporan keuangan | Warehouse, cafe |
| `HR` | HRIS: karyawan, absensi, jadwal, cuti, payroll, ESS | Cafe (warehouse diputuskan nanti) |

Kode modul di spek bersama sama dengan nama modul backend dalam huruf besar: `ORG`, `INVENTORY`, `PROCUREMENT`, `FINANCE`.

**Kode fitur** terdiri dari 3 huruf (misalnya `ORD`, `PAY`, `PIN` untuk POS, atau `ITM`, `PRC`, `OPN` untuk Inventory) dan didaftarkan di peta fitur PRD area masing-masing.

Aturan ID:

- Nomor urut berjalan per fitur (atau per area untuk ID level area, atau per modul untuk spek bersama), sehingga dua orang yang menulis fitur berbeda tidak pernah bentrok.
- Kode sistem, area, modul, dan fitur tidak pernah diganti atau dipakai ulang.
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
