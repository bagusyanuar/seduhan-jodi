<script lang="ts">
	import { Button } from '../button';
	import ConfirmDialog from './ConfirmDialog.svelte';
	import type { ConfirmDialogProps } from './confirm-dialog.types';

	/** Harness for the test and the stories. */
	let {
		open = $bindable(false),
		title = 'Hapus barang?',
		consequence = 'Barang "Kopi Arabika 1 kg" dihapus dan tidak bisa dipakai di dokumen baru.',
		confirmLabel = 'Hapus',
		onConfirm = () => {},
		...props
	}: Partial<ConfirmDialogProps> = $props();
</script>

<Button onclick={() => (open = true)}>Hapus barang</Button>
<ConfirmDialog bind:open {title} {consequence} {confirmLabel} {onConfirm} {...props} />
<p data-testid="state">{open ? 'terbuka' : 'tertutup'}</p>
