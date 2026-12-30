<script lang="ts">
	import { onDestroy } from 'svelte';
	import { Button } from '../button';
	import { toast } from '../toast/toast.svelte';
	import Toaster from '../toast/Toaster.svelte';
	import Dialog from './Dialog.svelte';

	/** Harness for the test: an open dialog with the app's Toaster next to it. */
	let { open = $bindable(true) }: { open?: boolean } = $props();
	onDestroy(() => toast.clear());
</script>

<Dialog bind:open title="Ubah gudang">
	<Button onclick={() => toast.error('Gudang gagal disimpan')}>Simpan</Button>
</Dialog>
<Toaster />
<p data-testid="state">{open ? 'terbuka' : 'tertutup'}</p>
