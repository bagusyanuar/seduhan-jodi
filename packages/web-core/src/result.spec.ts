import { describe, expect, test } from 'vitest';
import { AppError } from './errors/app-error';
import { err, ok } from './result';

describe('Result', () => {
	test('ok wraps data with success true', () => {
		const res = ok({ id: '1' });
		expect(res).toEqual({ success: true, data: { id: '1' } });
	});

	test('err wraps AppError with success false', () => {
		const error = new AppError({ code: 'FAIL', message: 'gagal', status: 400 });
		const res = err(error);
		expect(res.success).toBe(false);
		if (!res.success) {
			expect(res.error).toBe(error);
		}
	});
});
