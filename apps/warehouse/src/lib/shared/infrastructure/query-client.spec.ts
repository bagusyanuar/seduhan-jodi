import { AppError, NetworkError, ServerError } from '@seduhan/web-core';
import { describe, expect, it } from 'vitest';
import { createQueryClient, shouldRetryQuery } from './query-client';

function appError(status: number | null): AppError {
	return new AppError({ code: 'X', message: 'x', status });
}

describe('shouldRetryQuery', () => {
	it('retries a network error once', () => {
		const error = new NetworkError({ code: 'NETWORK_ERROR', message: 'offline' });
		expect(shouldRetryQuery(0, error)).toBe(true);
		expect(shouldRetryQuery(1, error)).toBe(false);
	});

	it('retries a 5xx once', () => {
		expect(
			shouldRetryQuery(0, new ServerError({ code: 'INTERNAL', message: 'x', status: 500 }))
		).toBe(true);
	});

	it('does not retry a 4xx', () => {
		expect(shouldRetryQuery(0, appError(404))).toBe(false);
		expect(shouldRetryQuery(0, appError(422))).toBe(false);
	});
});

describe('createQueryClient', () => {
	it('keeps data fresh for 30 seconds', () => {
		expect(createQueryClient().getDefaultOptions().queries?.staleTime).toBe(30_000);
	});
});
