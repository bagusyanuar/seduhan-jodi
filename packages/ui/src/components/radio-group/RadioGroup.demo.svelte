<script lang="ts">
	import FormField from '../form-field/FormField.svelte';
	import RadioGroup from './RadioGroup.svelte';
	import type { RadioGroupItem } from './radio-group.types';

	const defaultItems: RadioGroupItem[] = [
		{ value: 'tunai', label: 'Tunai', description: 'Dibayar langsung' },
		{ value: 'tempo', label: 'Tempo', description: 'Sesuai jatuh tempo' },
		{ value: 'transfer', label: 'Transfer bank' }
	];

	let {
		value = $bindable('tunai'),
		items = defaultItems,
		withFormField = false,
		required = false,
		hint,
		error
	}: {
		value?: string;
		items?: RadioGroupItem[];
		withFormField?: boolean;
		required?: boolean;
		hint?: string;
		error?: string;
	} = $props();
</script>

{#if withFormField}
	<FormField label="Metode bayar" for="payment-method" {required} {hint} {error}>
		<RadioGroup bind:value {items} />
	</FormField>
{:else}
	<RadioGroup aria-label="Metode bayar" bind:value {items} />
{/if}
<p data-testid="echo">{value}</p>
