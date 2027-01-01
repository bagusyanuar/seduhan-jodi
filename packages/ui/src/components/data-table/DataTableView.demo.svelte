<script lang="ts">
	import { EmptyState } from '../empty-state';
	import { seedItems, type DemoItem } from './data-table.demo';
	import DataTableColumnHeader from './DataTableColumnHeader.svelte';
	import DataTableView from './DataTableView.svelte';
	import {
		createDataTable,
		createDataTableColumnHelper,
		renderComponent,
		type DataTableViewProps,
		type PaginationState,
		type SortingState
	} from './index';

	let {
		totalRows = 23,
		isLoading = false,
		isEmpty,
		isFetching = false,
		errorMessage,
		onRetry,
		labels,
		emptyTitle = 'Belum ada data',
		emptyDescription = 'Data belum tersedia.'
	}: {
		totalRows?: number;
		isLoading?: boolean;
		isEmpty?: boolean;
		isFetching?: boolean;
		errorMessage?: string;
		onRetry?: () => void;
		labels?: DataTableViewProps<DemoItem>['labels'];
		emptyTitle?: string;
		emptyDescription?: string;
	} = $props();

	const items = $derived(seedItems(totalRows));
	const effectiveEmpty = $derived(isEmpty ?? items.length === 0);

	let sorting = $state<SortingState>([]);
	let pagination = $state<PaginationState>({ pageIndex: 0, pageSize: 10 });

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
			return items;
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
			pagination = typeof updater === 'function' ? updater(pagination) : updater;
		}
	});
</script>

<DataTableView
	{table}
	{isLoading}
	isEmpty={effectiveEmpty}
	{isFetching}
	{errorMessage}
	{onRetry}
	{labels}
>
	{#snippet empty()}
		<EmptyState title={emptyTitle}>
			{#snippet description()}
				<p>{emptyDescription}</p>
			{/snippet}
		</EmptyState>
	{/snippet}
</DataTableView>
