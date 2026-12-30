<script lang="ts">
	import { onDestroy } from 'svelte';
	import { Button } from '../button';
	import { toast } from './toast.svelte';
	import Toaster from './Toaster.svelte';

	/** Harness for the test and the stories. */
	let { labels }: { labels?: { region?: string; close?: string } } = $props();
	onDestroy(() => toast.clear());
</script>

<div class="gap-cozy flex flex-wrap">
	<Button onclick={() => toast.success('Barang tersimpan')}>Sukses</Button>
	<Button onclick={() => toast.info('Data sedang disinkronkan')}>Info</Button>
	<Button onclick={() => toast.error('Barang gagal disimpan')}>Error</Button>
</div>
<Toaster {labels} />
