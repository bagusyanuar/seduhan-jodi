import { describe, expect, it } from 'vitest';
import { caretAfterDigits, countDigitsBefore, deleteAcrossSeparator } from './number-input';

describe('number-input', () => {
	describe('countDigitsBefore', () => {
		it('counts digits across thousand separators', () => {
			expect(countDigitsBefore('1.250.000', 0)).toBe(0);
			expect(countDigitsBefore('1.250.000', 1)).toBe(1);
			expect(countDigitsBefore('1.250.000', 2)).toBe(1);
			expect(countDigitsBefore('1.250.000', 5)).toBe(4);
			expect(countDigitsBefore('1.250.000', 9)).toBe(7);
		});

		it('counts minus as the first digit', () => {
			expect(countDigitsBefore('-5.000', 0)).toBe(0);
			expect(countDigitsBefore('-5.000', 1)).toBe(1);
			expect(countDigitsBefore('-5.000', 2)).toBe(2);
			expect(countDigitsBefore('-5.000', 6)).toBe(5);
		});

		it('clamps out-of-bounds caret positions', () => {
			expect(countDigitsBefore('123', -2)).toBe(0);
			expect(countDigitsBefore('123', 10)).toBe(3);
		});
	});

	describe('caretAfterDigits', () => {
		it('places caret right after the nth digit', () => {
			expect(caretAfterDigits('12.509.000', 0)).toBe(0);
			expect(caretAfterDigits('12.509.000', 2)).toBe(2);
			expect(caretAfterDigits('12.509.000', 5)).toBe(6);
			expect(caretAfterDigits('12.509.000', 8)).toBe(10);
		});

		it('counts minus as the first digit', () => {
			expect(caretAfterDigits('-5.000', 1)).toBe(1);
			expect(caretAfterDigits('-5.000', 2)).toBe(2);
			expect(caretAfterDigits('-5.000', 5)).toBe(6);
		});

		it('returns text length when fewer digits exist', () => {
			expect(caretAfterDigits('1.250', 10)).toBe(5);
			expect(caretAfterDigits('', 1)).toBe(0);
		});
	});

	describe('deleteAcrossSeparator', () => {
		it('deletes the digit to the left on deleteContentBackward right after a dot', () => {
			expect(deleteAcrossSeparator('12.345', 3, 3, 'deleteContentBackward')).toEqual({
				nextRaw: '1.345',
				digitsBefore: 1
			});
		});

		it('deletes the digit to the right on deleteContentForward right before a dot', () => {
			expect(deleteAcrossSeparator('12.345', 2, 2, 'deleteContentForward')).toEqual({
				nextRaw: '12.45',
				digitsBefore: 2
			});
		});

		it('returns null for range selections or non-separator positions', () => {
			expect(deleteAcrossSeparator('12.345', 1, 3, 'deleteContentBackward')).toBeNull();
			expect(deleteAcrossSeparator('12.345', 2, 2, 'deleteContentBackward')).toBeNull();
		});
	});
});
