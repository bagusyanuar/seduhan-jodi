<script lang="ts" generics="TData extends RowData">
	import type { RowData } from '@tanstack/svelte-table';
	import { cn } from '../../utils/cn';
	import { Button } from '../button';
	import { EmptyState } from '../empty-state';
	import { Skeleton } from '../skeleton';
	import DataTable from './DataTable.svelte';
	import DataTablePageSize from './DataTablePageSize.svelte';
	import DataTablePagination from './DataTablePagination.svelte';
	import type { DataTableViewProps } from './data-table.types';

	let {
		table,
		isLoading = false,
		isEmpty = false,
		isFetching = false,
		errorMessage,
		onRetry,
		empty,
		labels,
		class: className,
		...rest
	}: DataTableViewProps<TData> = $props();

	const errorTitle = $derived(labels?.errorTitle ?? 'Gagal memuat data');
	const retryLabel = $derived(labels?.retry ?? 'Coba lagi');
	const loadingLabel = $derived(labels?.loading ?? 'Memuat data');
</script>

{#snippet retryAction()}
	<Button variant="primary" isLoading={isFetching} onclick={onRetry}>{retryLabel}</Button>
{/snippet}

<div class={cn('gap-loose flex flex-col', className)} {...rest}>
	{#if errorMessage !== undefined}
		<EmptyState title={errorTitle} action={onRetry ? retryAction : undefined}>
			{#snippet description()}
				<p>{errorMessage}</p>
			{/snippet}
		</EmptyState>
	{:else if isLoading}
		<div class="gap-tight flex flex-col" role="status" aria-busy="true" aria-label={loadingLabel}>
			{#each Array.from({ length: 6 }, (_, idx) => idx) as idx (idx)}
				<Skeleton class="h-10 w-full" />
			{/each}
		</div>
	{:else if isEmpty}
		{@render empty()}
	{:else}
		<DataTable {table} {isFetching} />
		<footer class="gap-cozy flex flex-col items-center justify-between sm:flex-row">
			<DataTablePageSize {table} />
			<DataTablePagination {table} />
		</footer>
	{/if}
</div>
