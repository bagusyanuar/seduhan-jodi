import {
	columnFilteringFeature,
	columnVisibilityFeature,
	createFilteredRowModel,
	createPaginatedRowModel,
	createSortedRowModel,
	filterFns,
	globalFilteringFeature,
	metaHelper,
	rowPaginationFeature,
	rowSelectionFeature,
	rowSortingFeature,
	sortFns,
	tableFeatures,
	type CellData,
	type Column,
	type ColumnDef as TanstackColumnDef,
	type Header,
	type RowData
} from '@tanstack/svelte-table';
import type { SvelteTable } from '@tanstack/svelte-table';
import type { TableAlign } from '../table/table.variants';

/** Layout a column definition carries for itself, read by `DataTable` for its head and cells. */
export interface DataTableColumnMeta {
	align?: TableAlign;
	/** Right-aligned `tabular-nums` for money and quantities. */
	numeric?: boolean;
}

/**
 * The one feature set of every table in the apps (`tanstack-svelte` skill section 2). v9 resolves
 * table APIs from this concrete object, which is what lets `DataTable` call `getVisibleCells()`
 * and the pagination APIs. A feature a table does not use stays inert. Add a feature here, never
 * in a second feature set.
 */
export const dataTableFeatures = tableFeatures({
	rowSortingFeature,
	columnFilteringFeature,
	globalFilteringFeature,
	rowPaginationFeature,
	rowSelectionFeature,
	columnVisibilityFeature,
	filteredRowModel: createFilteredRowModel(),
	sortedRowModel: createSortedRowModel(),
	paginatedRowModel: createPaginatedRowModel(),
	filterFns,
	sortFns,
	columnMeta: metaHelper<DataTableColumnMeta>()
});

export type DataTableFeatures = typeof dataTableFeatures;

/** A table instance built by `createDataTable`. */
export type DataTableInstance<TData extends RowData> = SvelteTable<DataTableFeatures, TData>;

/** A column definition for the app feature set; apps never name the feature set themselves. */
export type ColumnDef<
	TData extends RowData,
	TValue extends CellData = CellData
> = TanstackColumnDef<DataTableFeatures, TData, TValue>;

export type DataTableColumn<TData extends RowData, TValue extends CellData = CellData> = Column<
	DataTableFeatures,
	TData,
	TValue
>;

export type DataTableHeader<TData extends RowData, TValue extends CellData = CellData> = Header<
	DataTableFeatures,
	TData,
	TValue
>;
