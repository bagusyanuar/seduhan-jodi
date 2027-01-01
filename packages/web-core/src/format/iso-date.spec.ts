import { describe, expect, it } from 'vitest';
import {
	formatDate,
	isIsoDate,
	isoDateSchema,
	optionalIsoDateSchema,
	parseIsoDate,
	todayIsoDate,
	toIsoDate
} from './iso-date';

describe('IsoDate helpers and schemas', () => {
	it('isIsoDate validates calendar dates and rejects malformed or nonexistent dates', () => {
		expect(isIsoDate('2026-12-30')).toBe(true);
		expect(isIsoDate('2028-02-29')).toBe(true);
		expect(isIsoDate('2027-02-29')).toBe(false);
		expect(isIsoDate('2026-02-30')).toBe(false);
		expect(isIsoDate('2026-13-01')).toBe(false);
		expect(isIsoDate('2026-1-5')).toBe(false);
		expect(isIsoDate('')).toBe(false);
		expect(isIsoDate(null)).toBe(false);
		expect(isIsoDate(123)).toBe(false);
	});

	it('isoDateSchema validates required IsoDate and preserves the input string', () => {
		const valid = isoDateSchema.safeParse('2028-02-29');
		expect(valid.success).toBe(true);
		if (valid.success) {
			expect(valid.data).toBe('2028-02-29');
		}

		const empty = isoDateSchema.safeParse('');
		expect(empty.success).toBe(false);
		if (!empty.success) {
			expect(empty.error.issues[0]?.message).toBe('Wajib diisi');
		}

		for (const bad of ['2026-02-30', '2026-13-01', '2026-1-5', '2027-02-29']) {
			const res = isoDateSchema.safeParse(bad);
			expect(res.success).toBe(false);
			if (!res.success) {
				expect(res.error.issues).toHaveLength(1);
				expect(res.error.issues[0]?.message).toBe('Tanggal tidak valid');
			}
		}
	});

	it('optionalIsoDateSchema accepts empty string and valid IsoDate, and rejects invalid strings', () => {
		expect(optionalIsoDateSchema.safeParse('').success).toBe(true);
		expect(optionalIsoDateSchema.safeParse('2026-12-30').success).toBe(true);
		expect(optionalIsoDateSchema.safeParse('x').success).toBe(false);
		expect(optionalIsoDateSchema.safeParse('2026-02-30').success).toBe(false);
	});

	it('parseIsoDate trims valid input and returns undefined for invalid or nullish input', () => {
		expect(parseIsoDate('  2026-12-30  ')).toBe('2026-12-30');
		expect(parseIsoDate(null)).toBeUndefined();
		expect(parseIsoDate(undefined)).toBeUndefined();
		expect(parseIsoDate('')).toBeUndefined();
		expect(parseIsoDate('2026-02-30')).toBeUndefined();
	});

	it('formatDate prints id-ID medium and long dates without timezone shift', () => {
		expect(formatDate('2026-12-30')).toBe('30 Des 2026');
		expect(formatDate('2026-12-30', 'long')).toBe('30 Desember 2026');
		expect(() => formatDate('2026-02-30')).toThrow(RangeError);
	});

	it('toIsoDate and todayIsoDate format local Date components zero-padded', () => {
		expect(todayIsoDate(new Date(2026, 11, 30, 23, 59))).toBe('2026-12-30');
		expect(toIsoDate(new Date(2026, 0, 5, 0, 0))).toBe('2026-01-05');
		expect(() => toIsoDate(new Date(Number.NaN))).toThrow(RangeError);
	});
});
