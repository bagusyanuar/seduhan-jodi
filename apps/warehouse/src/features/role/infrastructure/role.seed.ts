export interface RoleSeed {
	id: string;
	name: string;
	code: string | null;
}

/**
 * Built-in system roles plus the custom "Kurir" role used by mock seeds across `org` features
 * (docs/architecture/web-office.md section 11).
 */
export const ROLE_SEEDS: readonly RoleSeed[] = [
	{ id: '0195a1b2-0000-7000-8000-000000000101', name: 'Owner', code: 'owner' },
	{ id: '0195a1b2-0000-7000-8000-000000000102', name: 'Admin', code: 'admin' },
	{ id: '0195a1b2-0000-7000-8000-000000000103', name: 'Staf gudang', code: 'warehouse_staff' },
	{ id: '0195a1b2-0000-7000-8000-000000000104', name: 'Purchasing', code: 'purchasing' },
	{ id: '0195a1b2-0000-7000-8000-000000000105', name: 'Admin penjualan', code: 'sales_admin' },
	{ id: '0195a1b2-0000-7000-8000-000000000106', name: 'Finance', code: 'finance' },
	{ id: '0195a1b2-0000-7000-8000-000000000107', name: 'Kurir', code: null }
];
