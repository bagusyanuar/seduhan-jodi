import { describe, expect, it } from 'vitest';
import { formatIdr } from './idr';

const expectedFormatter = new Intl.NumberFormat('id-ID', {
	style: 'currency',
	currency: 'IDR',
	maximumFractionDigits: 0
});

describe('formatIdr', () => {
	it('formats safe integers in id-ID IDR without decimals', () => {
		expect(formatIdr(1500000)).toBe(expectedFormatter.format(1500000));
		expect(formatIdr(0)).toBe(expectedFormatter.format(0));
		expect(formatIdr(-5000)).toBe(expectedFormatter.format(-5000));
	});

	it('throws on non-safe-integers', () => {
		expect(() => formatIdr(1.5)).toThrow(RangeError);
		expect(() => formatIdr(2 ** 60)).toThrow(RangeError);
		expect(() => formatIdr(Number.NaN)).toThrow(RangeError);
	});
});
