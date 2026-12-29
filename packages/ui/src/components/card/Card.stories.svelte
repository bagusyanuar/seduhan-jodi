<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import Button from '../button/Button.svelte';
	import Card, { type CardProps } from './Card.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/Card',
		component: Card,
		render: template,
		args: { padding: 'surface' },
		argTypes: { padding: { control: 'select', options: ['surface', 'compact', 'none'] } }
	});
</script>

{#snippet template(args: CardProps)}
	<Card class="w-96" {...args}>
		{#snippet header()}<p class="text-base font-medium">Ringkasan stok</p>{/snippet}
		<p class="text-ink-muted text-sm">128 barang di gudang utama.</p>
		{#snippet footer()}
			<div class="flex justify-end"><Button size="sm">Lihat semua</Button></div>
		{/snippet}
	</Card>
{/snippet}

<Story name="Playground" />
<Story name="Compact" args={{ padding: 'compact' }} />
<Story name="Tanpa header">
	{#snippet template(args: CardProps)}
		<Card class="w-96" {...args}><p class="text-sm">Isi kartu saja.</p></Card>
	{/snippet}
</Story>
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
