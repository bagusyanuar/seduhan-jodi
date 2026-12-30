<script lang="ts">
	import { FormField } from '../form-field';
	import Select from './Select.svelte';
	import type { SelectProps } from './select.types';

	/** Harness for the test and the stories; `fieldError` wraps the select in a FormField. */
	let {
		value = $bindable(''),
		items = [
			{ value: 'kg', label: 'Kilogram' },
			{ value: 'pcs', label: 'Pieces' },
			{ value: 'box', label: 'Box', disabled: true },
			{ value: 'l', label: 'Liter' }
		],
		fieldError,
		...props
	}: Partial<SelectProps> & { fieldError?: string } = $props();
</script>

{#if fieldError !== undefined}
	<FormField label="Satuan" for="unit" required error={fieldError || undefined}>
		<Select bind:value {items} {...props} />
	</FormField>
{:else}
	<Select bind:value {items} aria-label="Satuan" {...props} />
{/if}
<p data-testid="echo">{value === '' ? 'kosong' : value}</p>
