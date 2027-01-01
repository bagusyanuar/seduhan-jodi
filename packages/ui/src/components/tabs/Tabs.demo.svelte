<script lang="ts">
	import Tabs from './Tabs.svelte';
	import type { TabsItem, TabsProps } from './tabs.types';

	const DEFAULT_ITEMS: TabsItem[] = [
		{ value: 'ringkasan', label: 'Ringkasan' },
		{ value: 'penerimaan', label: 'Penerimaan', count: 3 },
		{ value: 'arsip', label: 'Arsip', disabled: true },
		{ value: 'riwayat', label: 'Riwayat', count: 12 }
	];

	let {
		value = $bindable('ringkasan'),
		items = DEFAULT_ITEMS,
		labels = { list: 'Bagian dokumen' },
		rejectChange = false,
		onValueChange,
		...props
	}: Partial<TabsProps> & { rejectChange?: boolean } = $props();

	function handleValueChange(next: string): void {
		onValueChange?.(next);
		if (rejectChange) {
			value = 'ringkasan';
		}
	}
</script>

<Tabs bind:value {items} {labels} onValueChange={handleValueChange} {...props}>
	{#snippet children(active)}
		<div class="text-ink text-sm" data-testid="tab-panel-content">
			Konten untuk tab: {active}
		</div>
	{/snippet}
</Tabs>
