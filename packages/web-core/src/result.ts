import type { AppError } from './errors/app-error';

export type Result<T> = { success: true; data: T } | { success: false; error: AppError };

export function ok<T>(data: T): Result<T> {
	return { success: true, data };
}

export function err(error: AppError): Result<never> {
	return { success: false, error };
}
