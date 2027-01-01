<script lang="ts">
	import FormField from '../form-field/FormField.svelte';
	import QuantityField from './QuantityField.svelte';
	import type { QuantityFieldProps } from './quantity-field.types';
	import type { QuantityRejectReason } from './quantity-input';

	let {
		value = $bindable<string>(''),
		withFormField = false,
		...props
	}: QuantityFieldProps & { withFormField?: boolean } = $props();

	let lastReject = $state('');

	function handleReject(reason: QuantityRejectReason) {
		lastReject = reason;
	}
</script>

{#if withFormField}
	<FormField label="Jumlah" for="qty" hint="Berat bersih" error="Wajib diisi" required>
		<QuantityField bind:value onReject={handleReject} {...props} />
	</FormField>
{:else}
	<QuantityField bind:value aria-label="Jumlah" onReject={handleReject} {...props} />
{/if}

<p data-testid="echo">{value}</p>
<p data-testid="reject">{lastReject}</p>
<button type="button" onclick={() => (value = '1500.25')}>Set1500</button>
