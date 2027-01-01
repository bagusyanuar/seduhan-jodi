import { parseDate, type CalendarDate, type DateValue } from '@internationalized/date';

const ISO_DATE_PATTERN = /^\d{4}-\d{2}-\d{2}$/;

/**
 * Converts a `YYYY-MM-DD` string to a `CalendarDate` for bits-ui date pickers.
 * Empty or invalid strings become `undefined` so no `Date` ever crosses the boundary.
 */
export function toCalendarDate(value: string): CalendarDate | undefined {
	if (!ISO_DATE_PATTERN.test(value)) return undefined;
	try {
		return parseDate(value);
	} catch {
		return undefined;
	}
}

/**
 * Converts a bits-ui `DateValue` back into a `YYYY-MM-DD` string, or `''` when empty.
 */
export function fromDateValue(value: DateValue | undefined): string {
	return value ? value.toString() : '';
}
