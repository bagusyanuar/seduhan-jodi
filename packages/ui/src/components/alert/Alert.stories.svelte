<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import Button from '../button/Button.svelte';
	import Alert from './Alert.svelte';
	import type { AlertProps } from './alert.types';

	const { Story } = defineMeta({
		title: 'Komponen/Alert',
		component: Alert,
		render: template,
		args: {
			tone: 'info',
			title: 'Informasi',
			live: false
		},
		argTypes: {
			tone: { control: 'select', options: ['info', 'success', 'warning', 'danger'] },
			title: { control: 'text' },
			live: { control: 'boolean' }
		}
	});
</script>

{#snippet template(args: AlertProps)}
	<Alert class="max-w-lg" {...args}>
		Data masih menggunakan mode mock untuk pratinjau.
	</Alert>
{/snippet}

<Story name="Playground" />
<Story name="Sukses" args={{ tone: 'success', title: 'Tersimpan' }}>
	{#snippet template(args: AlertProps)}
		<Alert class="max-w-lg" {...args}>Perubahan berhasil disimpan.</Alert>
	{/snippet}
</Story>
<Story name="Peringatan" args={{ tone: 'warning', title: 'Perhatian', live: true }}>
	{#snippet template(args: AlertProps)}
		<Alert class="max-w-lg" {...args}>Stok hampir mencapai batas minimum.</Alert>
	{/snippet}
</Story>
<Story name="Bahaya" args={{ tone: 'danger', title: 'Gagal menyimpan', live: true }}>
	{#snippet template(args: AlertProps)}
		<Alert class="max-w-lg" {...args}>Periksa kembali data yang Anda masukkan.</Alert>
	{/snippet}
</Story>
<Story name="Dengan aksi dan tutup">
	{#snippet template()}
		<Alert
			tone="warning"
			title="Sesi hampir habis"
			class="max-w-lg"
			onDismiss={() => {}}
		>
			Simpan perubahan Anda sebelum keluar.
			{#snippet action()}
				<Button variant="secondary" size="sm">Muat ulang</Button>
			{/snippet}
		</Alert>
	{/snippet}
</Story>
<Story name="Gelap" args={{ tone: 'danger', title: 'Gagal' }} globals={{ theme: 'Gelap' }} />
