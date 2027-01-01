import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import cases from './quantity-input.fixtures.json';
import {
	caretAcrossComma,
	deleteLeftKeepingComma,
	formatQuantityInput,
	formatQuantityTyping,
	fractionDigitCount,
	normalizeDecimalString,
	parseQuantityInput,
	quantityCaretPosition,
	trackComposedDecimal
} from './quantity-input';

describe('quantity-input', () => {
	it.each(cases)('parses $input', (fixture) => {
		const result = parseQuantityInput(fixture.input, fixture.options);
		expect(result).toEqual(fixture.expected);

		if (fixture.expected.ok && fixture.display !== undefined) {
			const formatted = formatQuantityInput(fixture.expected.value);
			expect(formatted).toBe(fixture.display);
			expect(parseQuantityInput(formatted, fixture.options)).toEqual(fixture.expected);
		}
	});

	it('formats stored fractions without rounding', () => {
		expect(formatQuantityInput('2.5')).toBe('2,5');
		expect(formatQuantityInput('0.12345')).toBe('0,12345');
	});

	it('counts fraction digits in display text', () => {
		expect(fractionDigitCount('')).toBe(0);
		expect(fractionDigitCount('1.250')).toBe(0);
		expect(fractionDigitCount('2,')).toBe(0);
		expect(fractionDigitCount('2,55')).toBe(2);
	});

	it('moves the caret across a comma that still has fraction digits', () => {
		expect(caretAcrossComma('2,5555', 2, 2, 'deleteContentBackward')).toBe(1);
		expect(caretAcrossComma('1.250,5', 5, 5, 'deleteContentForward')).toBe(6);
	});

	it('leaves other deletions to the browser', () => {
		expect(caretAcrossComma('2,', 2, 2, 'deleteContentBackward')).toBeNull();
		expect(caretAcrossComma('2,', 1, 1, 'deleteContentForward')).toBeNull();
		expect(caretAcrossComma('2,5', 3, 3, 'deleteContentBackward')).toBeNull();
		expect(caretAcrossComma('2,5', 0, 0, 'deleteContentForward')).toBeNull();
		expect(caretAcrossComma('2,5', 1, 2, 'deleteContentBackward')).toBeNull();
		expect(caretAcrossComma('2,5', 2, 2, 'insertText')).toBeNull();
	});

	it.each(['deleteWordBackward', 'deleteSoftLineBackward', 'deleteHardLineBackward'])(
		'%s inside the fraction keeps the comma and the sign',
		(inputType) => {
			expect(deleteLeftKeepingComma('2,5555', 2, 2, inputType)).toEqual({
				nextRaw: ',5555',
				caret: 0
			});
			expect(deleteLeftKeepingComma('-1.250,57', 8, 8, inputType)).toEqual({
				nextRaw: '-,7',
				caret: 1
			});
		}
	);

	it('leaves deletions that do not merge the fraction to the browser', () => {
		expect(deleteLeftKeepingComma('2,5', 3, 3, 'deleteWordBackward')).toBeNull();
		expect(deleteLeftKeepingComma('2,5', 1, 1, 'deleteWordBackward')).toBeNull();
		expect(deleteLeftKeepingComma('2,', 2, 2, 'deleteWordBackward')).toBeNull();
		expect(deleteLeftKeepingComma('1.250', 3, 3, 'deleteWordBackward')).toBeNull();
		expect(deleteLeftKeepingComma('2,55', 1, 3, 'deleteWordBackward')).toBeNull();
		expect(deleteLeftKeepingComma('2,55', 2, 2, 'deleteContentBackward')).toBeNull();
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

	it('computes caret position across auto-zero and decimal comma', () => {
		const typedComma = formatQuantityTyping(',', { allowNegative: false, maxFractionDigits: 4 });
		expect(typedComma).toEqual({ display: '0,', value: '0', autoZeroAdded: true });
		expect(quantityCaretPosition(',', 1, '0,', true)).toBe(2);

		const deletedInt = formatQuantityTyping(',5', { allowNegative: false, maxFractionDigits: 4 });
		expect(deletedInt).toEqual({ display: '0,5', value: '0.5', autoZeroAdded: true });
		expect(quantityCaretPosition(',5', 0, '0,5', true)).toBe(1);

		expect(quantityCaretPosition('03,5', 2, '3,5', false)).toBe(1);
		expect(quantityCaretPosition('2,a', 3, '2,', false)).toBe(2);
		expect(quantityCaretPosition('-2,', 3, '-2,', false)).toBe(3);
	});

	it.each([
		{ name: 'decimal in an empty field', steps: ['', '2', '2.', '2.5'], typed: '2,5' },
		{ name: 'decimal in one step', steps: ['', '2.5'], typed: '2,5' },
		{ name: 'digit appended', steps: ['1.250', '1.2503'], typed: '1.2503' },
		{ name: 'decimal appended', steps: ['1.250', '1.250.', '1.250.5'], typed: '1.250,5' },
		{ name: 'last digit deleted', steps: ['1.250', '1.25'], typed: '1.25' },
		{ name: 'digit inserted', steps: ['1.250', '19.250'], typed: '19.250' },
		{ name: 'last digit replaced', steps: ['1.250', '1.25', '1.259'], typed: '1.259' },
		{ name: 'selection replaced', steps: ['1.250', '1', '1.', '1.5'], typed: '1,5' },
		{ name: 'dot before an existing comma', steps: ['12,5', '1.2,5'], typed: '1.2,5' },
		{ name: 'comma before an existing comma', steps: ['12,5', '1,2,5'], typed: '1.2,5' },
		{ name: 'dot replacing the comma', steps: ['12,5', '12.5'], typed: '12,5' },
		{ name: 'decimal deleted again', steps: ['2', '2.', '2', '25'], typed: '25' }
	])('tracks composed decimals: $name', ({ steps, typed }) => {
		const [first = '', ...rest] = steps;
		let previous = first;
		let result = first;
		for (const next of rest) {
			result = trackComposedDecimal(previous, result, next);
			previous = next;
		}
		expect(result).toBe(typed);
	});
});
