<script module lang="ts">
	export type { DataTableColumnHeaderProps } from './data-table.types';
</script>

<script lang="ts">
	import IconArrowDown from '~icons/lucide/arrow-down';
	import IconArrowUp from '~icons/lucide/arrow-up';
	import IconArrowUpDown from '~icons/lucide/arrow-up-down';
	import { cn } from '../../utils/cn';
	import { INSET_FOCUS_RING } from '../../utils/interactive';
	import type { DataTableColumnHeaderProps } from './data-table.types';

	/** Sort toggle for a column head. `DataTable` sets `aria-sort` on the surrounding `<th>`. */
	let { column, title, class: className }: DataTableColumnHeaderProps = $props();

	const sorted = $derived(column.getIsSorted());
</script>

{#if column.getCanSort()}
	<button
		type="button"
		class={cn(
			'gap-tight -mx-tight px-tight hover:text-ink inline-flex h-8 cursor-pointer items-center rounded-md font-medium transition-colors',
			INSET_FOCUS_RING,
			sorted && 'text-ink',
			className
		)}
		onclick={column.getToggleSortingHandler()}
	>
		<span>{title}</span>
		{#if sorted === 'asc'}
			<IconArrowUp class="size-3.5 shrink-0" aria-hidden="true" />
		{:else if sorted === 'desc'}
			<IconArrowDown class="size-3.5 shrink-0" aria-hidden="true" />
		{:else}
			<IconArrowUpDown class="text-ink-subtle size-3.5 shrink-0" aria-hidden="true" />
		{/if}
	</button>
{:else}
	<span class={className}>{title}</span>
{/if}
