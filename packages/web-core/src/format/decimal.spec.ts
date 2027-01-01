import { describe, expect, it } from 'vitest';
import { positiveDecimalStringSchema } from './decimal';
import { decimalStringSchema } from './schemas';

describe('positiveDecimalStringSchema', () => {
	it('accepts positive decimal strings', () => {
		expect(positiveDecimalStringSchema.safeParse('0.0001').success).toBe(true);
		expect(positiveDecimalStringSchema.safeParse('1250').success).toBe(true);
		expect(positiveDecimalStringSchema.safeParse('2.5').success).toBe(true);
	});

	it('rejects empty string with "Wajib diisi"', () => {
		const res = positiveDecimalStringSchema.safeParse('');
		expect(res.success).toBe(false);
		if (!res.success) {
			expect(res.error.issues[0]?.message).toBe('Wajib diisi');
		}
	});

	it('rejects zero and negative numbers with "Harus lebih dari 0"', () => {
		for (const value of ['0', '0.0000', '-1', '-0.5']) {
			const res = positiveDecimalStringSchema.safeParse(value);
			expect(res.success).toBe(false);
			if (!res.success) {
				expect(res.error.issues[0]?.message).toBe('Harus lebih dari 0');
			}
		}
	});

	it('rejects non-decimal strings with the same message as decimalStringSchema', () => {
		const expected = decimalStringSchema.safeParse('abc');
		const actual = positiveDecimalStringSchema.safeParse('abc');
		expect(expected.success).toBe(false);
		expect(actual.success).toBe(false);
		if (!expected.success && !actual.success) {
			expect(actual.error.issues[0]?.message).toBe(expected.error.issues[0]?.message);
		}
	});
});
