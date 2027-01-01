<script lang="ts">
	import Dialog from '../dialog/Dialog.svelte';
	import FormField from '../form-field/FormField.svelte';
	import SearchField from './SearchField.svelte';

	let {
		value = $bindable(''),
		debounceMs = 300,
		disabled = false,
		readonly = false,
		withFormField = false,
		required = false,
		hint,
		error,
		inDialog = false,
		dialogOpen = $bindable(true),
		onDebouncedChange
	}: {
		value?: string;
		debounceMs?: number;
		disabled?: boolean;
		readonly?: boolean;
		withFormField?: boolean;
		required?: boolean;
		hint?: string;
		error?: string;
		inDialog?: boolean;
		dialogOpen?: boolean;
		onDebouncedChange?: (value: string) => void;
	} = $props();
</script>

{#if inDialog}
	<Dialog bind:open={dialogOpen} title="Cari item">
		<SearchField bind:value {debounceMs} {disabled} {readonly} {onDebouncedChange} />
	</Dialog>
	<p data-testid="dialog-state">{dialogOpen ? 'open' : 'closed'}</p>
{:else if withFormField}
	<FormField label="Nama pelanggan" for="cust" {required} {hint} {error}>
		<SearchField bind:value {debounceMs} {disabled} {readonly} {onDebouncedChange} />
	</FormField>
{:else}
	<SearchField bind:value {debounceMs} {disabled} {readonly} {onDebouncedChange} />
{/if}
<p data-testid="echo">{value}</p>
