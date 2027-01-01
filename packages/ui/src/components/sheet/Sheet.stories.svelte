<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import { fn } from 'storybook/test';
	import SheetDemo from './Sheet.demo.svelte';
	import type { SheetProps } from './sheet.types';

	const { Story } = defineMeta({
		title: 'Komponen/Sheet',
		component: SheetDemo,
		render: template,
		args: {
			open: false,
			title: 'Filter Pesanan',
			description: 'Sesuaikan kriteria daftar pesanan pembelian.',
			side: 'right',
			size: 'md',
			closeDisabled: false,
			labels: { close: 'Tutup' },
			onOpenChange: fn()
		},
		argTypes: {
			open: { control: 'boolean' },
			title: { control: 'text' },
			description: { control: 'text' },
			side: { control: 'select', options: ['right', 'left'] },
			size: { control: 'select', options: ['sm', 'md', 'lg'] },
			closeDisabled: { control: 'boolean' },
			labels: { control: 'object' }
		}
	});
</script>

{#snippet template(args: Partial<SheetProps>)}
	<SheetDemo {...args} />
{/snippet}

<Story name="Playground" />
<Story name="KananSedang" args={{ open: true, side: 'right', size: 'md' }} />
<Story name="KiriKecil" args={{ open: true, side: 'left', size: 'sm' }} />
<Story name="Besar" args={{ open: true, side: 'right', size: 'lg' }} />
<Story name="TutupNonaktif" args={{ open: true, closeDisabled: true }} />
<Story name="Gelap" args={{ open: true }} globals={{ theme: 'Gelap' }} />
