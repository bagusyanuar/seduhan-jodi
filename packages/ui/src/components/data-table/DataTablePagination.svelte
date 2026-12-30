<script module lang="ts">
	export type { DataTablePaginationLabels, DataTablePaginationProps } from './data-table.types';
</script>

<script lang="ts" generics="TData extends RowData">
	import type { RowData } from '@tanstack/svelte-table';
	import IconChevronLeft from '~icons/lucide/chevron-left';
	import IconChevronRight from '~icons/lucide/chevron-right';
	import { cn } from '../../utils/cn';
	import { Button } from '../button';
	import { buildPageRange } from './data-table.pagination';
	import type { DataTablePaginationProps } from './data-table.types';

	let { table, labels, class: className, ...rest }: DataTablePaginationProps<TData> = $props();

	const pageIndex = $derived(table.atoms.pagination.get().pageIndex);
	const current = $derived(pageIndex + 1);
	/** `undefined` while a manual table has no row count yet. */
	const total = $derived.by(() => {
		const count = table.getPageCount();
		return Number.isFinite(count) && count >= 0 ? Math.max(count, 1) : undefined;
	});
	const pages = $derived(total === undefined ? [] : buildPageRange(current, total));

	const pageLabel = $derived(labels?.page ?? ((page: number) => `Halaman ${page}`));
	const statusText = $derived(
		labels?.status?.(current, total) ??
			(total === undefined ? `Halaman ${current}` : `Halaman ${current} dari ${total}`)
	);
</script>

<nav
	{...rest}
	aria-label={labels?.navigation ?? 'Navigasi halaman'}
	class={cn('gap-loose flex flex-wrap items-center justify-between', className)}
>
	<p class="text-ink-muted text-sm tabular-nums">{statusText}</p>
	<div class="flex items-center gap-1">
		<Button
			variant="ghost"
			size="sm"
			class="px-tight"
			aria-label={labels?.previous ?? 'Halaman sebelumnya'}
			disabled={!table.getCanPreviousPage()}
			onclick={() => table.previousPage()}
		>
			<IconChevronLeft class="size-4" aria-hidden="true" />
		</Button>
		{#each pages as item, index (item === 'ellipsis' ? `ellipsis-${index}` : item)}
			{#if item === 'ellipsis'}
				<span class="text-ink-subtle min-w-8 text-center text-sm" aria-hidden="true">…</span>
			{:else}
				<Button
					variant={item === current ? 'secondary' : 'ghost'}
					size="sm"
					class="px-tight min-w-8 tabular-nums"
					aria-label={pageLabel(item)}
					aria-current={item === current ? 'page' : undefined}
					onclick={() => table.setPageIndex(item - 1)}
				>
					{item}
				</Button>
			{/if}
		{/each}
		<Button
			variant="ghost"
			size="sm"
			class="px-tight"
			aria-label={labels?.next ?? 'Halaman berikutnya'}
			disabled={!table.getCanNextPage()}
			onclick={() => table.nextPage()}
		>
			<IconChevronRight class="size-4" aria-hidden="true" />
		</Button>
	</div>
</nav>
