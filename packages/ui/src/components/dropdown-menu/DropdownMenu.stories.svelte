<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import { expect, fn, userEvent, within } from 'storybook/test';
	import DropdownMenuDemo from './DropdownMenu.demo.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/DropdownMenu',
		component: DropdownMenuDemo,
		args: { onSelect: fn(), disableEdit: false, open: false, align: 'end' },
		argTypes: {
			disableEdit: { control: 'boolean' },
			open: { control: 'boolean' },
			align: { control: 'select', options: ['start', 'center', 'end'] }
		}
	});

	async function openMenu(canvasElement: HTMLElement): Promise<void> {
		const body = within(canvasElement.ownerDocument.body);
		await userEvent.click(body.getByRole('button', { name: 'Aksi' }));
		await expect(await body.findByRole('menu')).toBeVisible();
	}
</script>

<Story name="Playground" />
<Story name="Terbuka" play={({ canvasElement }) => openMenu(canvasElement)} />
<Story
	name="Item disabled"
	args={{ disableEdit: true }}
	play={({ canvasElement }) => openMenu(canvasElement)}
/>
<Story
	name="Gelap"
	globals={{ theme: 'Gelap' }}
	play={({ canvasElement }) => openMenu(canvasElement)}
/>
