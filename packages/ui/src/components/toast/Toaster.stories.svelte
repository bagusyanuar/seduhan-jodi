<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import { expect, userEvent, within } from 'storybook/test';
	import ToasterDemo from './Toaster.demo.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/Toast',
		component: ToasterDemo,
		args: { labels: { region: 'Notifikasi', close: 'Tutup' } },
		argTypes: { labels: { control: 'object' } }
	});
</script>

<Story name="Playground" />
<Story
	name="Semua tone"
	play={async ({ canvasElement }) => {
		const canvas = within(canvasElement.ownerDocument.body);
		for (const name of ['Sukses', 'Info', 'Error']) {
			await userEvent.click(canvas.getByRole('button', { name }));
		}
		await expect(canvas.getByRole('alert')).toHaveTextContent('Barang gagal disimpan');
	}}
/>
<Story
	name="Gelap"
	globals={{ theme: 'Gelap' }}
	play={async ({ canvasElement }) => {
		const canvas = within(canvasElement.ownerDocument.body);
		for (const name of ['Sukses', 'Error']) {
			await userEvent.click(canvas.getByRole('button', { name }));
		}
		await expect(canvas.getByRole('alert')).toBeVisible();
	}}
/>
