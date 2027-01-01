import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { lineAmount, sumLineAmounts } from './line-amount';

interface LineAmountFixtureCase {
	quantity: string;
	unit_price: number;
	expected: number | null;
}

interface LineAmountFixture {
	cases: LineAmountFixtureCase[];
	overflow_cases: LineAmountFixtureCase[];
}

const fixturePath = new URL('../../../../fixtures/pricing/line-amount.json', import.meta.url);
const fixture = JSON.parse(readFileSync(fixturePath, 'utf8')) as LineAmountFixture;

describe('lineAmount', () => {
	it.each(fixture.cases)(
		'computes $quantity × $unit_price = $expected',
		({ quantity, unit_price, expected }) => {
			expect(lineAmount(quantity, unit_price)).toBe(expected);
		}
	);

	it.each(fixture.overflow_cases)(
		'returns null on overflow for $quantity × $unit_price',
		({ quantity, unit_price, expected }) => {
			expect(lineAmount(quantity, unit_price)).toBe(expected);
		}
	);

	it('returns null for invalid quantity and throws for non-safe-integer unitPrice', () => {
		expect(lineAmount('abc', 1)).toBeNull();
		expect(lineAmount('', 1000)).toBeNull();
		expect(() => lineAmount('1', 1.5)).toThrow(RangeError);
		expect(() => lineAmount('1', Number.NaN)).toThrow(RangeError);
	});
});

describe('sumLineAmounts', () => {
	it('sums non-null line amounts and skips null entries', () => {
		expect(sumLineAmounts([1, null, 2])).toBe(3);
		expect(sumLineAmounts([null, null])).toBe(0);
		expect(sumLineAmounts([])).toBe(0);
	});

	it('returns null when total exceeds safe integer or an element is not a safe integer', () => {
		expect(sumLineAmounts([Number.MAX_SAFE_INTEGER, 1])).toBeNull();
		expect(sumLineAmounts([Number.MIN_SAFE_INTEGER, -1])).toBeNull();
		expect(sumLineAmounts([1.5])).toBeNull();
	});
});
