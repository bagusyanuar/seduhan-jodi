import { describe, expect, it } from 'vitest';
import { formatDateTime } from './date-time';
import { dateTimeStringSchema, decimalStringSchema, parseDateTime } from './schemas';

describe('formatDateTime and schemas', () => {
	it('decimalStringSchema accepts valid decimal strings and rejects scientific or comma notation', () => {
		expect(decimalStringSchema.safeParse('0.2500').success).toBe(true);
		expect(decimalStringSchema.safeParse('-12').success).toBe(true);
		expect(decimalStringSchema.safeParse('1e3').success).toBe(false);
		expect(decimalStringSchema.safeParse('1,5').success).toBe(false);
	});

	it('dateTimeStringSchema accepts offset timestamps and keeps them as strings', () => {
		const res = dateTimeStringSchema.safeParse('2026-12-31T20:00:00+07:00');
		expect(res.success).toBe(true);
		if (res.success) {
			expect(res.data).toBe('2026-12-31T20:00:00+07:00');
		}
		expect(dateTimeStringSchema.safeParse('2026-12-31').success).toBe(false);
	});

	it('parseDateTime parses valid timestamps and throws on invalid input', () => {
		const parsed = parseDateTime('2026-12-31T13:00:00Z');
		expect(parsed).toBeInstanceOf(Date);
		expect(parsed.toISOString()).toBe('2026-12-31T13:00:00.000Z');
		expect(() => parseDateTime('not-a-date')).toThrow(RangeError);
	});

	it('formatDateTime formats date and datetime styles', () => {
		const d = new Date('2026-12-31T13:00:00Z');
		expect(formatDateTime(d, 'date')).toBe(
			new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium' }).format(d)
		);
		expect(formatDateTime(d, 'datetime')).toBe(
			new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' }).format(d)
		);
	});
});
