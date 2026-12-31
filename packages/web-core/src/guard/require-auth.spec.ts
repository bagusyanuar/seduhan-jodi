import { describe, expect, it } from 'vitest';
import { NetworkError, UnauthorizedError } from '../errors/app-error';
import { err, ok } from '../result';
import type { SessionProfile } from '../session/me.mapper';
import { createSessionStore } from '../session/session.store.svelte';
import { createFakeAuthRepository } from '../testing/fake-auth-repository';
import { createFakeRefresher } from '../testing/fake-refresher';
import { redirectIfAuthenticated, requireAuth } from './require-auth';

const PROFILE: SessionProfile = {
	user: {
		id: '0195a1b2-0000-7000-8000-000000000001',
		name: 'Admin',
		username: 'admin',
		email: null,
		mustChangePassword: false
	},
	company: {
		id: '0195a1b2-0000-7000-8000-000000000002',
		name: 'PT Yuli'
	},
	isOwner: false,
	permissions: new Set()
};

describe('requireAuth', () => {
	it('redirects anonymous visitor to /login with encoded redirectTo', async () => {
		const refresher = createFakeRefresher([
			err(new UnauthorizedError({ code: 'SESSION_INVALID', message: '401', status: 401 }))
		]);
		const store = createSessionStore({ refresher, repository: createFakeAuthRepository() });

		const decision = await requireAuth(
			store,
			new URL('https://app.example.id/settings/users?page=2')
		);
		expect(decision).toEqual({
			allow: false,
			redirect: '/login?redirectTo=%2Fsettings%2Fusers%3Fpage%3D2'
		});
	});

	it('allows unknown status with bootError so layout can render retry state', async () => {
		const refresher = createFakeRefresher([
			err(new NetworkError({ code: 'NETWORK_ERROR', message: 'Offline', status: null }))
		]);
		const store = createSessionStore({ refresher, repository: createFakeAuthRepository() });

		const decision = await requireAuth(store, new URL('https://app.example.id/settings/users'));
		expect(store.status).toBe('unknown');
		expect(store.bootError).toBeInstanceOf(NetworkError);
		expect(decision).toEqual({ allow: true });
	});

	it('allows authenticated user', async () => {
		const refresher = createFakeRefresher([
			ok({ access_token: 'tok', token_type: 'Bearer', expires_in: 900 })
		]);
		const store = createSessionStore({
			refresher,
			repository: createFakeAuthRepository({ meResults: [ok(PROFILE)] })
		});

		const decision = await requireAuth(store, new URL('https://app.example.id/settings/users'));
		expect(decision).toEqual({ allow: true });
	});
});

describe('redirectIfAuthenticated', () => {
	it('redirects authenticated user to safe redirectTo target', async () => {
		const refresher = createFakeRefresher([
			ok({ access_token: 'tok', token_type: 'Bearer', expires_in: 900 })
		]);
		const store = createSessionStore({
			refresher,
			repository: createFakeAuthRepository({ meResults: [ok(PROFILE)] })
		});

		const decision = await redirectIfAuthenticated(
			store,
			new URL('https://app.example.id/login?redirectTo=%2Fsettings%2Fusers')
		);
		expect(decision).toEqual({ allow: false, redirect: '/settings/users' });
	});

	it('falls back to / when redirectTo is unsafe', async () => {
		const refresher = createFakeRefresher([
			ok({ access_token: 'tok', token_type: 'Bearer', expires_in: 900 })
		]);
		const store = createSessionStore({
			refresher,
			repository: createFakeAuthRepository({ meResults: [ok(PROFILE)] })
		});

		const decision = await redirectIfAuthenticated(
			store,
			new URL('https://app.example.id/login?redirectTo=//evil.com')
		);
		expect(decision).toEqual({ allow: false, redirect: '/' });
	});

	it('allows anonymous user on /login', async () => {
		const refresher = createFakeRefresher([
			err(new UnauthorizedError({ code: 'SESSION_INVALID', message: '401', status: 401 }))
		]);
		const store = createSessionStore({ refresher, repository: createFakeAuthRepository() });

		const decision = await redirectIfAuthenticated(store, new URL('https://app.example.id/login'));
		expect(decision).toEqual({ allow: true });
	});
});
