/**
 * Compile-time check (svelte-check) that apps can take every TanStack type they need from
 * `@seduhan/ui` (svelte-architecture.md section 6). Nothing imports this file.
 */
import type {
	ColumnDef,
	DataTableColumnMeta,
	PaginationState,
	RowSelectionState,
	SortingState
} from './index';

interface Row {
	id: string;
	qty: number;
}

export const columnDef: ColumnDef<Row, number> = {
	accessorKey: 'qty',
	header: 'Jumlah',
	meta: { numeric: true } satisfies DataTableColumnMeta
};
export const sorting: SortingState = [{ id: 'qty', desc: true }];
export const pagination: PaginationState = { pageIndex: 0, pageSize: 20 };
export const rowSelection: RowSelectionState = { 'row-1': true };
