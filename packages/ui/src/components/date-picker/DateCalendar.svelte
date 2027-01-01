<script lang="ts">
	import type { DateValue } from '@internationalized/date';
	import {
		DatePicker as DatePickerPrimitive,
		DateRangePicker as DateRangePickerPrimitive
	} from 'bits-ui';
	import IconChevronLeft from '~icons/lucide/chevron-left';
	import IconChevronRight from '~icons/lucide/chevron-right';
	import { cn } from '../../utils/cn';
	import { DISABLED_STATE, FOCUS_RING, INSET_FOCUS_RING } from '../../utils/interactive';

	interface MonthData {
		value: DateValue;
		weeks: DateValue[][];
	}

	interface DateCalendarProps {
		mode: 'single' | 'range';
		months: MonthData[];
		weekdays: string[];
		previousMonthLabel: string;
		nextMonthLabel: string;
	}

	let { mode, months, weekdays, previousMonthLabel, nextMonthLabel }: DateCalendarProps = $props();

	const dayClasses = $derived(
		cn(
			'text-ink inline-flex size-9 cursor-pointer items-center justify-center rounded-md text-sm transition-colors select-none',
			INSET_FOCUS_RING,
			'data-today:border-line-strong data-today:border data-today:font-semibold',
			'data-outside-month:text-ink-subtle',
			'not-data-disabled:not-data-unavailable:not-data-selected:hover:bg-surface-muted',
			mode === 'range'
				? 'data-highlighted:bg-brand-surface data-highlighted:text-ink data-selected:bg-brand-surface data-selected:text-ink data-selection-start:bg-brand-solid data-selection-start:text-brand-fg data-selection-end:bg-brand-solid data-selection-end:text-brand-fg'
				: 'data-selected:bg-brand-solid data-selected:text-brand-fg data-selected:border-transparent',
			'data-disabled:cursor-not-allowed data-disabled:opacity-50',
			'data-unavailable:cursor-not-allowed data-unavailable:line-through data-unavailable:opacity-50'
		)
	);

	const navButtonClasses = cn(
		'text-ink-muted not-disabled:hover:bg-surface-muted not-disabled:hover:text-ink inline-flex size-7 cursor-pointer items-center justify-center rounded-md transition-colors',
		FOCUS_RING,
		DISABLED_STATE
	);
</script>

<DatePickerPrimitive.Header class="mb-3 flex items-center justify-between">
	<DatePickerPrimitive.PrevButton aria-label={previousMonthLabel} class={navButtonClasses}>
		<IconChevronLeft class="size-4" aria-hidden="true" />
	</DatePickerPrimitive.PrevButton>
	<DatePickerPrimitive.Heading class="text-ink text-sm font-semibold capitalize" />
	<DatePickerPrimitive.NextButton aria-label={nextMonthLabel} class={navButtonClasses}>
		<IconChevronRight class="size-4" aria-hidden="true" />
	</DatePickerPrimitive.NextButton>
</DatePickerPrimitive.Header>

<div class="gap-surface flex flex-col sm:flex-row">
	{#each months as month (month.value.toString())}
		<DatePickerPrimitive.Grid class="w-full border-collapse select-none">
			<DatePickerPrimitive.GridHead>
				<DatePickerPrimitive.GridRow>
					{#each weekdays as weekday, index (index)}
						<DatePickerPrimitive.HeadCell
							class="text-ink-muted w-9 pb-1 text-center text-sm font-medium"
						>
							{weekday}
						</DatePickerPrimitive.HeadCell>
					{/each}
				</DatePickerPrimitive.GridRow>
			</DatePickerPrimitive.GridHead>
			<DatePickerPrimitive.GridBody>
				{#each month.weeks as weekDates, weekIndex (weekIndex)}
					<DatePickerPrimitive.GridRow>
						{#each weekDates as date (date.toString())}
							{#if mode === 'range'}
								<DateRangePickerPrimitive.Cell {date} month={month.value} class="p-0.5 text-center">
									<DateRangePickerPrimitive.Day class={dayClasses} />
								</DateRangePickerPrimitive.Cell>
							{:else}
								<DatePickerPrimitive.Cell {date} month={month.value} class="p-0.5 text-center">
									<DatePickerPrimitive.Day class={dayClasses} />
								</DatePickerPrimitive.Cell>
							{/if}
						{/each}
					</DatePickerPrimitive.GridRow>
				{/each}
			</DatePickerPrimitive.GridBody>
		</DatePickerPrimitive.Grid>
	{/each}
</div>
