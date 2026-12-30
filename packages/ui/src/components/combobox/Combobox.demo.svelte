<script lang="ts">
	import Combobox from './Combobox.svelte';
	import type { ComboboxProps } from './combobox.types';

	/** Harness for the test and the stories. */
	let {
		value = $bindable(''),
		inputValue = $bindable(''),
		items = [
			{ value: 'sup-1', label: 'CV Kopi Nusantara' },
			{ value: 'sup-2', label: 'PT Gula Manis' },
			{ value: 'sup-3', label: 'UD Susu Segar' },
			{ value: 'sup-4', label: 'CV Kemasan Jaya', disabled: true }
		],
		...props
	}: Partial<ComboboxProps> = $props();
</script>

<Combobox
	bind:value
	bind:inputValue
	{items}
	aria-label="Supplier"
	placeholder="Cari supplier"
	{...props}
/>
<p data-testid="echo">{value === '' ? 'kosong' : value}</p>
<p data-testid="query">{inputValue}</p>
