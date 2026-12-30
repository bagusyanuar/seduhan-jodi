import { describe, expect, expectTypeOf, test } from 'vitest';
import { AppError, ConflictError } from './app-error';
import { isErrorCode } from './is-error-code';

describe('isErrorCode', () => {
	test('returns true for listed code and false for other codes or non-AppError values', () => {
		const err = new ConflictError({
			code: 'EMAIL_TAKEN',
			message: 'Email sudah dipakai',
			status: 409
		});
		expect(isErrorCode(err, 'EMAIL_TAKEN', 'USERNAME_TAKEN')).toBe(true);
		expect(isErrorCode(err, 'OTHER_CODE')).toBe(false);
		expect(isErrorCode(new Error('EMAIL_TAKEN'), 'EMAIL_TAKEN')).toBe(false);
		expect(isErrorCode(null, 'EMAIL_TAKEN')).toBe(false);
		expect(isErrorCode('EMAIL_TAKEN', 'EMAIL_TAKEN')).toBe(false);
	});

	test('narrows code in true branch and keeps AppError in false branch', () => {
		const error: AppError = new ConflictError({
			code: 'EMAIL_TAKEN',
			message: 'Email sudah dipakai',
			status: 409
		});

		if (isErrorCode(error, 'EMAIL_TAKEN', 'USERNAME_TAKEN')) {
			expectTypeOf(error.code).toEqualTypeOf<'EMAIL_TAKEN' | 'USERNAME_TAKEN'>();
			expect(error.code).toBe('EMAIL_TAKEN');
		} else {
			expectTypeOf(error).toEqualTypeOf<AppError>();
			expectTypeOf(error.message).toEqualTypeOf<string>();
			expect(error.message).toBe('Email sudah dipakai');
		}
	});
});
