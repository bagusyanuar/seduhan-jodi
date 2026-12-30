<script lang="ts">
	import { Button } from '../button';
	import { FormField } from '../form-field';
	import { TextField } from '../text-field';
	import Dialog from './Dialog.svelte';
	import type { DialogProps } from './dialog.types';

	/** Harness for the test and the stories: a trigger, a field inside, and a footer. */
	let { open = $bindable(false), title = 'Ubah gudang', ...props }: Partial<DialogProps> = $props();
</script>

<Button onclick={() => (open = true)}>Buka dialog</Button>
<Dialog bind:open {title} {...props}>
	<FormField label="Nama gudang" for="warehouse-name">
		<TextField value="Gudang Utama" />
	</FormField>
	{#snippet footer()}
		<Button onclick={() => (open = false)}>Batal</Button>
		<Button variant="primary" onclick={() => (open = false)}>Simpan</Button>
	{/snippet}
</Dialog>
<p data-testid="state">{open ? 'terbuka' : 'tertutup'}</p>
