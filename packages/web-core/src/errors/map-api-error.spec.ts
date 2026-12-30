import { AxiosError, AxiosHeaders, CanceledError, type AxiosResponse } from 'axios';
import { describe, expect, test } from 'vitest';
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
import { mapApiError } from './map-api-error';

function makeAxiosError(
	status: number,
	body: unknown,
	headers: Record<string, string> = {}
): AxiosError {
	const response: AxiosResponse = {
		status,
		statusText: 'Error',
		headers: new AxiosHeaders(headers),
		config: { headers: new AxiosHeaders() },
		data: body
	};
	return new AxiosError('Request failed', `ERR_BAD_REQUEST`, response.config, undefined, response);
}

describe('mapApiError', () => {
	test('returns existing AppError as-is', () => {
		const existing = new ConflictError({
			code: 'EMAIL_TAKEN',
			message: 'Email sudah dipakai',
			status: 409
		});
		expect(mapApiError(existing)).toBe(existing);
	});

	test('maps axios CanceledError and AbortError to CANCELED', () => {
		const canceled = mapApiError(new CanceledError('aborted'));
		expect(canceled).toBeInstanceOf(AppError);
		expect(canceled.code).toBe('CANCELED');
		expect(canceled.status).toBeNull();

		const abortErr = new DOMException('The operation was aborted.', 'AbortError');
		const aborted = mapApiError(abortErr);
		expect(aborted).toBeInstanceOf(AppError);
		expect(aborted.code).toBe('CANCELED');
	});

	test('maps axios error without response to NetworkError with local text', () => {
		const err = new AxiosError('Network Error', 'ERR_NETWORK');
		const mapped = mapApiError(err);
		expect(mapped).toBeInstanceOf(NetworkError);
		expect(mapped.code).toBe('NETWORK_ERROR');
		expect(mapped.status).toBeNull();
		expect(mapped.message).toBe('Tidak bisa terhubung ke server. Periksa koneksi lalu coba lagi.');
	});

	test('maps VALIDATION_ERROR to ValidationError and normalizes fieldErrors', () => {
		const err = makeAxiosError(422, {
			success: false,
			data: null,
			error: {
				code: 'VALIDATION_ERROR',
				message: 'Data tidak valid',
				details: {
					name: 'wajib diisi',
					'items.0.unit_price': ['harus positif']
				}
			}
		});
		const mapped = mapApiError(err);
		expect(mapped).toBeInstanceOf(ValidationError);
		expect(mapped.code).toBe('VALIDATION_ERROR');
		expect(mapped.status).toBe(422);
		expect(mapped.message).toBe('Data tidak valid');
		if (mapped instanceof ValidationError) {
			expect(mapped.fieldErrors).toEqual({
				name: ['wajib diisi'],
				'items.0.unit_price': ['harus positif']
			});
		}
	});

	test('maps 422 non-VALIDATION_ERROR to UnprocessableError keeping backend message', () => {
		const err = makeAxiosError(422, {
			success: false,
			data: null,
			error: { code: 'CURRENT_PASSWORD_WRONG', message: 'Password saat ini salah' }
		});
		const mapped = mapApiError(err);
		expect(mapped).toBeInstanceOf(UnprocessableError);
		expect(mapped.code).toBe('CURRENT_PASSWORD_WRONG');
		expect(mapped.message).toBe('Password saat ini salah');
	});

	test('maps ACCOUNT_LOCKED (423) to LockedError with lockedUntil', () => {
		const err = makeAxiosError(423, {
			success: false,
			data: null,
			error: {
				code: 'ACCOUNT_LOCKED',
				message: 'Akun terkunci sementara',
				details: { locked_until: '2026-12-30T15:00:00Z' }
			}
		});
		const mapped = mapApiError(err);
		expect(mapped).toBeInstanceOf(LockedError);
		expect(mapped.code).toBe('ACCOUNT_LOCKED');
		expect(mapped.status).toBe(423);
		expect(mapped.message).toBe('Akun terkunci sementara');
		if (mapped instanceof LockedError) {
			expect(mapped.lockedUntil).toEqual(new Date('2026-12-30T15:00:00Z'));
		}
	});

	test('maps 401, 403, 404, 409 to their respective classes', () => {
		const cases: [number, string, string, new (...args: never[]) => AppError][] = [
			[401, 'UNAUTHENTICATED', 'Sesi tidak valid', UnauthorizedError],
			[403, 'FORBIDDEN', 'Akses ditolak', ForbiddenError],
			[404, 'NOT_FOUND', 'Data tidak ditemukan', NotFoundError],
			[409, 'CONFLICT_STALE', 'Data sudah diubah', ConflictError]
		];
		for (const [status, code, message, ExpectedClass] of cases) {
			const mapped = mapApiError(
				makeAxiosError(status, { success: false, data: null, error: { code, message } })
			);
			expect(mapped).toBeInstanceOf(ExpectedClass);
			expect(mapped.code).toBe(code);
			expect(mapped.status).toBe(status);
			expect(mapped.message).toBe(message);
		}
	});

	test('maps 500 and 503 to ServerError with local text and optional requestId', () => {
		const err500 = makeAxiosError(
			500,
			{ success: false, data: null, error: { code: 'INTERNAL_ERROR', message: 'panic' } },
			{ 'x-request-id': 'req-123' }
		);
		const mapped500 = mapApiError(err500);
		expect(mapped500).toBeInstanceOf(ServerError);
		expect(mapped500.message).toBe('Terjadi kesalahan di server. Coba lagi beberapa saat lagi.');
		if (mapped500 instanceof ServerError) {
			expect(mapped500.requestId).toBe('req-123');
		}

		const err503 = makeAxiosError(503, {
			success: false,
			data: null,
			error: { code: 'NOT_READY', message: 'db down' }
		});
		const mapped503 = mapApiError(err503);
		expect(mapped503).toBeInstanceOf(ServerError);
		expect(mapped503.code).toBe('NOT_READY');
		expect(mapped503.message).toBe('Terjadi kesalahan di server. Coba lagi beberapa saat lagi.');
		if (mapped503 instanceof ServerError) {
			expect(mapped503.requestId).toBeNull();
		}
	});

	test('maps 429 to AppError with local rate limit text', () => {
		const err = makeAxiosError(429, {
			success: false,
			data: null,
			error: { code: 'RATE_LIMITED', message: 'Too many requests' }
		});
		const mapped = mapApiError(err);
		expect(mapped).toBeInstanceOf(AppError);
		expect(mapped.code).toBe('RATE_LIMITED');
		expect(mapped.status).toBe(429);
		expect(mapped.message).toBe('Terlalu banyak permintaan. Coba lagi sebentar lagi.');
	});

	test('maps 400 and 413 to AppError keeping backend code and message', () => {
		const err400 = makeAxiosError(400, {
			success: false,
			data: null,
			error: { code: 'INVALID_BODY', message: 'Format JSON tidak valid' }
		});
		const mapped400 = mapApiError(err400);
		expect(mapped400).toBeInstanceOf(AppError);
		expect(mapped400.code).toBe('INVALID_BODY');
		expect(mapped400.message).toBe('Format JSON tidak valid');

		const err413 = makeAxiosError(413, {
			success: false,
			data: null,
			error: { code: 'HTTP_413', message: 'Ukuran permintaan terlalu besar' }
		});
		const mapped413 = mapApiError(err413);
		expect(mapped413).toBeInstanceOf(AppError);
		expect(mapped413.code).toBe('HTTP_413');
		expect(mapped413.message).toBe('Ukuran permintaan terlalu besar');
	});

	test('maps non-axios errors (string, plain Error) to UNKNOWN_ERROR with local text', () => {
		const fromString = mapApiError('boom');
		expect(fromString).toBeInstanceOf(AppError);
		expect(fromString.code).toBe('UNKNOWN_ERROR');
		expect(fromString.status).toBeNull();
		expect(fromString.message).toBe('Terjadi kesalahan yang tidak terduga. Coba lagi.');

		const fromError = mapApiError(new TypeError('cannot read property'));
		expect(fromError).toBeInstanceOf(AppError);
		expect(fromError.code).toBe('UNKNOWN_ERROR');
		expect(fromError.message).toBe('Terjadi kesalahan yang tidak terduga. Coba lagi.');
	});
});
