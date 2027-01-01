<script lang="ts">
	import Dialog from '../dialog/Dialog.svelte';
	import SearchField from './SearchField.svelte';

	let {
		value = $bindable(''),
		debounceMs = 300,
		disabled = false,
		inDialog = false,
		dialogOpen = $bindable(true),
		onDebouncedChange
	}: {
		value?: string;
		debounceMs?: number;
		disabled?: boolean;
		inDialog?: boolean;
		dialogOpen?: boolean;
		onDebouncedChange?: (value: string) => void;
	} = $props();
</script>

{#if inDialog}
	<Dialog bind:open={dialogOpen} title="Cari item">
		<SearchField bind:value {debounceMs} {disabled} {onDebouncedChange} />
	</Dialog>
	<p data-testid="dialog-state">{dialogOpen ? 'open' : 'closed'}</p>
{:else}
	<SearchField bind:value {debounceMs} {disabled} {onDebouncedChange} />
{/if}
<p data-testid="echo">{value}</p>
