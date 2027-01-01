import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import cases from './quantity-input.fixtures.json';
import {
	formatQuantityInput,
	normalizeDecimalString,
	parseQuantityInput
} from './quantity-input';

describe('quantity-input', () => {
	it.each(cases)('parses $input', (fixture) => {
		const result = parseQuantityInput(fixture.input, fixture.options);
		expect(result).toEqual(fixture.expected);

		if (fixture.expected.ok && fixture.display !== undefined) {
			const formatted = formatQuantityInput(
				fixture.expected.value,
				fixture.options.maxFractionDigits
			);
			expect(formatted).toBe(fixture.display);
			expect(parseQuantityInput(formatted, fixture.options)).toEqual(fixture.expected);
		}
	});

	it('normalizes decimal strings', () => {
		expect(normalizeDecimalString('002.500')).toBe('2.5');
		expect(normalizeDecimalString('-0')).toBe('0');
		expect(normalizeDecimalString('.5')).toBe('0.5');
		expect(normalizeDecimalString('')).toBe('');
	});

	it('does not use parseFloat or toFixed', () => {
		const here = dirname(fileURLToPath(import.meta.url));
		const source = readFileSync(resolve(here, 'quantity-input.ts'), 'utf8');
		expect(source).not.toMatch(/parseFloat|Number\.parseFloat|toFixed/);
	});
});
