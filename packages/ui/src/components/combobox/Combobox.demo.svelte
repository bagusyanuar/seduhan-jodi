<script lang="ts">
	import { Button } from '../button';
	import { FormField } from '../form-field';
	import Combobox from './Combobox.svelte';
	import type { ComboboxProps } from './combobox.types';

	/**
	 * Harness for the test and the stories. `fieldError` wraps the combobox in a FormField;
	 * the buttons change `value` from outside, like a form reset.
	 */
	let {
		value = $bindable(''),
		inputValue = $bindable(''),
		items = [
			{ value: 'sup-1', label: 'CV Kopi Nusantara' },
			{ value: 'sup-2', label: 'PT Gula Manis' },
			{ value: 'sup-3', label: 'UD Susu Segar' },
			{ value: 'sup-4', label: 'CV Kemasan Jaya', disabled: true }
		],
		fieldError,
		...props
	}: Partial<ComboboxProps> & { fieldError?: string } = $props();
</script>

{#if fieldError !== undefined}
	<FormField label="Supplier" for="supplier" required error={fieldError || undefined}>
		<Combobox bind:value bind:inputValue {items} placeholder="Cari supplier" {...props} />
	</FormField>
{:else}
	<Combobox
		bind:value
		bind:inputValue
		{items}
		aria-label="Supplier"
		placeholder="Cari supplier"
		{...props}
	/>
{/if}
<div class="gap-cozy mt-4 flex">
	<Button size="sm" onclick={() => (value = 'sup-2')}>Isi PT Gula Manis</Button>
	<Button size="sm" onclick={() => (value = '')}>Kosongkan</Button>
</div>
<p data-testid="echo">{value === '' ? 'kosong' : value}</p>
<p data-testid="query">{inputValue}</p>
