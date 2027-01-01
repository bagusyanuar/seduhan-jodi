import { describe, expect, it } from 'vitest';
import { fromDateValue, toCalendarDate } from './date-value';

describe('date-value', () => {
	it('returns undefined for empty or invalid date strings', () => {
		expect(toCalendarDate('')).toBeUndefined();
		expect(toCalendarDate('2026-02-30')).toBeUndefined();
		expect(toCalendarDate('2026-13-01')).toBeUndefined();
		expect(toCalendarDate('not-a-date')).toBeUndefined();
	});

	it('round-trips valid ISO dates', () => {
		const parsed = toCalendarDate('2026-12-30');
		expect(parsed).toBeDefined();
		expect(fromDateValue(parsed)).toBe('2026-12-30');
	});

	it('returns empty string for undefined DateValue', () => {
		expect(fromDateValue(undefined)).toBe('');
	});
});
