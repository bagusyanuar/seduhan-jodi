---
description: Navigation and master data placement of the cafe backoffice (apps/cafe).
trigger: glob
globs: "apps/cafe/**/*.svelte,apps/cafe/**/nav.ts"
paths:
  - "apps/cafe/**/*.svelte"
  - "apps/cafe/**/nav.ts"
---

# Cafe Navigation (`apps/cafe`)

Shell and layout: `backoffice-layout.md`. Initial navigation, refine per PRD.

| Group | Section | Examples |
|---|---|---|
| Operasional | Dashboard | KPI per outlet |
| | Penjualan | Transaksi, shift kasir, void/refund log |
| | Inventory | Stok, kartu stok, transfer, stock opname |
| | Pembelian | Supplier, PO, penerimaan barang |
| Keuangan | Keuangan | Jurnal, hutang/piutang, rekonsiliasi pembayaran, pajak |
| SDM | HR | Karyawan, absensi, jadwal shift, cuti, payroll |
| | Laporan | Penjualan, stok & HPP, keuangan, HR |
| Sistem | Pengaturan (hub) | Master menu & resep, outlet & perangkat, user & role, konfigurasi |

- Master data and configuration live under `/settings/*`, reached through the settings hub page, not top-level sidebar items. Every `/settings/*` page has a breadcrumb back to the hub.
- Menu items and hub cards are filtered by permission for the active outlet.
