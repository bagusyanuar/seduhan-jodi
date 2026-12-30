<script module lang="ts">
	export type { DataTablePageSizeProps } from './data-table.types';
</script>

<script lang="ts" generics="TData extends RowData">
	import type { RowData } from '@tanstack/svelte-table';
	import { cn } from '../../utils/cn';
	import { Select } from '../select';
	import type { DataTablePageSizeProps } from './data-table.types';

	let {
		table,
		options = [10, 20, 50, 100],
		labels,
		class: className,
		...rest
	}: DataTablePageSizeProps<TData> = $props();

	const id = $props.id();
	const pageSize = $derived(table.atoms.pagination.get().pageSize);
	const items = $derived(options.map((size) => ({ value: String(size), label: String(size) })));

	/** Back to the first page through the caller's updater; the table keeps no state of its own. */
	function changePageSize(value: string): void {
		const size = Number(value);
		if (!Number.isInteger(size) || size <= 0) return;
		table.setPagination((old) => ({ ...old, pageIndex: 0, pageSize: size }));
	}
</script>

<div {...rest} class={cn('gap-cozy flex items-center', className)}>
	<label for={id} class="text-ink-muted text-sm whitespace-nowrap">
		{labels?.label ?? 'Baris per halaman'}
	</label>
	<!-- A function binding: the shown value always comes from the table, never from Select's own copy. -->
	<Select {id} class="w-20" bind:value={() => String(pageSize), changePageSize} {items} />
</div>
