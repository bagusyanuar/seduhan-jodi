<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import { fn } from 'storybook/test';
	import DateRangePickerDemo from './DateRangePicker.demo.svelte';
	import type { DateRangePickerProps } from './date-range-picker.types';

	const samplePresets = [
		{ label: '7 hari terakhir', start: '2026-12-24', end: '2026-12-30' },
		{ label: 'Bulan ini', start: '2026-12-01', end: '2026-12-31' },
		{ label: 'Bulan lalu', start: '2026-11-01', end: '2026-11-30' }
	];

	const { Story } = defineMeta({
		title: 'Komponen/DateRangePicker',
		component: DateRangePickerDemo,
		render: template,
		args: {
			start: '',
			end: '',
			min: '',
			max: '',
			required: false,
			invalid: false,
			disabled: false,
			readonly: false,
			startName: 'date_from',
			endName: 'date_to',
			showResetControls: false,
			onValueChange: fn()
		},
		argTypes: {
			start: { control: 'text' },
			end: { control: 'text' },
			min: { control: 'text' },
			max: { control: 'text' },
			required: { control: 'boolean' },
			invalid: { control: 'boolean' },
			disabled: { control: 'boolean' },
			readonly: { control: 'boolean' }
		}
	});
</script>

{#snippet template(args: Partial<DateRangePickerProps> & { showResetControls?: boolean })}
	<div class="w-96"><DateRangePickerDemo {...args} /></div>
{/snippet}

<Story name="Playground" />
<Story name="Kosong" args={{ start: '', end: '' }} />
<Story name="Terisi" args={{ start: '2026-12-10', end: '2026-12-20' }} />
<Story
	name="Dengan preset"
	args={{ start: '2026-12-10', end: '2026-12-20', presets: samplePresets }}
/>
<Story name="Invalid" args={{ start: '2026-12-20', end: '2026-12-10', invalid: true }} />
<Story name="Disabled" args={{ start: '2026-12-10', end: '2026-12-20', disabled: true }} />
<Story name="Readonly" args={{ start: '2026-12-10', end: '2026-12-20', readonly: true }} />
<Story
	name="Gelap"
	args={{ start: '2026-12-10', end: '2026-12-20', presets: samplePresets }}
	globals={{ theme: 'Gelap' }}
/>
