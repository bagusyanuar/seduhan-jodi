<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import MoneyField from './MoneyField.svelte';
	import type { MoneyFieldProps } from './money-field.types';

	const { Story } = defineMeta({
		title: 'Komponen/MoneyField',
		component: MoneyField,
		render: template,
		args: {
			placeholder: '0',
			value: 1250000,
			id: 'item-price',
			name: 'price',
			showCurrency: true,
			allowNegative: false,
			invalid: false,
			disabled: false,
			readonly: false
		},
		argTypes: {
			value: { control: 'number' },
			showCurrency: { control: 'boolean' },
			allowNegative: { control: 'boolean' },
			align: { control: 'select', options: ['left', 'right'] },
			invalid: { control: 'boolean' },
			disabled: { control: 'boolean' },
			readonly: { control: 'boolean' }
		}
	});
</script>

{#snippet template(args: MoneyFieldProps)}
	<MoneyField aria-label="Harga" class="w-72" {...args} />
{/snippet}

<Story name="Playground" />
<Story name="Kosong" args={{ value: null }} />
<Story name="Invalid" args={{ invalid: true }} />
<Story name="Disabled" args={{ disabled: true }} />
<Story name="Readonly" args={{ readonly: true }} />
<Story name="Tanpa simbol mata uang" args={{ showCurrency: false }} />
<Story name="Boleh minus" args={{ allowNegative: true, value: -50000 }} />
<Story name="Gelap" args={{ invalid: true }} globals={{ theme: 'Gelap' }} />
