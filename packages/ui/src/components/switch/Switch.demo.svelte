<script lang="ts">
	import FormField from '../form-field/FormField.svelte';
	import Switch from './Switch.svelte';

	let {
		checked = $bindable(false),
		withFormField = false,
		withLabel = true,
		disabled = false,
		required = false,
		hint,
		error
	}: {
		checked?: boolean;
		withFormField?: boolean;
		withLabel?: boolean;
		disabled?: boolean;
		required?: boolean;
		hint?: string;
		error?: string;
	} = $props();
</script>

{#if withFormField}
	<FormField label="Status PKP" for="pkp-switch" {required} {hint} {error}>
		<Switch bind:checked {disabled}>Pengusaha Kena Pajak</Switch>
	</FormField>
{:else if withLabel}
	<Switch bind:checked {disabled}>Barang aktif</Switch>
{:else}
	<Switch aria-label="Barang aktif" bind:checked {disabled} />
{/if}
<p data-testid="echo">{checked ? 'on' : 'off'}</p>
