# Sistem Warehouse (Yuli)

Sistem untuk bisnis distributor Yuli: membeli barang dari supplier, menyimpannya di gudang, dan menjualnya ke customer B2B (cafe Seduhan Jodi dan cafe lain). Saat ini tanpa produksi dan tanpa penjualan eceran.

| | |
|---|---|
| **Prefiks ID** | `WRH` |
| **Aplikasi** | `apps/warehouse` (web), `apps/warehouse-api` (backend) |
| **Modul backend** | `org`, `inventory`, `procurement`, `distribution`, `finance` (semua fase 1) |
| **Pemilik** | Developer sistem warehouse (ADR-0011) |
| **Fase** | Dikerjakan lebih dulu (ADR-0010) |

## Area

| Area | Folder | Kode area | Modul backend | Spek modul bersama | Status |
|---|---|---|---|---|---|
| Office | [`office/`](./office/prd.md) | `OFC` | `org` | [`org.md`](../../architecture/modules/org.md) | Draft |
| Inventory | [`inventory/`](./inventory/prd.md) | `INV` | `inventory`, `procurement` | [`inventory.md`](../../architecture/modules/inventory.md) (Draft), [`procurement.md`](../../architecture/modules/procurement.md) (Draft) | Draft |
| Distribution | [`distribution/`](./distribution/prd.md) | `DST` | `distribution` | Tidak ada (khusus sistem ini) | Draft |
| Finance | [`finance/`](./finance/prd.md) | `FIN` | `finance` | [`finance.md`](../../architecture/modules/finance.md) (Draft) | Draft |

## Fitur

| ID | Fitur | Area | Status |
|---|---|---|---|
| `WRH-OFC-AUT` | [Login dan sesi](./office/features/auth/prd.md) | Office | Draft |
| `WRH-OFC-USR` | [User](./office/features/user/prd.md) | Office | Draft |
| `WRH-OFC-ROL` | [Role dan permission](./office/features/role/prd.md) | Office | Draft |
| `WRH-OFC-CMP` | [Company dan lokasi](./office/features/company/prd.md) | Office | Draft |
| `WRH-INV-ITM` | [Barang dan satuan](./inventory/features/item/prd.md) | Inventory | Draft |
| `WRH-INV-STK` | [Stok dan kartu stok](./inventory/features/stock/prd.md) | Inventory | Draft |
| `WRH-INV-OPN` | [Stock opname](./inventory/features/stock-count/prd.md) | Inventory | Draft |
| `WRH-INV-ADJ` | [Penyesuaian stok dan waste](./inventory/features/stock-adjustment/prd.md) | Inventory | Draft |
| `WRH-INV-SUP` | [Supplier](./inventory/features/supplier/prd.md) | Inventory | Draft |
| `WRH-INV-PRC` | [Purchase order](./inventory/features/purchase-order/prd.md) | Inventory | Draft |
| `WRH-INV-RCV` | [Penerimaan barang](./inventory/features/goods-receipt/prd.md) | Inventory | Draft |
| `WRH-INV-SIN` | [Tagihan supplier](./inventory/features/supplier-invoice/prd.md) | Inventory | Draft |
| `WRH-INV-RTN` | [Retur pembelian](./inventory/features/purchase-return/prd.md) | Inventory | Draft |

Status rinci ada di peta fitur setiap PRD area.
