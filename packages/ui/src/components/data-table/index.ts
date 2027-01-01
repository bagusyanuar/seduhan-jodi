export { default as DataTable } from './DataTable.svelte';
export { default as DataTableColumnHeader } from './DataTableColumnHeader.svelte';
export { default as DataTablePageSize } from './DataTablePageSize.svelte';
export { default as DataTablePagination } from './DataTablePagination.svelte';
export { default as DataTableView } from './DataTableView.svelte';
export {
	createDataTable,
	createDataTableColumnHelper,
	type CreateDataTableOptions
} from './create-data-table.svelte';
export {
	dataTableFeatures,
	type ColumnDef,
	type DataTableColumn,
	type DataTableColumnMeta,
	type DataTableFeatures,
	type DataTableHeader,
	type DataTableInstance
} from './data-table.features.svelte';
export { buildPageRange, type PageRangeItem, type PageRangeOptions } from './data-table.pagination';
export type {
	DataTableColumnHeaderProps,
	DataTablePageSizeProps,
	DataTablePaginationLabels,
	DataTablePaginationProps,
	DataTableProps,
	DataTableViewProps,
	SortableColumn
} from './data-table.types';

// What apps need from TanStack Table, so no app imports it directly (svelte-architecture.md section 6).
export {
	renderComponent,
	renderSnippet,
	type PaginationState,
	type RowSelectionState,
	type SortingState
} from '@tanstack/svelte-table';
