<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import Switch from './Switch.svelte';
	import type { SwitchProps } from './switch.types';

	const { Story } = defineMeta({
		title: 'Komponen/Switch',
		component: Switch,
		render: template,
		args: {
			checked: false,
			disabled: false
		},
		argTypes: {
			checked: { control: 'boolean' },
			disabled: { control: 'boolean' }
		}
	});
</script>

{#snippet template(args: SwitchProps)}
	<Switch {...args}>Aktifkan barang</Switch>
{/snippet}

<Story name="Playground" />
<Story name="Aktif" args={{ checked: true }} />
<Story name="Disabled" args={{ disabled: true }} />
<Story name="Disabled aktif" args={{ disabled: true, checked: true }} />
<Story name="Tanpa label">
	{#snippet template(args: SwitchProps)}
		<Switch aria-label="Status aktif" {...args} />
	{/snippet}
</Story>
<Story name="Gelap" args={{ checked: false }} globals={{ theme: 'Gelap' }} />
<Story name="Gelap aktif" args={{ checked: true }} globals={{ theme: 'Gelap' }} />
