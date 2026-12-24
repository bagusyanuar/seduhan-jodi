# Templates

Template standar untuk dokumen di `docs/`. Salin template ke lokasi tujuan, ganti nama filenya, lalu isi bagian yang relevan.

| Template | Dipakai untuk | Lokasi hasil |
|---|---|---|
| [`prd-template.md`](./prd-template.md) | Product Requirement Document per area produk atau fitur besar | `prd/<area>/prd.md` |
| [`adr-template.md`](./adr-template.md) | Architecture Decision Record: satu keputusan teknis penting | `architecture/adr/NNNN-judul-keputusan.md` |
| [`user-story-template.md`](./user-story-template.md) | Kumpulan user story beserta acceptance criteria | `prd/<area>/user-stories.md` |

## Cara Pakai

```bash
# PRD area baru
cp docs/templates/prd-template.md docs/prd/pos/prd.md

# ADR baru (pakai nomor urut berikutnya)
cp docs/templates/adr-template.md docs/architecture/adr/NNNN-judul-keputusan.md

# User story area
cp docs/templates/user-story-template.md docs/prd/pos/user-stories.md
```

- Hapus teks petunjuk (blok `> ...` dan komentar `<!-- -->`) setelah bagiannya diisi.
- Bagian yang tidak relevan jangan dihapus diam-diam. Tulis "Tidak berlaku" beserta alasan singkatnya.

## Konvensi ID

Setiap requirement diberi ID unik supaya bisa dirujuk dari user story, PR, test, dan tiket.

| Prefix | Arti | Contoh |
|---|---|---|
| `FR` | Functional Requirement | `FR-POS-012` |
| `NFR` | Non-Functional Requirement | `NFR-POS-003` |
| `BR` | Business Rule | `BR-FIN-007` |
| `US` | User Story | `US-INV-021` |
| `ADR` | Architecture Decision Record | `ADR-0004` |

Kode modul (pemetaan kode ke folder area ada di [`docs/prd/README.md`](../prd/README.md)):

| Kode | Modul |
|---|---|
| `POS` | Point of Sale: order, meja, pembayaran, shift kasir |
| `CAT` | Catalog: menu, harga, modifier, promo |
| `INV` | Inventory / Warehouse: stok, resep, transfer, opname |
| `PRC` | Procurement: supplier, purchase order, penerimaan barang |
| `FIN` | Finance: COA, jurnal, AP/AR, laporan keuangan, pajak |
| `HR` | HRIS: karyawan, absensi, shift, cuti, payroll |
| `ORG` | Organisasi: company, outlet, user, role, permission |
| `SYS` | Lintas sistem: sync, audit log, notifikasi, integrasi |

Aturan ID:

- Nomor urut per modul dan tidak pernah dipakai ulang. Requirement yang dihapus ditandai `~~coret~~` beserta alasannya, bukan dihapus.
- Satu ID untuk satu hal yang bisa diuji.

## Status Dokumen

| Status | Arti |
|---|---|
| `Draft` | Sedang ditulis, belum siap direview |
| `Review` | Siap direview oleh tim atau client |
| `Approved` | Disetujui dan menjadi acuan pengembangan |
| `Deprecated` | Tidak berlaku lagi. Cantumkan pengganti jika ada |

Status ADR sedikit berbeda: `Proposed`, `Accepted`, `Rejected`, `Superseded`. Lihat [`adr-template.md`](./adr-template.md).
