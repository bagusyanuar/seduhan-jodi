<script module lang="ts">
	export type {
		DateRangePickerLabels,
		DateRangePickerProps,
		DateRangePreset
	} from './date-range-picker.types';
</script>

<script lang="ts">
	import type { DateValue } from '@internationalized/date';
	import {
		DatePicker as DatePickerPrimitive,
		DateRangePicker as DateRangePickerPrimitive,
		type DateRange
	} from 'bits-ui';
	import IconCalendar from '~icons/lucide/calendar';
	import IconX from '~icons/lucide/x';
	import { cn } from '../../utils/cn';
	import { FLOATING_SURFACE } from '../../utils/floating';
	import {
		INSET_FOCUS_RING,
		SEGMENT_FIELD_FOCUS_RING,
		SEGMENT_FIELD_INVALID
	} from '../../utils/interactive';
	import { getFormFieldContext, joinIds } from '../form-field/form-field.context';
	import DateCalendar from '../date-picker/DateCalendar.svelte';
	import { fromDateValue, toCalendarDate } from '../date-picker/date-value';
	import type { DateRangePickerProps, DateRangePreset } from './date-range-picker.types';

	let {
		start = $bindable(''),
		end = $bindable(''),
		startName,
		endName,
		min,
		max,
		maxDays,
		isDateUnavailable,
		presets,
		id,
		required = false,
		invalid,
		disabled = false,
		readonly = false,
		onValueChange,
		labels,
		class: className,
		'aria-labelledby': ariaLabelledBy,
		'aria-describedby': ariaDescribedBy,
		...rest
	}: DateRangePickerProps = $props();

	let open = $state(false);
	let anchor = $state<HTMLDivElement | null>(null);

	const field = getFormFieldContext();
	const isInvalid = $derived(invalid ?? field?.invalid ?? false);
	const isRequired = $derived(required || (field?.required ?? false));
	const labelledBy = $derived(ariaLabelledBy ?? field?.labelId);
	const describedBy = $derived(joinIds(ariaDescribedBy, field?.describedBy));

	const startDate = $derived(toCalendarDate(start));
	const endDate = $derived(toCalendarDate(end));
	const rangeValue = $derived<DateRange>({ start: startDate, end: endDate });
	const minDate = $derived(min ? toCalendarDate(min) : undefined);
	const maxDate = $derived(max ? toCalendarDate(max) : undefined);

	const hasOutOfRangeValue = $derived.by(() => {
		const dates = [
			{ raw: start, parsed: startDate },
			{ raw: end, parsed: endDate }
		];
		for (const item of dates) {
			if (!item.parsed) continue;
			if (minDate && item.parsed.compare(minDate) < 0) return true;
			if (maxDate && item.parsed.compare(maxDate) > 0) return true;
			if (isDateUnavailable && isDateUnavailable(item.raw)) return true;
		}
		if (startDate && endDate && endDate.compare(startDate) < 0) return true;
		return false;
	});
	const hasError = $derived(isInvalid || hasOutOfRangeValue);

	const canClear = $derived(
		(start !== '' || end !== '') && !isRequired && !disabled && !readonly
	);
	const triggerLabel = $derived(labels?.trigger ?? 'Buka kalender');
	const clearLabel = $derived(labels?.clear ?? 'Hapus tanggal');
	const previousMonthLabel = $derived(labels?.previousMonth ?? 'Bulan sebelumnya');
	const nextMonthLabel = $derived(labels?.nextMonth ?? 'Bulan berikutnya');
	const startLabel = $derived(labels?.start ?? 'Tanggal mulai');
	const endLabel = $derived(labels?.end ?? 'Tanggal akhir');

	function handleStartValueChange(next: DateValue | undefined): void {
		const nextStart = fromDateValue(next);
		if (nextStart !== start) {
			start = nextStart;
			onValueChange?.({ start: nextStart, end });
		}
	}

	function handleEndValueChange(next: DateValue | undefined): void {
		const nextEnd = fromDateValue(next);
		if (nextEnd !== end) {
			end = nextEnd;
			onValueChange?.({ start, end: nextEnd });
		}
	}

	function handleValueChange(next: DateRange | undefined): void {
		const nextStart = fromDateValue(next?.start);
		const nextEnd = fromDateValue(next?.end);
		if (nextStart !== start || nextEnd !== end) {
			start = nextStart;
			end = nextEnd;
			onValueChange?.({ start: nextStart, end: nextEnd });
		}
	}

	function handleClear(): void {
		if (!canClear) return;
		open = false;
		if (start !== '' || end !== '') {
			start = '';
			end = '';
			onValueChange?.({ start: '', end: '' });
		}
		const firstSegment = anchor?.querySelector<HTMLElement>(
			'[data-segment]:not([data-segment="literal"])'
		);
		firstSegment?.focus();
	}

	function selectPreset(preset: DateRangePreset): void {
		start = preset.start;
		end = preset.end;
		open = false;
		onValueChange?.({ start: preset.start, end: preset.end });
	}
</script>

<DateRangePickerPrimitive.Root
	value={rangeValue}
	onValueChange={handleValueChange}
	onStartValueChange={handleStartValueChange}
	onEndValueChange={handleEndValueChange}
	bind:open
	minValue={minDate}
	maxValue={maxDate}
	{maxDays}
	isDateUnavailable={isDateUnavailable ? (d) => isDateUnavailable(fromDateValue(d)) : undefined}
	{disabled}
	{readonly}
	required={isRequired}
	locale="id-ID"
	weekStartsOn={1}
	weekdayFormat="short"
	fixedWeeks={true}
	numberOfMonths={2}
	closeOnRangeSelect={true}
	granularity="day"
>
	<div
		bind:this={anchor}
		id={id ?? field?.id}
		role={labelledBy ? 'group' : undefined}
		aria-labelledby={labelledBy}
		{...rest}
		class={cn(
			'gap-tight bg-surface pl-control-x text-ink flex h-9 items-center rounded-md border pr-1 text-sm transition-colors',
			SEGMENT_FIELD_FOCUS_RING,
			hasError ? SEGMENT_FIELD_INVALID : 'border-line',
			!disabled && !hasError && 'hover:border-line-strong',
			disabled && 'cursor-not-allowed opacity-50',
			className
		)}
	>
		<DateRangePickerPrimitive.Input
			type="start"
			name={startName}
			aria-label={startLabel}
			aria-describedby={describedBy}
			aria-invalid={hasError || undefined}
			class="flex items-center outline-none"
		>
			{#snippet children({ segments })}
				{#each segments as { part, value: segValue }, index (index)}
					{#if part === 'literal'}
						<span class="text-ink-subtle px-0.5 select-none" aria-hidden="true">{segValue}</span>
					{:else}
						<DateRangePickerPrimitive.Segment
							{part}
							class="data-placeholder:text-ink-subtle focus:bg-brand-solid focus:text-brand-fg rounded-sm px-0.5 tabular-nums outline-none aria-[disabled=true]:cursor-not-allowed"
						>
							{segValue}
						</DateRangePickerPrimitive.Segment>
					{/if}
				{/each}
			{/snippet}
		</DateRangePickerPrimitive.Input>

		<span class="text-ink-subtle select-none" aria-hidden="true">–</span>

		<DateRangePickerPrimitive.Input
			type="end"
			name={endName}
			aria-label={endLabel}
			aria-describedby={describedBy}
			aria-invalid={hasError || undefined}
			class="flex min-w-0 flex-1 items-center outline-none"
		>
			{#snippet children({ segments })}
				{#each segments as { part, value: segValue }, index (index)}
					{#if part === 'literal'}
						<span class="text-ink-subtle px-0.5 select-none" aria-hidden="true">{segValue}</span>
					{:else}
						<DateRangePickerPrimitive.Segment
							{part}
							class="data-placeholder:text-ink-subtle focus:bg-brand-solid focus:text-brand-fg rounded-sm px-0.5 tabular-nums outline-none aria-[disabled=true]:cursor-not-allowed"
						>
							{segValue}
						</DateRangePickerPrimitive.Segment>
					{/if}
				{/each}
			{/snippet}
		</DateRangePickerPrimitive.Input>

		{#if canClear}
			<button
				type="button"
				aria-label={clearLabel}
				onclick={handleClear}
				class={cn(
					'text-ink-muted hover:text-ink inline-flex size-7 shrink-0 cursor-pointer items-center justify-center rounded-md transition-colors',
					INSET_FOCUS_RING
				)}
			>
				<IconX class="size-3.5" aria-hidden="true" />
			</button>
		{/if}

		<DateRangePickerPrimitive.Trigger
			aria-label={triggerLabel}
			disabled={disabled || readonly}
			class={cn(
				'text-ink-muted not-disabled:hover:text-ink inline-flex size-7 shrink-0 cursor-pointer items-center justify-center rounded-md transition-colors disabled:cursor-not-allowed disabled:opacity-50',
				INSET_FOCUS_RING
			)}
		>
			<IconCalendar class="size-4" aria-hidden="true" />
		</DateRangePickerPrimitive.Trigger>
	</div>

	<DatePickerPrimitive.Portal>
		<DateRangePickerPrimitive.Content
			customAnchor={anchor}
			sideOffset={4}
			align="start"
			class={cn(FLOATING_SURFACE, 'p-compact z-50 outline-none')}
		>
			<div class="gap-loose flex flex-col sm:flex-row">
				{#if presets && presets.length > 0}
					<div
						class="border-line flex flex-row flex-wrap gap-1 border-b pb-2 sm:w-40 sm:flex-col sm:border-r sm:border-b-0 sm:pr-3 sm:pb-0"
					>
						{#each presets as preset (preset.label)}
							<button
								type="button"
								onclick={() => selectPreset(preset)}
								class={cn(
									'text-ink hover:bg-surface-muted cursor-pointer rounded-md px-2 py-1.5 text-left text-sm transition-colors',
									INSET_FOCUS_RING
								)}
							>
								{preset.label}
							</button>
						{/each}
					</div>
				{/if}

				<DateRangePickerPrimitive.Calendar>
					{#snippet children({ months, weekdays })}
						<DateCalendar
							mode="range"
							{months}
							{weekdays}
							{previousMonthLabel}
							{nextMonthLabel}
						/>
					{/snippet}
				</DateRangePickerPrimitive.Calendar>
			</div>
		</DateRangePickerPrimitive.Content>
	</DatePickerPrimitive.Portal>
</DateRangePickerPrimitive.Root>
