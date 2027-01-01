import { AppError } from '@seduhan/web-core';
import { QueryClient } from '@tanstack/svelte-query';

const STALE_TIME_MS = 30_000;

function isClientError(error: unknown): boolean {
	return (
		error instanceof AppError && error.status !== null && error.status >= 400 && error.status < 500
	);
}

/** One retry for transient failures; a 4xx will not change by asking again. */
export function shouldRetryQuery(failureCount: number, error: unknown): boolean {
	return failureCount < 1 && !isClientError(error);
}

export function createQueryClient(): QueryClient {
	return new QueryClient({
		defaultOptions: { queries: { staleTime: STALE_TIME_MS, retry: shouldRetryQuery } }
	});
}

export const queryClient = createQueryClient();
