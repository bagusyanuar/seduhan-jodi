<script lang="ts">
	import { onDestroy } from 'svelte';
	import { Button } from '../button';
	import { toast } from './toast.svelte';
	import type { ToasterPosition } from './toast.variants';
	import Toaster from './Toaster.svelte';

	/** Harness for the test and the stories. */
	let {
		labels,
		position,
		max
	}: {
		labels?: { region?: string; close?: string };
		position?: ToasterPosition;
		max?: number;
	} = $props();
	onDestroy(() => toast.clear());
</script>

<div class="gap-cozy flex flex-wrap">
	<Button onclick={() => toast.success('Barang tersimpan')}>Sukses</Button>
	<Button onclick={() => toast.info('Data sedang disinkronkan')}>Info</Button>
	<Button onclick={() => toast.warning('Stok menipis')}>Peringatan</Button>
	<Button onclick={() => toast.error('Barang gagal disimpan')}>Error</Button>
	<Button
		onclick={() =>
			toast.success('Stok diperbarui', {
				description: 'Gudang utama kini mencatat 24 dus.',
				action: { label: 'Lihat', onClick: () => {} }
			})}
	>
		Dengan aksi
	</Button>
	<Button
		onclick={() =>
			toast.warning('Koneksi terputus', {
				description: 'Perubahan belum terkirim ke server.',
				persistent: true
			})}
	>
		Persisten
	</Button>
</div>
<Toaster {labels} {position} {max} />
