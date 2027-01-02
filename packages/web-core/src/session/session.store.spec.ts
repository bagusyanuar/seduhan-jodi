import { describe, expect, it } from 'vitest';
import { ConflictError, NetworkError, ServerError, UnauthorizedError } from '../errors/app-error';
import { err, ok } from '../result';
import { createFakeAuthRepository } from '../testing/fake-auth-repository';
import { createFakeRefresher } from '../testing/fake-refresher';
import type { SessionProfile } from './me.mapper';
import { createSessionStore } from './session.store.svelte';

const PROFILE: SessionProfile = {
	user: {
		id: '0195a1b2-0000-7000-8000-000000000001',
		name: 'Siti Rahma',
		username: 'siti',
		email: 'siti@yuli.id',
		mustChangePassword: false
	},
	company: {
		id: '0195a1b2-0000-7000-8000-000000000002',
		name: 'PT Yuli Distribusi'
	},
	isOwner: false,
	permissions: new Set(['org.user.view'])
};

describe('SessionStore', () => {
	it('deduplicates concurrent init() calls into one refresh and one getMe()', async () => {
		let resolveRefresh!: (
			value: ReturnType<
				typeof ok<{ access_token: string; token_type: 'Bearer'; expires_in: number }>
			>
		) => void;
		const refresher = createFakeRefresher([
			() =>
				new Promise((resolve) => {
					resolveRefresh = resolve;
				})
		]);
		const repository = createFakeAuthRepository({ meResults: [ok(PROFILE)] });
		const store = createSessionStore({ refresher, repository });

		const p1 = store.init();
		const p2 = store.init();
		resolveRefresh(ok({ access_token: 'tok-1', token_type: 'Bearer', expires_in: 900 }));

		const [s1, s2] = await Promise.all([p1, p2]);
		expect(s1).toBe('authenticated');
		expect(s2).toBe('authenticated');
		expect(refresher.calls).toBe(1);
		expect(repository.getMeCalls).toBe(1);
	});

	it('becomes anonymous without calling getMe() when refresh fails with SESSION_INVALID', async () => {
		const refresher = createFakeRefresher([
			err(new UnauthorizedError({ code: 'SESSION_INVALID', message: 'Invalid', status: 401 }))
		]);
		const repository = createFakeAuthRepository();
		const store = createSessionStore({ refresher, repository });

		const status = await store.init();
		expect(status).toBe('anonymous');
		expect(store.status).toBe('anonymous');
		expect(store.profile).toBeNull();
		expect(store.bootError).toBeNull();
		expect(repository.getMeCalls).toBe(0);
	});

	it('becomes anonymous without calling getMe() when refresh fails with REFRESH_SUPERSEDED', async () => {
		const refresher = createFakeRefresher([
			err(new ConflictError({ code: 'REFRESH_SUPERSEDED', message: 'Superseded', status: 409 }))
		]);
		const repository = createFakeAuthRepository();
		const store = createSessionStore({ refresher, repository });

		const status = await store.init();
		expect(status).toBe('anonymous');
		expect(store.status).toBe('anonymous');
		expect(store.accessToken).toBeNull();
		expect(store.profile).toBeNull();
		expect(store.bootError).toBeNull();
		expect(repository.getMeCalls).toBe(0);
	});

	it('stores accessToken from refresh and sets authenticated profile when both succeed', async () => {
		const refresher = createFakeRefresher([
			ok({ access_token: 'fresh-tok', token_type: 'Bearer', expires_in: 900 })
		]);
		let tokenDuringGetMe: string | null = null;
		const repository = createFakeAuthRepository();
		const store = createSessionStore({
			refresher,
			repository: {
				async getMe() {
					tokenDuringGetMe = store.accessToken;
					return repository.getMe();
				},
				logout: () => repository.logout()
			}
		});
		repository.pushMeResult(ok(PROFILE));

		const status = await store.init();
		expect(status).toBe('authenticated');
		expect(tokenDuringGetMe).toBe('fresh-tok');
		expect(store.accessToken).toBe('fresh-tok');
		expect(store.profile).toEqual(PROFILE);
		expect(store.bootError).toBeNull();
	});

	it('becomes anonymous when getMe() fails with 401', async () => {
		const refresher = createFakeRefresher([
			ok({ access_token: 'tok-401', token_type: 'Bearer', expires_in: 900 })
		]);
		const repository = createFakeAuthRepository({
			meResults: [
				err(new UnauthorizedError({ code: 'UNAUTHENTICATED', message: '401', status: 401 }))
			]
		});
		const store = createSessionStore({ refresher, repository });

		const status = await store.init();
		expect(status).toBe('anonymous');
		expect(store.accessToken).toBeNull();
		expect(store.profile).toBeNull();
		expect(store.bootError).toBeNull();
	});

	it('stays unknown with bootError on network/5xx error and recovers via retryInit()', async () => {
		const networkErr = new NetworkError({
			code: 'NETWORK_ERROR',
			message: 'Offline',
			status: null
		});
		const refresher = createFakeRefresher([
			err(networkErr),
			ok({ access_token: 'tok-retry', token_type: 'Bearer', expires_in: 900 })
		]);
		const repository = createFakeAuthRepository({
			meResults: [
				err(
					new ServerError({
						code: 'INTERNAL_ERROR',
						message: '500',
						status: 500,
						requestId: 'req-1'
					})
				),
				ok(PROFILE)
			]
		});
		const store = createSessionStore({ refresher, repository });

		expect(await store.init()).toBe('unknown');
		expect(store.status).toBe('unknown');
		expect(store.bootError).toBe(networkErr);

		// Second init() hits getMe() 500
		expect(await store.retryInit()).toBe('unknown');
		expect(store.bootError).toBeInstanceOf(ServerError);

		// Third try succeeds
		refresher.pushResult(ok({ access_token: 'tok-ok', token_type: 'Bearer', expires_in: 900 }));
		expect(await store.retryInit()).toBe('authenticated');
		expect(store.bootError).toBeNull();
		expect(store.profile).toEqual(PROFILE);
	});

	it('returns status immediately without requests after signIn, signOut, or end', async () => {
		const refresher = createFakeRefresher();
		const repository = createFakeAuthRepository({ meResults: [ok(PROFILE)] });
		const store = createSessionStore({ refresher, repository });

		const signInRes = await store.signIn('login-tok');
		expect(signInRes.success).toBe(true);
		expect(await store.init()).toBe('authenticated');
		expect(refresher.calls).toBe(0);
		expect(repository.getMeCalls).toBe(1);

		await store.signOut();
		expect(store.status).toBe('anonymous');
		expect(await store.init()).toBe('anonymous');
		expect(refresher.calls).toBe(0);

		const store2 = createSessionStore({ refresher, repository });
		store2.end();
		expect(store2.status).toBe('anonymous');
		expect(await store2.init()).toBe('anonymous');
		expect(refresher.calls).toBe(0);
	});

	it('setAccessToken changes only accessToken and never status or profile', async () => {
		const refresher = createFakeRefresher();
		const repository = createFakeAuthRepository({ meResults: [ok(PROFILE)] });
		const store = createSessionStore({ refresher, repository });

		store.setAccessToken('before-auth');
		expect(store.accessToken).toBe('before-auth');
		expect(store.status).toBe('unknown');
		expect(store.profile).toBeNull();

		await store.signIn('tok-1');
		store.setAccessToken(null);
		expect(store.accessToken).toBeNull();
		expect(store.status).toBe('authenticated');
		expect(store.profile).toEqual(PROFILE);
	});

	it('signOut() ends anonymous even when logout() fails', async () => {
		const refresher = createFakeRefresher();
		const repository = createFakeAuthRepository({
			meResults: [ok(PROFILE)],
			logoutResults: [
				err(new NetworkError({ code: 'NETWORK_ERROR', message: 'Offline', status: null }))
			]
		});
		const store = createSessionStore({ refresher, repository });

		await store.signIn('tok-1');
		await store.signOut();
		expect(store.status).toBe('anonymous');
		expect(store.accessToken).toBeNull();
		expect(store.profile).toBeNull();
		expect(repository.logoutCalls).toBe(1);
	});

	it('discards in-flight init() result if end() is called before refresh settles', async () => {
		let resolveRefresh!: (
			value: ReturnType<
				typeof ok<{ access_token: string; token_type: 'Bearer'; expires_in: number }>
			>
		) => void;
		const refresher = createFakeRefresher([
			() =>
				new Promise((resolve) => {
					resolveRefresh = resolve;
				})
		]);
		const repository = createFakeAuthRepository({ meResults: [ok(PROFILE)] });
		const store = createSessionStore({ refresher, repository });

		const initPromise = store.init();
		store.end();
		resolveRefresh(ok({ access_token: 'stale-tok', token_type: 'Bearer', expires_in: 900 }));

		const status = await initPromise;
		expect(status).toBe('anonymous');
		expect(store.status).toBe('anonymous');
		expect(store.accessToken).toBeNull();
		expect(store.profile).toBeNull();
		expect(repository.getMeCalls).toBe(0);
	});

	it('clears accessToken when getMe() fails during signIn()', async () => {
		const refresher = createFakeRefresher();
		const repository = createFakeAuthRepository({
			meResults: [
				err(new UnauthorizedError({ code: 'UNAUTHENTICATED', message: '401', status: 401 }))
			]
		});
		const store = createSessionStore({ refresher, repository });

		const result = await store.signIn('bad-tok');
		expect(result.success).toBe(false);
		expect(store.accessToken).toBeNull();
		expect(store.status).toBe('unknown');
		expect(store.profile).toBeNull();
	});

	it('reloadProfile() replaces profile on success while authenticated', async () => {
		const updatedProfile: SessionProfile = {
			...PROFILE,
			user: { ...PROFILE.user, name: 'Siti Updated', mustChangePassword: true }
		};
		const refresher = createFakeRefresher();
		const repository = createFakeAuthRepository({
			meResults: [ok(PROFILE), ok(updatedProfile)]
		});
		const store = createSessionStore({ refresher, repository });

		await store.signIn('tok-1');
		const result = await store.reloadProfile();

		expect(result.success).toBe(true);
		expect(store.profile).toEqual(updatedProfile);
		expect(store.accessToken).toBe('tok-1');
		expect(store.status).toBe('authenticated');
	});

	it('reloadProfile() keeps old profile and token on failure', async () => {
		const networkErr = new NetworkError({
			code: 'NETWORK_ERROR',
			message: 'Offline',
			status: null
		});
		const refresher = createFakeRefresher();
		const repository = createFakeAuthRepository({
			meResults: [ok(PROFILE), err(networkErr)]
		});
		const store = createSessionStore({ refresher, repository });

		await store.signIn('tok-1');
		const result = await store.reloadProfile();

		expect(result.success).toBe(false);
		expect(store.profile).toEqual(PROFILE);
		expect(store.accessToken).toBe('tok-1');
		expect(store.status).toBe('authenticated');
	});

	it('reloadProfile() discards result if signOut happens during the call', async () => {
		const updatedProfile: SessionProfile = {
			...PROFILE,
			user: { ...PROFILE.user, name: 'Stale' }
		};
		let resolveMe!: (value: ReturnType<typeof ok<SessionProfile>>) => void;
		const refresher = createFakeRefresher();
		const baseRepo = createFakeAuthRepository({ meResults: [ok(PROFILE)] });
		let callCount = 0;
		const store = createSessionStore({
			refresher,
			repository: {
				getMe() {
					callCount += 1;
					if (callCount === 1) return baseRepo.getMe();
					return new Promise((resolve) => {
						resolveMe = resolve;
					});
				},
				logout: () => baseRepo.logout()
			}
		});

		await store.signIn('tok-1');
		const reloadPromise = store.reloadProfile();
		await store.signOut();
		resolveMe(ok(updatedProfile));

		const result = await reloadPromise;
		expect(result.success).toBe(false);
		expect(store.status).toBe('anonymous');
		expect(store.profile).toBeNull();
		expect(store.accessToken).toBeNull();
	});
});
