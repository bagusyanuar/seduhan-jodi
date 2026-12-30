<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import { fn } from 'storybook/test';
	import ConfirmDialogDemo from './ConfirmDialog.demo.svelte';
	import type { ConfirmDialogProps } from './confirm-dialog.types';

	const { Story } = defineMeta({
		title: 'Komponen/ConfirmDialog',
		component: ConfirmDialogDemo,
		render: template,
		args: {
			open: false,
			title: 'Hapus barang?',
			consequence: 'Barang "Kopi Arabika 1 kg" dihapus dan tidak bisa dipakai di dokumen baru.',
			confirmLabel: 'Hapus',
			tone: 'default',
			isLoading: false,
			labels: { cancel: 'Batal', close: 'Tutup' },
			onConfirm: fn()
		},
		argTypes: {
			open: { control: 'boolean' },
			title: { control: 'text' },
			consequence: { control: 'text' },
			confirmLabel: { control: 'text' },
			tone: { control: 'select', options: ['default', 'danger'] },
			isLoading: { control: 'boolean' },
			labels: { control: 'object' }
		}
	});
</script>

{#snippet template(args: Partial<ConfirmDialogProps>)}
	<ConfirmDialogDemo {...args} />
{/snippet}

<Story name="Playground" />
<Story name="Terbuka" args={{ open: true }} />
<Story name="Danger" args={{ open: true, tone: 'danger' }} />
<Story name="Loading" args={{ open: true, tone: 'danger', isLoading: true }} />
<Story name="Gelap" args={{ open: true, tone: 'danger' }} globals={{ theme: 'Gelap' }} />
