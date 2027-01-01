<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import { fn } from 'storybook/test';
	import DatePickerDemo from './DatePicker.demo.svelte';
	import type { DatePickerProps } from './date-picker.types';

	const { Story } = defineMeta({
		title: 'Komponen/DatePicker',
		component: DatePickerDemo,
		render: template,
		args: {
			value: '',
			min: '',
			max: '',
			required: false,
			invalid: false,
			disabled: false,
			readonly: false,
			name: 'po_date',
			showResetControls: false,
			onValueChange: fn()
		},
		argTypes: {
			value: { control: 'text' },
			min: { control: 'text' },
			max: { control: 'text' },
			required: { control: 'boolean' },
			invalid: { control: 'boolean' },
			disabled: { control: 'boolean' },
			readonly: { control: 'boolean' },
			name: { control: 'text' }
		}
	});
</script>

{#snippet template(args: Partial<DatePickerProps> & { showResetControls?: boolean })}
	<div class="w-72"><DatePickerDemo {...args} /></div>
{/snippet}

<Story name="Playground" />
<Story name="Kosong" args={{ value: '' }} />
<Story name="Terisi" args={{ value: '2026-12-30' }} />
<Story name="Invalid" args={{ value: '2026-12-30', invalid: true }} />
<Story name="Disabled" args={{ value: '2026-12-30', disabled: true }} />
<Story name="Readonly" args={{ value: '2026-12-30', readonly: true }} />
<Story
	name="Dengan min dan max"
	args={{ value: '2026-12-15', min: '2026-12-05', max: '2026-12-25' }}
/>
<Story name="Gelap" args={{ value: '2026-12-30' }} globals={{ theme: 'Gelap' }} />
