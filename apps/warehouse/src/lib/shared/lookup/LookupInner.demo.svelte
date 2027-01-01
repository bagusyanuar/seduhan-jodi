<script lang="ts">
	import { Combobox, type SelectItem } from '@seduhan/ui';
	import type { PaginatedResult, Result } from '@seduhan/web-core';
	import { createLookup } from './create-lookup.svelte';

	export type LookupRow = { id: string; code: string; name: string };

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

	const lookup = createLookup<LookupRow>({
		queryKey: () => ['locations', 'lookup'],
		fetchPage: (params) => fetchPage(params),
		toItem: (row) => ({ value: row.id, label: `${row.code} - ${row.name}` }),
		selected: () => selected,
		perPage: (() => perPage)(),
		debounceMs: (() => debounceMs)()
	});
</script>

<Combobox
	bind:value
	bind:inputValue={lookup.search}
	serverSearch
	items={lookup.items}
	isLoading={lookup.isLoading}
	hasMore={lookup.hasMore}
	isLoadingMore={lookup.isLoadingMore}
	errorMessage={lookup.errorMessage}
	onLoadMore={lookup.loadMore}
	onRetry={lookup.retry}
	onOpenChange={lookup.setOpen}
	aria-label="Lokasi"
	placeholder="Cari lokasi"
/>
<p data-testid="selected-value">{value || 'kosong'}</p>
