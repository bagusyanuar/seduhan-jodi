<script lang="ts">
	import Label from './Label.svelte';
	import type { LabelProps } from './label.types';

	let {
		text = 'Nama barang',
		inFieldset = false,
		...props
	}: Omit<LabelProps, 'children'> & { text?: string; inFieldset?: boolean } = $props();
</script>

{#if inFieldset}
	<fieldset>
		<Label {...props}>{text}</Label>
	</fieldset>
{:else}
	<Label {...props}>{text}</Label>
{/if}
