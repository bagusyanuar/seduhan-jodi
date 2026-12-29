<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import Checkbox from './Checkbox.svelte';
	import type { CheckboxProps } from './checkbox.types';

	const { Story } = defineMeta({
		title: 'Komponen/Checkbox',
		component: Checkbox,
		render: template,
		args: {
			checked: false,
			indeterminate: false,
			disabled: false,
			required: false,
			name: 'active'
		},
		argTypes: {
			checked: { control: 'boolean' },
			indeterminate: { control: 'boolean' },
			disabled: { control: 'boolean' },
			required: { control: 'boolean' },
			name: { control: 'text' }
		}
	});
</script>

{#snippet template(args: CheckboxProps)}
	<Checkbox {...args}>Barang aktif</Checkbox>
{/snippet}

<Story name="Playground" />
<Story name="Checked" args={{ checked: true }} />
<Story name="Indeterminate" args={{ indeterminate: true }} />
<Story name="Disabled" args={{ disabled: true, checked: true }} />
<Story name="Gelap" args={{ checked: true }} globals={{ theme: 'Gelap' }} />
