<script lang="ts">
	import { Button } from '../button';
	import { FormField } from '../form-field';
	import DatePicker from './DatePicker.svelte';
	import type { DatePickerProps } from './date-picker.types';

	let {
		value = $bindable(''),
		fieldError,
		fieldHint,
		showResetControls = true,
		...props
	}: Partial<DatePickerProps> & {
		fieldError?: string;
		fieldHint?: string;
		showResetControls?: boolean;
	} = $props();
</script>

{#if fieldError !== undefined || fieldHint !== undefined}
	<FormField
		label="Tanggal PO"
		for="po-date"
		required={props.required}
		hint={fieldHint}
		error={fieldError || undefined}
	>
		<DatePicker bind:value {...props} />
	</FormField>
{:else}
	<DatePicker bind:value aria-label="Tanggal PO" {...props} />
{/if}

{#if showResetControls}
	<div class="gap-cozy mt-4 flex">
		<Button size="sm" onclick={() => (value = '2026-12-15')}>Isi 15 Des 2026</Button>
		<Button size="sm" onclick={() => (value = '')}>Kosongkan</Button>
	</div>
	<p data-testid="echo">{value === '' ? 'kosong' : value}</p>
{/if}
