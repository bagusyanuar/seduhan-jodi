<script lang="ts">
	import TextField from './TextField.svelte';
	import type { TextFieldProps } from './text-field.types';

	let {
		value = $bindable(''),
		withAdornments = false,
		...props
	}: TextFieldProps & { withAdornments?: boolean } = $props();
</script>

{#if withAdornments}
	<TextField bind:value aria-label="Harga" {...props}>
		{#snippet prefix()}Rp{/snippet}
		{#snippet suffix()}/pcs{/snippet}
	</TextField>
{:else}
	<TextField bind:value aria-label="Nama" {...props} />
{/if}
<p data-testid="echo">{value}</p>
<button type="button" onclick={() => (value = 'Diubah')}>Ubah</button>
