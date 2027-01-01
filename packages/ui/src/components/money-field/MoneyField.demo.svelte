<script lang="ts">
	import FormField from '../form-field/FormField.svelte';
	import MoneyField from './MoneyField.svelte';
	import type { MoneyFieldProps } from './money-field.types';
	import type { MoneyRejectReason } from './money-input';

	let {
		value = $bindable<number | null>(null),
		withFormField = false,
		...props
	}: MoneyFieldProps & { withFormField?: boolean } = $props();

	let lastReject = $state('');

	function handleReject(reason: MoneyRejectReason) {
		lastReject = reason;
	}
</script>

{#if withFormField}
	<FormField label="Harga" for="price" hint="Dalam rupiah" error="Wajib diisi" required>
		<MoneyField bind:value onReject={handleReject} {...props} />
	</FormField>
{:else}
	<MoneyField bind:value aria-label="Harga" onReject={handleReject} {...props} />
{/if}

<p data-testid="echo">{value === null ? 'null' : String(value)}</p>
<p data-testid="reject">{lastReject}</p>
<button type="button" onclick={() => (value = 50000)}>Set50k</button>
