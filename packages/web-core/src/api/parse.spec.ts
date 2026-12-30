import { describe, expect, test } from 'vitest';
import { z } from 'zod';
import { ResponseShapeError } from '../errors/app-error';
import { LOCAL_ERROR_MESSAGES } from '../errors/map-api-error';
import { parseApiResponse, parseApiResponseWithMeta } from './parse';

const userSchema = z.object({
	id: z.string(),
	secret: z.string()
});

describe('parseApiResponse', () => {
	test('parses valid envelope and payload', () => {
		const raw = {
			success: true,
			data: { id: 'u-1', secret: 'top-secret' }
		};
		expect(parseApiResponse(userSchema, raw)).toEqual({ id: 'u-1', secret: 'top-secret' });
	});

	test('throws ResponseShapeError with path and without value on invalid payload', () => {
		const raw = {
			success: true,
			data: { id: 'u-1', secret: 123456789 }
		};

		let caught: unknown;
		try {
			parseApiResponse(userSchema, raw);
		} catch (error) {
			caught = error;
		}

		expect(caught).toBeInstanceOf(ResponseShapeError);
		if (caught instanceof ResponseShapeError) {
			expect(caught.code).toBe('RESPONSE_SHAPE');
			expect(caught.message).toContain(LOCAL_ERROR_MESSAGES.RESPONSE_SHAPE);
			expect(caught.message).toContain('data.secret');
			expect(caught.message).not.toContain('123456789');
		}
	});

	test('throws ResponseShapeError on invalid envelope', () => {
		expect(() => parseApiResponse(userSchema, { ok: true })).toThrow(ResponseShapeError);
	});
});

describe('parseApiResponseWithMeta', () => {
	test('parses valid list envelope with pagination meta', () => {
		const raw = {
			success: true,
			data: [{ id: 'u-1', secret: 'ok' }],
			meta: {
				pagination: { page: 1, per_page: 20, total_data: 1, total_pages: 1 }
			}
		};

		const result = parseApiResponseWithMeta(z.array(userSchema), raw);
		expect(result.data).toEqual([{ id: 'u-1', secret: 'ok' }]);
		expect(result.meta).toEqual({ page: 1, per_page: 20, total_data: 1, total_pages: 1 });
	});

	test('fails with ResponseShapeError when meta.pagination is missing', () => {
		const raw = {
			success: true,
			data: [{ id: 'u-1', secret: 'ok' }]
		};

		let caught: unknown;
		try {
			parseApiResponseWithMeta(z.array(userSchema), raw);
		} catch (error) {
			caught = error;
		}

		expect(caught).toBeInstanceOf(ResponseShapeError);
		if (caught instanceof ResponseShapeError) {
			expect(caught.message).toContain('meta.pagination');
		}
	});
});
