<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import { expect, userEvent, within } from 'storybook/test';
	import TooltipDemo from './Tooltip.demo.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/Tooltip',
		component: TooltipDemo,
		args: { content: 'Stok dihitung dari semua lokasi', side: 'top' },
		argTypes: {
			content: { control: 'text' },
			side: { control: 'select', options: ['top', 'right', 'bottom', 'left'] }
		}
	});

	async function focusTrigger(canvasElement: HTMLElement): Promise<void> {
		await userEvent.tab();
		const body = within(canvasElement.ownerDocument.body);
		await expect(await body.findByText('Stok dihitung dari semua lokasi')).toBeVisible();
	}
</script>

<Story name="Playground" />
<Story name="Terbuka" play={({ canvasElement }) => focusTrigger(canvasElement)} />
<Story
	name="Kanan"
	args={{ side: 'right' }}
	play={({ canvasElement }) => focusTrigger(canvasElement)}
/>
<Story
	name="Gelap"
	globals={{ theme: 'Gelap' }}
	play={({ canvasElement }) => focusTrigger(canvasElement)}
/>
