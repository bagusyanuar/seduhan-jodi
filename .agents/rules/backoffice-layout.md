---
description: Backoffice app shell (sidebar, sticky header with outlet switcher), ERP navigation, content grid, cards, component reuse order, semantic HTML.
trigger: glob
globs: "apps/warehouse/**/*.svelte,apps/cafe/**/*.svelte,apps/warehouse/**/nav.ts,apps/cafe/**/nav.ts"
paths:
  - "apps/warehouse/**/*.svelte"
  - "apps/cafe/**/*.svelte"
  - "apps/warehouse/**/nav.ts"
  - "apps/cafe/**/nav.ts"
---

# Backoffice Layout & Page Slicing

## 1. App Shell
- **Sidebar:** labelled, fixed left. Group labels, icon + text per item, collapsible groups, optional collapse to an icon rail (user-invoked, not the default).
- **Sticky header:** page title and breadcrumb, **active outlet switcher** (only outlets the user can access; switching resets outlet-scoped queries; not present in `apps/warehouse`, which has no outlets), global search (`Cmd+K` command palette), notifications, profile.
- Each web app (ADR-0010) has its own shell and navigation (section 2).
- **Main content:** owns the page padding (`p-6 lg:p-8`); full width, no `max-w-*` on dashboard pages.
- Mobile: sidebar becomes a sheet; grids collapse to one column.

## 2. Navigation (initial, refine per PRD)

Navigation and master data placement differ per app. Apply only the subsection of the app you are editing.

### 2.1 `apps/cafe`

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

### 2.2 `apps/warehouse`

| Group | Sidebar items |
|---|---|
| (no group) | Dashboard |
| Inventory | Barang, stok, stock opname, penyesuaian stok |
| Pembelian | Supplier, PO, penerimaan barang, tagihan supplier, retur pembelian |
| Penjualan | Customer, sales order, pengiriman |
| Keuangan | Defined by the Finance PRD |
| Sistem | Pengaturan (hub): user, role, company and warehouse, item categories, units |

- Place master data by how often it is used. Records that operational staff open in daily work (items, suppliers, customers) are sidebar items in their own group. Data that is set up once and rarely changed (users, roles, company and warehouse, item categories, units) and configuration live under `/settings/*`, reached through the settings hub page. Every `/settings/*` page has a breadcrumb back to the hub.
- Menu items and hub cards are filtered by permission.

## 3. Content Grid
- KPI row at the top when a page summarizes data (`grid-cols-2 lg:grid-cols-4`).
- Symmetric (`lg:grid-cols-2`) or proportioned 2/3 + 1/3 (`lg:grid-cols-3` with `lg:col-span-2`) splits. Gutters `gap-6`. No arbitrary bento tile sizes.
- Every distinct block sits in a `Card`, except a standalone `Table`, which brings its own bordered surface (do not double-wrap). Toolbar above, pagination below.

## 4. Component Reuse Order
Before writing markup:
1. `packages/ui` primitives (button, card, dialog, combobox, data-table, date picker, text field, toast, typography, …).
2. The feature's `presentation/components/`.
3. Only then new markup. A bare `<table>` or `<input>` where a primitive exists is a violation.

Extract on the **second** duplicate within a feature. A primitive needed by two features moves to `packages/ui`.

## 5. Semantic HTML
- One `<main>` per page, `<nav>` for sidebar/breadcrumbs/tabs, `<header>` for the sticky header and section headers, `<aside>` for side panels, `<footer>` for pagination and form action rows, `<section>` (with an accessible name) per content block, `<article>` only for self-contained items.
- One `<h1>` per page; headings never skip levels.
- Components keep their internal `<div>`s; sectioning is about how the page groups blocks.
