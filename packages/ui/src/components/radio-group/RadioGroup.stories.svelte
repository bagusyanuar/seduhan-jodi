<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import RadioGroup from './RadioGroup.svelte';
	import type { RadioGroupItem, RadioGroupProps } from './radio-group.types';

	const items: RadioGroupItem[] = [
		{ value: 'tunai', label: 'Tunai', description: 'Dibayar langsung saat serah terima' },
		{ value: 'tempo', label: 'Tempo', description: 'Jatuh tempo sesuai kesepakatan' },
		{ value: 'transfer', label: 'Transfer bank', disabled: true }
	];

	const { Story } = defineMeta({
		title: 'Komponen/RadioGroup',
		component: RadioGroup,
		render: template,
		args: {
			value: 'tunai',
			items,
			orientation: 'vertical',
			invalid: false,
			disabled: false
		},
		argTypes: {
			orientation: { control: 'select', options: ['vertical', 'horizontal'] },
			invalid: { control: 'boolean' },
			disabled: { control: 'boolean' }
		}
	});
</script>

{#snippet template(args: RadioGroupProps)}
	<RadioGroup aria-label="Metode pembayaran" {...args} />
{/snippet}

<Story name="Playground" />
<Story name="Kosong" args={{ value: '' }} />
<Story name="Horizontal" args={{ orientation: 'horizontal' }} />
<Story name="Invalid" args={{ invalid: true }} />
<Story name="Disabled" args={{ disabled: true }} />
<Story name="Gelap" args={{ invalid: false }} globals={{ theme: 'Gelap' }} />
