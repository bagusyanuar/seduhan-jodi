<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import IconPackage from '~icons/lucide/package';
	import Button from '../button/Button.svelte';
	import EmptyState, { type EmptyStateProps } from './EmptyState.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/EmptyState',
		component: EmptyState,
		render: template,
		args: { title: 'Belum ada barang' },
		argTypes: { title: { control: 'text' } }
	});
</script>

{#snippet template(args: EmptyStateProps)}
	<EmptyState class="w-96" {...args}>
		{#snippet icon()}<IconPackage class="size-5" aria-hidden="true" />{/snippet}
		{#snippet description()}Tambahkan barang pertama untuk mulai mencatat stok.{/snippet}
		{#snippet action()}<Button variant="primary">Tambah barang</Button>{/snippet}
	</EmptyState>
{/snippet}

<Story name="Playground" />
<Story name="Tanpa aksi">
	{#snippet template(args: EmptyStateProps)}
		<EmptyState class="w-96" {...args} title="Tidak ada hasil">
			{#snippet description()}Coba kata kunci lain.{/snippet}
		</EmptyState>
	{/snippet}
</Story>
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
