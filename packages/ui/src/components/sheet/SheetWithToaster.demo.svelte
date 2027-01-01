<script lang="ts">
	import { onDestroy } from 'svelte';
	import { Button } from '../button';
	import { toast } from '../toast/toast.svelte';
	import Toaster from '../toast/Toaster.svelte';
	import Sheet from './Sheet.svelte';

	let { open = $bindable(true) }: { open?: boolean } = $props();
	onDestroy(() => toast.clear());
</script>

<Sheet bind:open title="Filter Pesanan">
	<Button onclick={() => toast.error('Gagal menerapkan filter')}>Terapkan</Button>
</Sheet>
<Toaster />
<p data-testid="state">{open ? 'terbuka' : 'tertutup'}</p>
