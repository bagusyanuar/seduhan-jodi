import { afterEach, describe, expect, test, vi } from 'vitest';
import { ConflictError, ForbiddenError, UnauthorizedError } from '../errors/app-error';
import { createFakeAdapter, createFakeLocks, type FakeRouteHandler } from '../testing';
import { createApiClient } from './client';

function okEnvelope(data: unknown) {
	return { status: 200, data: { success: true, data } };
}

function errorEnvelope(status: number, code: string, message = 'Error') {
	return { status, data: { success: false, data: null, error: { code, message } } };
}

function setupClient(
	routes: Record<string, FakeRouteHandler>,
	initialToken: string | null = 'old-token'
) {
	let token = initialToken;
	const onSessionEnded = vi.fn();
	const onPasswordChangeRequired = vi.fn();
	const fake = createFakeAdapter(routes);

	const client = createApiClient({
		baseURL: 'http://localhost:8080/api/v1',
		getAccessToken: () => token,
		setAccessToken: (next) => {
			token = next;
		},
		onSessionEnded,
		onPasswordChangeRequired
	});
	client.http.defaults.adapter = fake.adapter;

	return {
		client,
		fake,
		getToken: () => token,
		setToken: (next: string | null) => {
			token = next;
		},
		onSessionEnded,
		onPasswordChangeRequired
	};
}

describe('createApiClient & refresh flow', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.useRealTimers();
	});

	test('two concurrent 401 requests trigger one POST /auth/refresh and both retry with new token', async () => {
		const { client, fake, onSessionEnded } = setupClient({
			'GET /users': (config) => {
				if (config.headers.get('Authorization') === 'Bearer new-token') {
					return okEnvelope({ ok: true });
				}
				return errorEnvelope(401, 'UNAUTHENTICATED', 'Token kedaluwarsa');
			},
			'POST /auth/refresh': async () => {
				await Promise.resolve();
				return okEnvelope({ access_token: 'new-token', token_type: 'Bearer', expires_in: 900 });
			}
		});

		const [res1, res2] = await Promise.all([
			client.http.get<{ data: { ok: boolean } }>('/users'),
			client.http.get<{ data: { ok: boolean } }>('/users')
		]);

		expect(res1.data.data).toEqual({ ok: true });
		expect(res2.data.data).toEqual({ ok: true });
		const refreshCalls = fake.requests.filter((r) => r.url === '/auth/refresh');
		expect(refreshCalls).toHaveLength(1);
		expect(onSessionEnded).not.toHaveBeenCalled();
	});

	test('first refresh 409 REFRESH_SUPERSEDED waits 250 ms inside the lock and retries once, then succeeds', async () => {
		vi.useFakeTimers();
		const locks = createFakeLocks();
		vi.stubGlobal('navigator', { locks });
		let refreshAttempt = 0;

		const { client: clientA, fake: fakeA } = setupClient({
			'GET /users': (config) => {
				if (config.headers.get('Authorization') === 'Bearer rotated-token') {
					return okEnvelope({ ok: true });
				}
				return errorEnvelope(401, 'UNAUTHENTICATED');
			},
			'POST /auth/refresh': () => {
				refreshAttempt += 1;
				if (refreshAttempt === 1) {
					return errorEnvelope(409, 'REFRESH_SUPERSEDED');
				}
				if (refreshAttempt === 2) {
					return okEnvelope({
						access_token: 'rotated-token',
						token_type: 'Bearer',
						expires_in: 900
					});
				}
				return okEnvelope({ access_token: 'tab-b-token', token_type: 'Bearer', expires_in: 900 });
			}
		});

		const { client: clientB, fake: fakeB } = setupClient({
			'GET /users': (config) => {
				if (config.headers.get('Authorization') === 'Bearer tab-b-token') {
					return okEnvelope({ ok: true });
				}
				return errorEnvelope(401, 'UNAUTHENTICATED');
			},
			'POST /auth/refresh': () => {
				refreshAttempt += 1;
				return okEnvelope({ access_token: 'tab-b-token', token_type: 'Bearer', expires_in: 900 });
			}
		});

		const promiseA = clientA.http.get<{ data: { ok: boolean } }>('/users');
		await vi.advanceTimersByTimeAsync(0);
		const promiseB = clientB.http.get<{ data: { ok: boolean } }>('/users');

		// At 249 ms: still waiting inside the lock, no second refresh from A and no refresh from B yet
		await vi.advanceTimersByTimeAsync(249);
		expect(fakeA.requests.filter((r) => r.url === '/auth/refresh')).toHaveLength(1);
		expect(fakeB.requests.filter((r) => r.url === '/auth/refresh')).toHaveLength(0);

		// At 250 ms: A retries inside the lock and succeeds, then releases lock so B refreshes
		await vi.advanceTimersByTimeAsync(1);
		const [resA, resB] = await Promise.all([promiseA, promiseB]);

		expect(resA.data.data).toEqual({ ok: true });
		expect(resB.data.data).toEqual({ ok: true });
		expect(fakeA.requests.filter((r) => r.url === '/auth/refresh')).toHaveLength(2);
		expect(fakeB.requests.filter((r) => r.url === '/auth/refresh')).toHaveLength(1);
	});

	test('409 REFRESH_SUPERSEDED twice calls setAccessToken(null) then onSessionEnded(refresh_superseded) and fails with ConflictError', async () => {
		vi.useFakeTimers();

		const { client, getToken, onSessionEnded } = setupClient({
			'GET /users': () => errorEnvelope(401, 'UNAUTHENTICATED'),
			'POST /auth/refresh': () => errorEnvelope(409, 'REFRESH_SUPERSEDED', 'Token digantikan')
		});

		const assertion = expect(client.http.get('/users')).rejects.toBeInstanceOf(ConflictError);
		await vi.advanceTimersByTimeAsync(250);
		await assertion;

		expect(getToken()).toBeNull();
		expect(onSessionEnded).toHaveBeenCalledTimes(1);
		expect(onSessionEnded).toHaveBeenCalledWith('refresh_superseded');
	});

	test('401 SESSION_INVALID on refresh calls onSessionEnded(session_invalid) and fails with UnauthorizedError', async () => {
		const { client, getToken, onSessionEnded } = setupClient({
			'GET /users': () => errorEnvelope(401, 'UNAUTHENTICATED'),
			'POST /auth/refresh': () => errorEnvelope(401, 'SESSION_INVALID', 'Sesi berakhir')
		});

		await expect(client.http.get('/users')).rejects.toBeInstanceOf(UnauthorizedError);
		expect(getToken()).toBeNull();
		expect(onSessionEnded).toHaveBeenCalledWith('session_invalid');
	});

	test('direct refresh() answered 401 SESSION_INVALID returns err Result and does not call onSessionEnded', async () => {
		const { client, onSessionEnded } = setupClient(
			{
				'POST /auth/refresh': () => errorEnvelope(401, 'SESSION_INVALID', 'Sesi tidak ada')
			},
			null
		);

		const res = await client.refresh();
		expect(res.success).toBe(false);
		if (!res.success) {
			expect(res.error).toBeInstanceOf(UnauthorizedError);
			expect(res.error.code).toBe('SESSION_INVALID');
		}
		expect(onSessionEnded).not.toHaveBeenCalled();
	});

	test('request gets 401 while getAccessToken() is null fails with UnauthorizedError without calling refresh', async () => {
		const { client, fake, onSessionEnded } = setupClient(
			{
				'GET /users': () => errorEnvelope(401, 'UNAUTHENTICATED')
			},
			null
		);

		await expect(client.http.get('/users')).rejects.toBeInstanceOf(UnauthorizedError);
		expect(fake.requests.filter((r) => r.url === '/auth/refresh')).toHaveLength(0);
		expect(onSessionEnded).not.toHaveBeenCalled();
	});

	test('token changed during request retries with the new token without calling refresh', async () => {
		let setTokenFn: (t: string | null) => void = () => {};
		const ctx = setupClient({
			'GET /users': (config) => {
				if (config.headers.get('Authorization') === 'Bearer fresh-token') {
					return okEnvelope({ ok: true });
				}
				// Simulate another tab/call updating the token while request was in flight
				setTokenFn('fresh-token');
				return errorEnvelope(401, 'UNAUTHENTICATED');
			}
		});
		setTokenFn = ctx.setToken;

		const res = await ctx.client.http.get<{ data: { ok: boolean } }>('/users');
		expect(res.data.data).toEqual({ ok: true });
		expect(ctx.fake.requests.filter((r) => r.url === '/auth/refresh')).toHaveLength(0);
	});

	test('retried request getting 401 again fails without a second refresh', async () => {
		const { client, fake } = setupClient({
			'GET /users': () => errorEnvelope(401, 'UNAUTHENTICATED'),
			'POST /auth/refresh': () =>
				okEnvelope({ access_token: 'new-token', token_type: 'Bearer', expires_in: 900 })
		});

		await expect(client.http.get('/users')).rejects.toBeInstanceOf(UnauthorizedError);
		expect(fake.requests.filter((r) => r.url === '/auth/refresh')).toHaveLength(1);
		expect(fake.requests.filter((r) => r.url === '/users')).toHaveLength(2);
	});

	test('401 from /auth/login or 401 with INVALID_CREDENTIALS does not trigger refresh', async () => {
		const { client, fake } = setupClient({
			'POST /auth/login': () => errorEnvelope(401, 'INVALID_CREDENTIALS', 'Salah'),
			'GET /users': () => errorEnvelope(401, 'INVALID_CREDENTIALS', 'Salah')
		});

		await expect(client.http.post('/auth/login', {})).rejects.toBeInstanceOf(UnauthorizedError);
		await expect(client.http.get('/users')).rejects.toBeInstanceOf(UnauthorizedError);
		expect(fake.requests.filter((r) => r.url === '/auth/refresh')).toHaveLength(0);
	});

	test('403 ORIGIN_NOT_ALLOWED on refresh fails waiting requests with ForbiddenError and does not end session', async () => {
		const { client, getToken, onSessionEnded } = setupClient({
			'GET /users': () => errorEnvelope(401, 'UNAUTHENTICATED'),
			'POST /auth/refresh': () => errorEnvelope(403, 'ORIGIN_NOT_ALLOWED', 'Origin ditolak')
		});

		await expect(client.http.get('/users')).rejects.toBeInstanceOf(ForbiddenError);
		expect(getToken()).toBe('old-token');
		expect(onSessionEnded).not.toHaveBeenCalled();
	});

	test('403 PASSWORD_CHANGE_REQUIRED calls onPasswordChangeRequired', async () => {
		const { client, onPasswordChangeRequired } = setupClient({
			'GET /users': () => errorEnvelope(403, 'PASSWORD_CHANGE_REQUIRED', 'Ganti password')
		});

		await expect(client.http.get('/users')).rejects.toBeInstanceOf(ForbiddenError);
		expect(onPasswordChangeRequired).toHaveBeenCalledTimes(1);
	});

	test('two clients sharing one fake lock serialize refresh with rotated cookie and total two refreshes (multi-tab)', async () => {
		const locks = createFakeLocks();
		vi.stubGlobal('navigator', { locks });

		let cookieGeneration = 1;
		let totalRefreshCalls = 0;
		let tokenA: string | null = 'old-a';
		let tokenB: string | null = 'old-b';

		const makeTabAdapter = (tabName: string) =>
			createFakeAdapter({
				'GET /users': (config) => {
					const auth = config.headers.get('Authorization');
					if (auth === 'Bearer token-gen-2' || auth === 'Bearer token-gen-3') {
						return okEnvelope({ tab: tabName });
					}
					return errorEnvelope(401, 'UNAUTHENTICATED');
				},
				'POST /auth/refresh': async () => {
					totalRefreshCalls += 1;
					const seenGeneration = cookieGeneration;
					await new Promise((resolve) => setTimeout(resolve, 10));
					if (seenGeneration !== cookieGeneration) {
						return errorEnvelope(409, 'REFRESH_SUPERSEDED', 'Token digantikan');
					}
					cookieGeneration += 1;
					return okEnvelope({
						access_token: `token-gen-${cookieGeneration}`,
						token_type: 'Bearer',
						expires_in: 900
					});
				}
			});

		const fakeA = makeTabAdapter('A');
		const fakeB = makeTabAdapter('B');

		const clientA = createApiClient({
			baseURL: 'http://localhost:8080/api/v1',
			getAccessToken: () => tokenA,
			setAccessToken: (t) => {
				tokenA = t;
			},
			onSessionEnded: vi.fn()
		});
		clientA.http.defaults.adapter = fakeA.adapter;

		const clientB = createApiClient({
			baseURL: 'http://localhost:8080/api/v1',
			getAccessToken: () => tokenB,
			setAccessToken: (t) => {
				tokenB = t;
			},
			onSessionEnded: vi.fn()
		});
		clientB.http.defaults.adapter = fakeB.adapter;

		const [resA, resB] = await Promise.all([
			clientA.http.get<{ data: { tab: string } }>('/users'),
			clientB.http.get<{ data: { tab: string } }>('/users')
		]);

		expect(resA.data.data).toEqual({ tab: 'A' });
		expect(resB.data.data).toEqual({ tab: 'B' });
		expect(locks.acquireCount).toBe(2);
		expect(totalRefreshCalls).toBe(2);
		expect(tokenA).toBe('token-gen-2');
		expect(tokenB).toBe('token-gen-3');
	});

	test('direct refresh() catches Web Lock rejection and returns err Result without throwing', async () => {
		vi.stubGlobal('navigator', {
			locks: {
				request: () => Promise.reject(new DOMException('Aborted', 'AbortError'))
			}
		});

		const { client } = setupClient({}, null);
		const res = await client.refresh();

		expect(res.success).toBe(false);
		if (!res.success) {
			expect(res.error.code).toBe('CANCELED');
		}
	});

	test('without navigator.locks refresh still works', async () => {
		vi.stubGlobal('navigator', {});

		const { client, getToken } = setupClient({
			'GET /users': (config) => {
				if (config.headers.get('Authorization') === 'Bearer new-token') {
					return okEnvelope({ ok: true });
				}
				return errorEnvelope(401, 'UNAUTHENTICATED');
			},
			'POST /auth/refresh': () =>
				okEnvelope({ access_token: 'new-token', token_type: 'Bearer', expires_in: 900 })
		});

		const res = await client.http.get<{ data: { ok: boolean } }>('/users');
		expect(res.data.data).toEqual({ ok: true });
		expect(getToken()).toBe('new-token');
	});

	test('every request has withCredentials: true and Bearer header when token exists', async () => {
		const { client, fake, setToken } = setupClient(
			{
				'GET /ping': () => okEnvelope({ pong: true })
			},
			'abc-123'
		);

		await client.http.get('/ping');
		setToken(null);
		await client.http.get('/ping');

		expect(fake.requests[0]?.withCredentials).toBe(true);
		expect(fake.requests[0]?.authorization).toBe('Bearer abc-123');
		expect(fake.requests[1]?.withCredentials).toBe(true);
		expect(fake.requests[1]?.authorization).toBeUndefined();
	});
});
