import { describe, expect, it } from 'vitest';
import { formatIdr } from './idr';

describe('formatIdr', () => {
	it('formats safe integers in id-ID IDR without decimals', () => {
		expect(formatIdr(1500000)).toBe('Rp\u00a01.500.000');
		expect(formatIdr(0)).toBe('Rp\u00a00');
		expect(formatIdr(-5000)).toBe('-Rp\u00a05.000');
	});

	it('throws on non-safe-integers', () => {
		expect(() => formatIdr(1.5)).toThrow(RangeError);
		expect(() => formatIdr(2 ** 60)).toThrow(RangeError);
		expect(() => formatIdr(Number.NaN)).toThrow(RangeError);
	});
});
