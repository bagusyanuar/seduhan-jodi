import { describe, expect, it } from 'vitest';
import { formatQuantity } from './quantity';

describe('formatQuantity', () => {
	it('formats decimal strings with id-ID grouping, comma decimal, and trims trailing zeros', () => {
		expect(formatQuantity('1234.5000')).toBe('1.234,5');
		expect(formatQuantity('0.2500')).toBe('0,25');
		expect(formatQuantity('-3')).toBe('-3');
		expect(formatQuantity('-0.0000')).toBe('0');
	});

	it('rounds half up without float arithmetic', () => {
		expect(formatQuantity('0.12345', 4)).toBe('0,1235');
		expect(formatQuantity('2.00005', 4)).toBe('2,0001');
		expect(formatQuantity('9.99995', 4)).toBe('10');
		expect(formatQuantity('1.5', 0)).toBe('2');
	});

	it('throws on invalid decimal strings', () => {
		expect(() => formatQuantity('1e3')).toThrow(RangeError);
		expect(() => formatQuantity('1,5')).toThrow(RangeError);
	});
});
