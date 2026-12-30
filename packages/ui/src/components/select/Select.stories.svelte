<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import { fn } from 'storybook/test';
	import SelectDemo from './Select.demo.svelte';
	import type { SelectProps } from './select.types';

	const { Story } = defineMeta({
		title: 'Komponen/Select',
		component: SelectDemo,
		render: template,
		args: {
			value: '',
			placeholder: 'Pilih satuan',
			invalid: false,
			disabled: false,
			required: false,
			name: 'unit',
			labels: { placeholder: 'Pilih' },
			onValueChange: fn()
		},
		argTypes: {
			value: { control: 'select', options: ['', 'kg', 'pcs', 'box', 'l'] },
			placeholder: { control: 'text' },
			invalid: { control: 'boolean' },
			disabled: { control: 'boolean' },
			required: { control: 'boolean' },
			name: { control: 'text' },
			labels: { control: 'object' }
		}
	});
</script>

{#snippet template(args: Partial<SelectProps> & { fieldError?: string })}
	<div class="w-64"><SelectDemo {...args} /></div>
{/snippet}

<Story name="Playground" />
<Story name="Terpilih" args={{ value: 'kg' }} />
<Story name="Disabled" args={{ value: 'kg', disabled: true }} />
<Story name="Invalid" args={{ invalid: true }} />
<Story name="Di FormField" args={{ fieldError: 'Satuan wajib dipilih' }} />
<Story name="Gelap" args={{ value: 'kg' }} globals={{ theme: 'Gelap' }} />
