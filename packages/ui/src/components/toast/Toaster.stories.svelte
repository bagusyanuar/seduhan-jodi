<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import { expect, userEvent, within } from 'storybook/test';
	import ToasterDemo from './Toaster.demo.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/Toast',
		component: ToasterDemo,
		args: { labels: { region: 'Notifikasi', close: 'Tutup' }, position: 'bottom-right', max: 3 },
		argTypes: {
			labels: { control: 'object' },
			position: {
				control: 'select',
				options: [
					'top-left',
					'top-center',
					'top-right',
					'bottom-left',
					'bottom-center',
					'bottom-right'
				]
			},
			max: { control: 'number' }
		}
	});
</script>

<Story name="Playground" />
<Story
	name="Semua tone"
	play={async ({ canvasElement }) => {
		const canvas = within(canvasElement.ownerDocument.body);
		for (const name of ['Sukses', 'Info', 'Peringatan', 'Error']) {
			await userEvent.click(canvas.getByRole('button', { name }));
		}
		await expect(
			canvas.getAllByRole('alert').some((el) => el.textContent?.includes('Barang gagal disimpan'))
		).toBe(true);
	}}
/>
<Story
	name="Deskripsi dan aksi"
	play={async ({ canvasElement }) => {
		const canvas = within(canvasElement.ownerDocument.body);
		await userEvent.click(canvas.getByRole('button', { name: 'Dengan aksi' }));
		await expect(canvas.getByText('Gudang utama kini mencatat 24 dus.')).toBeVisible();
	}}
/>
<Story
	name="Posisi top-center"
	args={{ position: 'top-center' }}
	play={async ({ canvasElement }) => {
		const canvas = within(canvasElement.ownerDocument.body);
		await userEvent.click(canvas.getByRole('button', { name: 'Sukses' }));
		await expect(canvas.getByRole('status')).toBeVisible();
	}}
/>
<Story
	name="Gelap"
	globals={{ theme: 'Gelap' }}
	args={{ position: 'top-center' }}
	play={async ({ canvasElement }) => {
		const canvas = within(canvasElement.ownerDocument.body);
		for (const name of ['Sukses', 'Peringatan', 'Error']) {
			await userEvent.click(canvas.getByRole('button', { name }));
		}
		await expect(canvas.getAllByRole('alert').length).toBeGreaterThanOrEqual(2);
	}}
/>
