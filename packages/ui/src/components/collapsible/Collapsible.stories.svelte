<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import { fn } from 'storybook/test';
	import CollapsibleDemo from './Collapsible.demo.svelte';
	import type { CollapsibleProps } from './collapsible.types';

	const { Story } = defineMeta({
		title: 'Komponen/Collapsible',
		component: CollapsibleDemo,
		render: template,
		args: {
			open: false,
			title: 'Informasi tambahan',
			description: 'Nomor referensi eksternal dan catatan pengiriman.',
			disabled: false,
			onOpenChange: fn()
		},
		argTypes: {
			open: { control: 'boolean' },
			title: { control: 'text' },
			description: { control: 'text' },
			disabled: { control: 'boolean' }
		}
	});
</script>

{#snippet template(args: Partial<CollapsibleProps>)}
	<CollapsibleDemo {...args} />
{/snippet}

<Story name="Playground" />
<Story name="Terbuka" args={{ open: true }} />
<Story name="Tertutup" args={{ open: false }} />
<Story name="Nonaktif" args={{ disabled: true }} />
<Story name="Gelap" args={{ open: true }} globals={{ theme: 'Gelap' }} />
