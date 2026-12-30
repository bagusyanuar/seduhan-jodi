import { describe, expect, test } from 'vitest';
import { AppError } from '../errors/app-error';
import { LOCAL_ERROR_MESSAGES } from '../errors/map-api-error';
import { safeApiCall } from './safe-api-call';

describe('safeApiCall', () => {
	test('returns ok result when fn resolves', async () => {
		const res = await safeApiCall(() => Promise.resolve({ count: 42 }));
		expect(res).toEqual({ success: true, data: { count: 42 } });
	});

	test('never throws on rejected Error and maps it to AppError', async () => {
		const res = await safeApiCall(() => Promise.reject(new Error('boom')));
		expect(res.success).toBe(false);
		if (!res.success) {
			expect(res.error).toBeInstanceOf(AppError);
			expect(res.error.code).toBe('UNKNOWN_ERROR');
			expect(res.error.message).toBe(LOCAL_ERROR_MESSAGES.UNKNOWN_ERROR);
		}
	});

	test('never throws when non-Error value is thrown', async () => {
		const res = await safeApiCall(() => {
			// eslint-disable-next-line @typescript-eslint/only-throw-error
			throw 'raw string failure';
		});
		expect(res.success).toBe(false);
		if (!res.success) {
			expect(res.error.code).toBe('UNKNOWN_ERROR');
		}
	});
});
