<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import { fn } from 'storybook/test';
	import TabsDemo from './Tabs.demo.svelte';
	import type { TabsProps } from './tabs.types';

	const { Story } = defineMeta({
		title: 'Komponen/Tabs',
		component: TabsDemo,
		render: template,
		args: {
			value: 'ringkasan',
			labels: { list: 'Bagian dokumen' },
			onValueChange: fn()
		},
		argTypes: {
			value: { control: 'text' },
			labels: { control: 'object' }
		}
	});
</script>

{#snippet template(args: Partial<TabsProps>)}
	<TabsDemo {...args} />
{/snippet}

<Story name="Playground" />
<Story
	name="DenganJumlahDanNonaktif"
	args={{
		value: 'penerimaan',
		items: [
			{ value: 'ringkasan', label: 'Ringkasan' },
			{ value: 'penerimaan', label: 'Penerimaan', count: 4 },
			{ value: 'arsip', label: 'Arsip', disabled: true },
			{ value: 'riwayat', label: 'Riwayat', count: 18 }
		]
	}}
/>
<Story
	name="BanyakTabDiWadahSempit"
	args={{
		value: 'riwayat',
		class: 'w-80',
		items: [
			{ value: 'ringkasan', label: 'Ringkasan Dokumen' },
			{ value: 'penerimaan', label: 'Penerimaan Barang', count: 4 },
			{ value: 'faktur', label: 'Faktur Pembelian' },
			{ value: 'retur', label: 'Retur Pemasok' },
			{ value: 'pembayaran', label: 'Pembayaran' },
			{ value: 'pengiriman', label: 'Pengiriman' },
			{ value: 'lampiran', label: 'Lampiran', count: 2 },
			{ value: 'riwayat', label: 'Riwayat Aktivitas' }
		]
	}}
/>
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
