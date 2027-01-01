<script module lang="ts">
	export type { DatePickerLabels, DatePickerProps } from './date-picker.types';
</script>

<script lang="ts">
	import type { DateValue } from '@internationalized/date';
	import { DatePicker as DatePickerPrimitive } from 'bits-ui';
	import { tick } from 'svelte';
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
	import DateCalendar from './DateCalendar.svelte';
	import type { DatePickerProps } from './date-picker.types';
	import { fromDateValue, toCalendarDate } from './date-value';

	const SEGMENT_LABELS: Record<string, string> = {
		day: 'Hari',
		month: 'Bulan',
		year: 'Tahun'
	};

	let {
		value = $bindable(''),
		min,
		max,
		isDateUnavailable,
		id,
		name,
		required = false,
		invalid,
		disabled = false,
		readonly = false,
		onValueChange,
		labels,
		class: className,
		'aria-label': ariaLabel,
		'aria-labelledby': ariaLabelledBy,
		'aria-describedby': ariaDescribedBy,
		...rest
	}: DatePickerProps = $props();

	let open = $state(false);
	let anchor = $state<HTMLDivElement | null>(null);

	const field = getFormFieldContext();
	const isInvalid = $derived(invalid ?? field?.invalid ?? false);
	const isRequired = $derived(required || (field?.required ?? false));
	const labelledBy = $derived(ariaLabelledBy ?? field?.labelId);
	const describedBy = $derived(joinIds(ariaDescribedBy, field?.describedBy));

	const dateValue = $derived(toCalendarDate(value));
	const minDate = $derived(min ? toCalendarDate(min) : undefined);
	const maxDate = $derived(max ? toCalendarDate(max) : undefined);

	const hasOutOfRangeValue = $derived.by(() => {
		if (!dateValue) return false;
		if (minDate && dateValue.compare(minDate) < 0) return true;
		if (maxDate && dateValue.compare(maxDate) > 0) return true;
		if (isDateUnavailable && isDateUnavailable(value)) return true;
		return false;
	});
	const hasError = $derived(isInvalid || hasOutOfRangeValue);

	const canClear = $derived(value !== '' && !isRequired && !disabled && !readonly);
	const triggerLabel = $derived(labels?.trigger ?? 'Buka kalender');
	const clearLabel = $derived(labels?.clear ?? 'Hapus tanggal');
	const previousMonthLabel = $derived(labels?.previousMonth ?? 'Bulan sebelumnya');
	const nextMonthLabel = $derived(labels?.nextMonth ?? 'Bulan berikutnya');

	function handleValueChange(next: DateValue | undefined): void {
		const nextStr = fromDateValue(next);
		if (nextStr !== value) {
			value = nextStr;
			onValueChange?.(nextStr);
		}
	}

	async function handleClear(): Promise<void> {
		if (!canClear) return;
		open = false;
		if (value !== '') {
			value = '';
			onValueChange?.('');
		}
		await tick();
		const firstSegment = anchor?.querySelector<HTMLElement>(
			'[data-segment]:not([data-segment="literal"]):not([data-segment="trigger"])'
		);
		firstSegment?.focus();
	}
</script>

<DatePickerPrimitive.Root
	value={dateValue}
	onValueChange={handleValueChange}
	bind:open
	minValue={minDate}
	maxValue={maxDate}
	isDateUnavailable={isDateUnavailable ? (d) => isDateUnavailable(fromDateValue(d)) : undefined}
	{disabled}
	{readonly}
	preventDeselect={isRequired}
	calendarLabel="Kalender"
	locale="id-ID"
	weekStartsOn={1}
	weekdayFormat="short"
	fixedWeeks={true}
	numberOfMonths={1}
	closeOnDateSelect={true}
	granularity="day"
>
	<div
		bind:this={anchor}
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
		<DatePickerPrimitive.Input
			id={id ?? field?.id}
			{name}
			aria-label={ariaLabel}
			aria-labelledby={labelledBy}
			aria-describedby={describedBy}
			aria-invalid={hasError || undefined}
			class="flex min-w-0 flex-1 items-center outline-none"
		>
			{#snippet children({ segments })}
				{#each segments as { part, value: segValue }, index (index)}
					{#if part === 'literal'}
						<span class="text-ink-subtle px-0.5 select-none" aria-hidden="true">{segValue}</span>
					{:else}
						<DatePickerPrimitive.Segment {part}>
							{#snippet child({ props })}
								<span
									{...props}
									aria-label={SEGMENT_LABELS[part] ??
										(typeof props['aria-label'] === 'string' ? props['aria-label'] : undefined)}
									class="data-placeholder:text-ink-subtle focus:bg-brand-solid focus:text-brand-fg rounded-sm px-0.5 tabular-nums outline-none aria-[disabled=true]:cursor-not-allowed"
								>
									{segValue}
								</span>
							{/snippet}
						</DatePickerPrimitive.Segment>
					{/if}
				{/each}
			{/snippet}
		</DatePickerPrimitive.Input>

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

		<DatePickerPrimitive.Trigger
			aria-label={triggerLabel}
			disabled={disabled || readonly}
			class={cn(
				'text-ink-muted not-disabled:hover:text-ink inline-flex size-7 shrink-0 cursor-pointer items-center justify-center rounded-md transition-colors disabled:cursor-not-allowed disabled:opacity-50',
				INSET_FOCUS_RING
			)}
		>
			<IconCalendar class="size-4" aria-hidden="true" />
		</DatePickerPrimitive.Trigger>
	</div>

	<DatePickerPrimitive.Portal>
		<DatePickerPrimitive.Content
			customAnchor={anchor}
			sideOffset={4}
			align="start"
			class={cn(FLOATING_SURFACE, 'p-compact z-50 outline-none')}
		>
			<DatePickerPrimitive.Calendar>
				{#snippet children({ months, weekdays })}
					<DateCalendar mode="single" {months} {weekdays} {previousMonthLabel} {nextMonthLabel} />
				{/snippet}
			</DatePickerPrimitive.Calendar>
		</DatePickerPrimitive.Content>
	</DatePickerPrimitive.Portal>
</DatePickerPrimitive.Root>
