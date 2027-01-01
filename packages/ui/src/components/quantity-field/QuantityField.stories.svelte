<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import QuantityField from './QuantityField.svelte';
	import type { QuantityFieldProps } from './quantity-field.types';

	const { Story } = defineMeta({
		title: 'Komponen/QuantityField',
		component: QuantityField,
		render: template,
		args: {
			placeholder: '0',
			value: '1250.5',
			id: 'item-qty',
			name: 'qty',
			maxFractionDigits: 4,
			allowNegative: false,
			invalid: false,
			disabled: false,
			readonly: false
		},
		argTypes: {
			value: { control: 'text' },
			unit: { control: 'text' },
			maxFractionDigits: { control: { type: 'number', min: 0, max: 4 } },
			allowNegative: { control: 'boolean' },
			align: { control: 'select', options: ['left', 'right'] },
			invalid: { control: 'boolean' },
			disabled: { control: 'boolean' },
			readonly: { control: 'boolean' }
		}
	});
</script>

{#snippet template(args: QuantityFieldProps)}
	<QuantityField aria-label="Jumlah" class="w-72" {...args} />
{/snippet}

<Story name="Playground" />
<Story name="Kosong" args={{ value: '' }} />
<Story name="Dengan satuan" args={{ unit: 'kg' }} />
<Story name="Bilangan bulat" args={{ value: '12000', maxFractionDigits: 0, unit: 'pcs' }} />
<Story name="Pecahan tersimpan" args={{ value: '2.5', maxFractionDigits: 0, unit: 'pcs' }} />
<Story name="Invalid" args={{ invalid: true, unit: 'kg' }} />
<Story name="Disabled" args={{ disabled: true, unit: 'kg' }} />
<Story name="Readonly" args={{ readonly: true, unit: 'kg' }} />
<Story name="Boleh minus" args={{ allowNegative: true, value: '-12.5', unit: 'kg' }} />
<Story name="Gelap" args={{ invalid: true, unit: 'kg' }} globals={{ theme: 'Gelap' }} />
