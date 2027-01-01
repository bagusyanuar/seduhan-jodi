import type { RowData } from '@tanstack/svelte-table';
import type { Snippet } from 'svelte';
import type { HTMLAttributes, HTMLTableAttributes } from 'svelte/elements';
import type { DataTableColumn, DataTableInstance } from './data-table.features.svelte';

/** `class` goes to the scroll container (outer layout, for example a max height); the rest to `<table>`. */
export type DataTableProps<TData extends RowData> = Omit<HTMLTableAttributes, 'children'> & {
	table: DataTableInstance<TData>;
	/** Dims the body and sets `aria-busy` while a refetch runs; the rows stay readable. */
	isFetching?: boolean;
	labels?: { empty?: string };
	/** Keeps the header visible while the container scrolls. Default true. */
	stickyHeader?: boolean;
};

/**
 * The sorting part of a column that the header needs. Structural, so a column of any row and value
 * type fits without `renderComponent` having to infer a generic component.
 */
export type SortableColumn = Pick<
	DataTableColumn<RowData>,
	'getCanSort' | 'getIsSorted' | 'getToggleSortingHandler'
>;

export type DataTableColumnHeaderProps = {
	column: SortableColumn;
	title: string;
	class?: string;
};

export type DataTablePaginationLabels = {
	/** Navigation landmark name. Default "Navigasi halaman". */
	navigation?: string;
	previous?: string;
	next?: string;
	/** Accessible name of a page button. Default "Halaman 3". */
	page?: (page: number) => string;
	/** Visible status. Default "Halaman 2 dari 9", or "Halaman 2" while the total is unknown. */
	status?: (page: number, total: number | undefined) => string;
};

export type DataTablePaginationProps<TData extends RowData> = Omit<
	HTMLAttributes<HTMLElement>,
	'children'
> & {
	table: DataTableInstance<TData>;
	labels?: DataTablePaginationLabels;
};

export type DataTablePageSizeProps<TData extends RowData> = Omit<
	HTMLAttributes<HTMLDivElement>,
	'children'
> & {
	table: DataTableInstance<TData>;
	/** Default `[10, 20, 50, 100]`; 100 is the `per_page` limit of the API (`common.yaml`). */
	options?: number[];
	labels?: { label?: string };
};

export type DataTableViewProps<TData extends RowData> = Omit<
	HTMLAttributes<HTMLDivElement>,
	'children'
> & {
	table: DataTableInstance<TData>;
	isLoading?: boolean;
	isEmpty?: boolean;
	isFetching?: boolean;
	/** A message switches to the error state. */
	errorMessage?: string;
	onRetry?: () => void;
	empty: Snippet;
	labels?: { errorTitle?: string; retry?: string; loading?: string };
};
