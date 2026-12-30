<script module lang="ts">
	export type { DataTableProps } from './data-table.types';
</script>

<script lang="ts" generics="TData extends RowData">
	import { FlexRender, type RowData } from '@tanstack/svelte-table';
	import { cn } from '../../utils/cn';
	import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../table';
	import type { DataTableHeader } from './data-table.features.svelte';
	import type { DataTableProps } from './data-table.types';

	/**
	 * Renders a table instance from `createDataTable`. Presentation only: the caller owns the
	 * instance and every state slice (`tanstack-svelte` skill section 1).
	 */
	let {
		table,
		isFetching = false,
		labels,
		stickyHeader = true,
		class: className,
		...rest
	}: DataTableProps<TData> = $props();

	const headerGroups = $derived(table.getHeaderGroups());
	const rows = $derived(table.getRowModel().rows);
	const columnCount = $derived(table.getVisibleLeafColumns().length);

	function ariaSort(
		header: DataTableHeader<TData>
	): 'ascending' | 'descending' | 'none' | undefined {
		if (header.isPlaceholder || !header.column.getCanSort()) return undefined;
		const sorted = header.column.getIsSorted();
		return sorted === 'asc' ? 'ascending' : sorted === 'desc' ? 'descending' : 'none';
	}
</script>

<Table {...rest} class={className} aria-busy={isFetching || undefined}>
	<TableHeader sticky={stickyHeader}>
		{#each headerGroups as group (group.id)}
			<TableRow>
				{#each group.headers as header (header.id)}
					<TableHead
						colspan={header.colSpan > 1 ? header.colSpan : undefined}
						align={header.column.columnDef.meta?.align}
						numeric={header.column.columnDef.meta?.numeric}
						aria-sort={ariaSort(header)}
					>
						{#if !header.isPlaceholder}
							<FlexRender {header} />
						{/if}
					</TableHead>
				{/each}
			</TableRow>
		{/each}
	</TableHeader>
	<!-- Only the rows dim while refetching: they may be stale, the header is not. -->
	<TableBody class={cn('transition-opacity', isFetching && 'opacity-60')}>
		{#each rows as row (row.id)}
			<TableRow
				data-selected={row.getIsSelected() || undefined}
				class="hover:bg-surface-subtle data-selected:bg-brand-surface"
			>
				{#each row.getVisibleCells() as cell (cell.id)}
					<TableCell
						align={cell.column.columnDef.meta?.align}
						numeric={cell.column.columnDef.meta?.numeric}
					>
						<FlexRender {cell} />
					</TableCell>
				{/each}
			</TableRow>
		{:else}
			<TableRow>
				<TableCell colspan={columnCount || 1} class="text-ink-muted h-24 text-center">
					{labels?.empty ?? 'Tidak ada data'}
				</TableCell>
			</TableRow>
		{/each}
	</TableBody>
</Table>
