<script lang="ts">
	import { Button } from '../button';
	import { FormField } from '../form-field';
	import DateRangePicker from './DateRangePicker.svelte';
	import type { DateRangePickerProps } from './date-range-picker.types';

	let {
		start = $bindable(''),
		end = $bindable(''),
		fieldError,
		fieldHint,
		showResetControls = true,
		...props
	}: Partial<DateRangePickerProps> & {
		fieldError?: string;
		fieldHint?: string;
		showResetControls?: boolean;
	} = $props();
</script>

{#if fieldError !== undefined || fieldHint !== undefined}
	<FormField
		label="Periode Laporan"
		for="report-range"
		required={props.required}
		hint={fieldHint}
		error={fieldError || undefined}
	>
		<DateRangePicker bind:start bind:end {...props} />
	</FormField>
{:else}
	<DateRangePicker bind:start bind:end aria-label="Periode Laporan" {...props} />
{/if}

{#if showResetControls}
	<div class="gap-cozy mt-4 flex">
		<Button
			size="sm"
			onclick={() => {
				start = '2026-12-01';
				end = '2026-12-15';
			}}
		>
			Isi Desember
		</Button>
		<Button
			size="sm"
			onclick={() => {
				start = '';
				end = '';
			}}
		>
			Kosongkan
		</Button>
	</div>
	<p data-testid="echo-start">{start === '' ? 'kosong' : start}</p>
	<p data-testid="echo-end">{end === '' ? 'kosong' : end}</p>
{/if}
