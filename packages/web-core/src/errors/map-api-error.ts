import axios from 'axios';
import { errorEnvelopeDto } from '../api/envelope.dto';
import {
	AppError,
	ConflictError,
	ForbiddenError,
	LockedError,
	NetworkError,
	NotFoundError,
	ServerError,
	UnauthorizedError,
	UnprocessableError,
	ValidationError
} from './app-error';

export const LOCAL_ERROR_MESSAGES = {
	NETWORK_ERROR: 'Tidak bisa terhubung ke server. Periksa koneksi lalu coba lagi.',
	RESPONSE_SHAPE: 'Respons server tidak sesuai. Hubungi admin.',
	SERVER_ERROR: 'Terjadi kesalahan di server. Coba lagi beberapa saat lagi.',
	RATE_LIMITED: 'Terlalu banyak permintaan. Coba lagi sebentar lagi.',
	UNKNOWN_ERROR: 'Terjadi kesalahan yang tidak terduga. Coba lagi.'
} as const;

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function normalizeFieldErrors(details: unknown): Record<string, string[]> {
	if (!isRecord(details)) return {};
	const result: Record<string, string[]> = {};
	for (const [key, value] of Object.entries(details)) {
		if (typeof value === 'string') {
			result[key] = [value];
		} else if (Array.isArray(value)) {
			const messages = value.filter((item): item is string => typeof item === 'string');
			if (messages.length > 0) {
				result[key] = messages;
			}
		}
	}
	return result;
}

function parseLockedUntil(details: unknown): Date | null {
	if (!isRecord(details) || typeof details.locked_until !== 'string') {
		return null;
	}
	const parsed = new Date(details.locked_until);
	return Number.isNaN(parsed.getTime()) ? null : parsed;
}

function extractRequestId(headers: unknown): string | null {
	if (!isRecord(headers)) return null;
	const value = headers['x-request-id'];
	if (typeof value === 'string' && value.length > 0) {
		return value;
	}
	if (Array.isArray(value) && typeof value[0] === 'string' && value[0].length > 0) {
		return value[0];
	}
	return null;
}

function isAbortOrCancel(error: unknown): boolean {
	if (axios.isCancel(error)) return true;
	if (axios.isAxiosError(error) && error.code === 'ERR_CANCELED') return true;
	if (error instanceof Error && error.name === 'AbortError') return true;
	if (
		typeof DOMException !== 'undefined' &&
		error instanceof DOMException &&
		error.name === 'AbortError'
	) {
		return true;
	}
	return false;
}

export function mapApiError(error: unknown): AppError {
	if (error instanceof AppError) {
		return error;
	}

	if (isAbortOrCancel(error)) {
		return new AppError({
			code: 'CANCELED',
			message: 'Permintaan dibatalkan.',
			status: null,
			details: null,
			cause: error
		});
	}

	if (!axios.isAxiosError(error)) {
		return new AppError({
			code: 'UNKNOWN_ERROR',
			message: LOCAL_ERROR_MESSAGES.UNKNOWN_ERROR,
			status: null,
			details: null,
			cause: error
		});
	}

	if (!error.response) {
		return new NetworkError({
			code: 'NETWORK_ERROR',
			message: LOCAL_ERROR_MESSAGES.NETWORK_ERROR,
			status: null,
			details: null,
			cause: error
		});
	}

	const status = error.response.status;
	const rawData: unknown = error.response.data;
	const headers: unknown = error.response.headers;
	const parsed = errorEnvelopeDto.safeParse(rawData);
	const apiError = parsed.success ? parsed.data.error : null;

	const code = apiError?.code ?? `HTTP_${status}`;
	const backendMessage = apiError?.message ?? error.message;
	const details = apiError?.details ?? null;

	if (code === 'VALIDATION_ERROR') {
		return new ValidationError({
			code,
			message: backendMessage,
			status,
			details,
			fieldErrors: normalizeFieldErrors(details),
			cause: error
		});
	}

	if (code === 'ACCOUNT_LOCKED') {
		return new LockedError({
			code,
			message: backendMessage,
			status,
			details,
			lockedUntil: parseLockedUntil(details),
			cause: error
		});
	}

	if (status === 401) {
		return new UnauthorizedError({ code, message: backendMessage, status, details, cause: error });
	}
	if (status === 403) {
		return new ForbiddenError({ code, message: backendMessage, status, details, cause: error });
	}
	if (status === 404) {
		return new NotFoundError({ code, message: backendMessage, status, details, cause: error });
	}
	if (status === 409) {
		return new ConflictError({ code, message: backendMessage, status, details, cause: error });
	}
	if (status === 422) {
		return new UnprocessableError({ code, message: backendMessage, status, details, cause: error });
	}
	if (status >= 500 && status <= 599) {
		return new ServerError({
			code,
			message: LOCAL_ERROR_MESSAGES.SERVER_ERROR,
			status,
			details,
			requestId: extractRequestId(headers),
			cause: error
		});
	}
	if (status === 429) {
		return new AppError({
			code,
			message: LOCAL_ERROR_MESSAGES.RATE_LIMITED,
			status,
			details,
			cause: error
		});
	}

	return new AppError({
		code,
		message: backendMessage,
		status,
		details,
		cause: error
	});
}
