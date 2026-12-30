<script module lang="ts">
	export interface DemoItem {
		id: string;
		code: string;
		name: string;
		category: string;
		stock: number;
	}

	const NAMES = [
		'Gula pasir',
		'Kopi arabika',
		'Susu UHT',
		'Teh hijau',
		'Sirup karamel',
		'Cup 12 oz'
	];
	const CATEGORIES = ['Bahan baku', 'Minuman', 'Kemasan'];

	/** Deterministic rows so tests and stories see the same table. */
	export function seedItems(count: number): DemoItem[] {
		return Array.from({ length: count }, (_, i) => {
			const n = i + 1;
			return {
				id: `item-${n}`,
				code: `BRG-${String(n).padStart(3, '0')}`,
				name: `${NAMES[i % NAMES.length]} ${n}`,
				category: CATEGORIES[i % CATEGORIES.length] ?? 'Lainnya',
				stock: (n * 37) % 500
			};
		});
	}
</script>

<script lang="ts">
	import { Button } from '../button';
	import {
		createDataTable,
		createDataTableColumnHelper,
		renderComponent,
		type PaginationState,
		type SortingState
	} from './index';
	import DataTable from './DataTable.svelte';
	import DataTableColumnHeader from './DataTableColumnHeader.svelte';
	import DataTablePageSize from './DataTablePageSize.svelte';
	import DataTablePagination from './DataTablePagination.svelte';

	/**
	 * Harness for the tests and the stories (svelte-testing.md section 4). The caller owns sorting
	 * and pagination, as a feature page does. `manual` makes it behave like a server page: the
	 * harness sorts and slices the rows itself and passes `rowCount`.
	 */
	let {
		totalRows = 23,
		pageSize = 10,
		manual = false,
		isFetching = false,
		stickyHeader = true,
		emptyLabel,
		frozenPagination = false,
		unknownRowCount = false,
		initialPageIndex = 0
	}: {
		totalRows?: number;
		pageSize?: number;
		manual?: boolean;
		isFetching?: boolean;
		stickyHeader?: boolean;
		emptyLabel?: string;
		/** Ignores pagination updates, to prove the table keeps no pagination state of its own. */
		frozenPagination?: boolean;
		/** With `manual`, leaves `rowCount` undefined, as while the first fetch runs. */
		unknownRowCount?: boolean;
		/** Starting page, as when a page opens from a URL. */
		initialPageIndex?: number;
	} = $props();

	let override = $state<DemoItem[] | null>(null);
	const items = $derived(override ?? seedItems(totalRows));

	let sorting = $state<SortingState>([]);
	// svelte-ignore state_referenced_locally
	let pagination = $state<PaginationState>({ pageIndex: initialPageIndex, pageSize });

	function compare(a: DemoItem, b: DemoItem): number {
		for (const sort of sorting) {
			const key = sort.id as keyof DemoItem;
			const order = a[key] < b[key] ? -1 : a[key] > b[key] ? 1 : 0;
			if (order !== 0) return sort.desc ? -order : order;
		}
		return 0;
	}

	/** What a server would return for the current page in manual mode. */
	const pageRows = $derived.by(() => {
		if (!manual) return items;
		const start = pagination.pageIndex * pagination.pageSize;
		return [...items].sort(compare).slice(start, start + pagination.pageSize);
	});

	const columnHelper = createDataTableColumnHelper<DemoItem>();
	const columns = columnHelper.columns([
		columnHelper.accessor('code', {
			header: ({ header }) =>
				renderComponent(DataTableColumnHeader, { column: header.column, title: 'Kode' })
		}),
		columnHelper.accessor('name', {
			header: ({ header }) =>
				renderComponent(DataTableColumnHeader, { column: header.column, title: 'Nama' })
		}),
		columnHelper.accessor('category', { header: 'Kategori', enableSorting: false }),
		columnHelper.accessor('stock', {
			meta: { numeric: true },
			header: ({ header }) =>
				renderComponent(DataTableColumnHeader, { column: header.column, title: 'Stok' }),
			cell: ({ getValue }) => getValue().toLocaleString('id-ID')
		})
	]);

	const table = createDataTable<DemoItem>({
		columns,
		get data() {
			return pageRows;
		},
		get rowCount() {
			return manual && !unknownRowCount ? items.length : undefined;
		},
		get manualPagination() {
			return manual;
		},
		get manualSorting() {
			return manual;
		},
		getRowId: (row) => row.id,
		state: {
			get sorting() {
				return sorting;
			},
			get pagination() {
				return pagination;
			}
		},
		onSortingChange: (updater) => {
			sorting = typeof updater === 'function' ? updater(sorting) : updater;
		},
		onPaginationChange: (updater) => {
			if (frozenPagination) return;
			pagination = typeof updater === 'function' ? updater(pagination) : updater;
		}
	});
</script>

<div class="gap-loose flex flex-col">
	<DataTable {table} {isFetching} {stickyHeader} labels={{ empty: emptyLabel }} class="max-h-96" />
	<div class="gap-loose flex flex-wrap items-center justify-between">
		<DataTablePageSize {table} />
		<DataTablePagination {table} />
	</div>
	<div class="gap-cozy flex">
		<Button size="sm" onclick={() => (override = [...items])}>Perbarui data</Button>
		<Button size="sm" onclick={() => (override = items.slice(0, 3))}>Kurangi data</Button>
	</div>
	<p data-testid="state" class="text-ink-muted text-sm">
		halaman {pagination.pageIndex}, ukuran {pagination.pageSize}, urutan {sorting
			.map((sort) => `${sort.id}:${sort.desc ? 'desc' : 'asc'}`)
			.join(',') || '-'}
	</p>
</div>
