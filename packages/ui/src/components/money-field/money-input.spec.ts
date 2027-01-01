import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import cases from './money-input.fixtures.json';
import { formatMoneyInput, parseMoneyInput } from './money-input';

describe('money-input', () => {
	it.each(cases)('parses $input', (fixture) => {
		const result = parseMoneyInput(fixture.input, fixture.options);
		expect(result).toEqual(fixture.expected);

		if (fixture.expected.ok && fixture.display !== undefined) {
			const formatted = formatMoneyInput(fixture.expected.value);
			expect(formatted).toBe(fixture.display);
			expect(parseMoneyInput(formatted, fixture.options)).toEqual(fixture.expected);
		}
	});

	it('formats null as empty string and 0 as "0"', () => {
		expect(formatMoneyInput(null)).toBe('');
		expect(formatMoneyInput(0)).toBe('0');
	});

	it('normalizes -0 to 0', () => {
		expect(parseMoneyInput('-0', { allowNegative: true })).toEqual({ ok: true, value: 0 });
	});

	it('rejects 16-digit money as tooLarge', () => {
		expect(parseMoneyInput('9999999999999999', { allowNegative: false })).toEqual({
			ok: false,
			reason: 'tooLarge'
		});
	});

	it('does not use parseFloat or toFixed', () => {
		const here = dirname(fileURLToPath(import.meta.url));
		const source = readFileSync(resolve(here, 'money-input.ts'), 'utf8');
		expect(source).not.toMatch(/parseFloat|Number\.parseFloat|toFixed/);
	});
});
