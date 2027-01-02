<script lang="ts">
	import type { SelectItem } from '@seduhan/ui';
	import type { PaginatedResult, Result } from '@seduhan/web-core';
	import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
	import LookupInner, { type LookupRow } from './LookupInner.demo.svelte';

	let {
		value = $bindable(''),
		fetchPage,
		selected,
		perPage = 2,
		debounceMs = 50
	}: {
		value?: string;
		fetchPage: (params: {
			search: string;
			page: number;
			perPage: number;
		}) => Promise<Result<PaginatedResult<LookupRow>>>;
		selected?: SelectItem;
		perPage?: number;
		debounceMs?: number;
	} = $props();

	const queryClient = new QueryClient({
		defaultOptions: {
			queries: { retry: false }
		}
	});
</script>

<QueryClientProvider client={queryClient}>
	<button type="button" onclick={() => void queryClient.invalidateQueries()}>Invalidate</button>
	<LookupInner bind:value {fetchPage} {selected} {perPage} {debounceMs} />
</QueryClientProvider>
