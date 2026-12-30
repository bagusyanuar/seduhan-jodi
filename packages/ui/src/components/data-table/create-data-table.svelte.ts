import {
	createColumnHelper,
	createTable,
	type ColumnHelper,
	type OnChangeFn,
	type PaginationState,
	type RowData,
	type RowSelectionState,
	type SortingState,
	type TableOptions
} from '@tanstack/svelte-table';
import {
	dataTableFeatures,
	type ColumnDef,
	type DataTableFeatures,
	type DataTableInstance
} from './data-table.features.svelte';

/**
 * Options of `createDataTable` (docs/architecture/web-foundation.md section 6.4). Pass `data`,
 * `rowCount`, and every `state` slice as getters (`get data() { return rows; }`): a plain value
 * is read once and the table stops following it. Every controlled slice needs its `on*Change`
 * updater, or the slice is frozen.
 */
export interface CreateDataTableOptions<TData extends RowData> {
	readonly data: ReadonlyArray<TData>;
	// eslint-disable-next-line @typescript-eslint/no-explicit-any -- each column keeps its own value type (columnHelper.columns)
	readonly columns: ReadonlyArray<ColumnDef<TData, any>>;
	/** Total rows on the server, required with `manualPagination`. Leave it undefined while unknown. */
	readonly rowCount?: number;
	readonly state?: {
		readonly sorting?: SortingState;
		readonly pagination?: PaginationState;
		readonly rowSelection?: RowSelectionState;
	};
	readonly onSortingChange?: OnChangeFn<SortingState>;
	readonly onPaginationChange?: OnChangeFn<PaginationState>;
	readonly onRowSelectionChange?: OnChangeFn<RowSelectionState>;
	/** `data` is already the requested page; pass `rowCount` too. */
	readonly manualPagination?: boolean;
	/** `data` is already sorted by the server. */
	readonly manualSorting?: boolean;
	readonly getRowId?: (row: TData, index: number) => string;
}

/** Index of the last page, or `undefined` while the page count is not known yet. */
function lastPageIndex<TData extends RowData>(table: DataTableInstance<TData>): number | undefined {
	const { manualPagination, rowCount, pageCount } = table.options;
	if (manualPagination && rowCount === undefined && (pageCount ?? -1) === -1) return undefined;
	const count = table.getPageCount();
	if (!Number.isFinite(count) || count < 0) return undefined;
	return Math.max(0, count - 1);
}

/**
 * Builds a table on the app feature set with auto-reset off (`tanstack-svelte` skill section 3).
 * It creates effects, so call it only during component initialisation (`effect_orphan`), never
 * from a story's own script, an event handler, or module scope.
 */
export function createDataTable<TData extends RowData>(
	options: CreateDataTableOptions<TData>
): DataTableInstance<TData> {
	// Copy property descriptors, not values, so the caller's getters stay getters.
	const tableOptions = Object.defineProperties(
		{},
		{
			...Object.getOwnPropertyDescriptors(options),
			features: { value: dataTableFeatures, enumerable: true },
			// Off for good: the adapter re-proxies `data` on every option sync, the row model sees new
			// data each time, and an auto-reset would undo every page click.
			autoResetAll: { value: false, enumerable: true }
		}
	) as TableOptions<DataTableFeatures, TData>;

	const table = createTable(tableOptions);

	// Auto-reset used to keep the page index valid; this keeps that invariant without resetting:
	// when the data shrinks below the current page, move to the last page that still exists.
	$effect(() => {
		const pageIndex = table.atoms.pagination.get().pageIndex;
		const last = lastPageIndex(table);
		if (last !== undefined && pageIndex > last) table.setPageIndex(last);
	});

	return table;
}

/** A column helper bound to the app feature set, so `meta` is typed. */
export function createDataTableColumnHelper<TData extends RowData>(): ColumnHelper<
	DataTableFeatures,
	TData
> {
	return createColumnHelper<DataTableFeatures, TData>();
}
