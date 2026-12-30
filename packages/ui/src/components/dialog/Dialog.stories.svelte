<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import { fn } from 'storybook/test';
	import DialogDemo from './Dialog.demo.svelte';
	import type { DialogProps } from './dialog.types';

	const { Story } = defineMeta({
		title: 'Komponen/Dialog',
		component: DialogDemo,
		render: template,
		args: {
			open: false,
			title: 'Ubah gudang',
			description: 'Nama gudang tampil di semua dokumen.',
			size: 'md',
			closeDisabled: false,
			labels: { close: 'Tutup' },
			onOpenChange: fn()
		},
		argTypes: {
			open: { control: 'boolean' },
			title: { control: 'text' },
			description: { control: 'text' },
			size: { control: 'select', options: ['sm', 'md', 'lg'] },
			closeDisabled: { control: 'boolean' },
			labels: { control: 'object' }
		}
	});
</script>

{#snippet template(args: Partial<DialogProps>)}
	<DialogDemo {...args} />
{/snippet}

<Story name="Playground" />
<Story name="Terbuka" args={{ open: true }} />
<Story name="Kecil" args={{ open: true, size: 'sm' }} />
<Story name="Besar" args={{ open: true, size: 'lg' }} />
<Story name="Gelap" args={{ open: true }} globals={{ theme: 'Gelap' }} />
