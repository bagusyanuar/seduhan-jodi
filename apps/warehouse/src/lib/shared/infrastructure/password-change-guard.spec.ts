import type { SessionProfile } from '@seduhan/web-core';
import { describe, expect, it } from 'vitest';
import { passwordChangeRedirect } from './password-change-guard';

function profile(mustChangePassword: boolean): SessionProfile {
	return {
		user: {
			id: '0195a1b2-0000-7000-8000-000000000001',
			name: 'Test User',
			username: 'test',
			email: null,
			mustChangePassword
		},
		company: { id: '0195a1b2-0000-7000-8000-000000000002', name: 'PT Yuli' },
		isOwner: false,
		permissions: new Set()
	};
}

describe('passwordChangeRedirect', () => {
	it('returns null when profile is null or mustChangePassword is false', () => {
		expect(passwordChangeRedirect(null, '/')).toBeNull();
		expect(passwordChangeRedirect(profile(false), '/')).toBeNull();
		expect(passwordChangeRedirect(profile(false), '/settings/users')).toBeNull();
	});

	it('redirects to /account/password when mustChangePassword is true on other routes', () => {
		expect(passwordChangeRedirect(profile(true), '/')).toBe('/account/password');
		expect(passwordChangeRedirect(profile(true), '/settings/users')).toBe('/account/password');
	});

	it('returns null when already on /account/password', () => {
		expect(passwordChangeRedirect(profile(true), '/account/password')).toBeNull();
		expect(passwordChangeRedirect(profile(true), '/account/password/')).toBeNull();
	});
});
