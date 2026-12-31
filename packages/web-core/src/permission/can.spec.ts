import { describe, expect, it } from 'vitest';
import type { SessionProfile } from '../session/me.mapper';
import { can, canAny } from './can';

function makeProfile(permissions: string[], isOwner = false): SessionProfile {
	return {
		user: {
			id: '0195a1b2-0000-7000-8000-000000000001',
			name: 'User',
			username: 'user',
			email: null,
			mustChangePassword: false
		},
		company: { id: '0195a1b2-0000-7000-8000-000000000002', name: 'PT Yuli' },
		isOwner,
		permissions: new Set(permissions)
	};
}

describe('can and canAny', () => {
	it('checks permissions strictly without special-casing isOwner', () => {
		const ownerWithoutPerm = makeProfile([], true);
		expect(can(ownerWithoutPerm, 'org.user.view')).toBe(false);
		expect(can(null, 'org.user.view')).toBe(false);

		const user = makeProfile(['org.user.view', 'org.role.view']);
		expect(can(user, 'org.user.view')).toBe(true);
		expect(can(user, 'org.user.manage')).toBe(false);
		expect(canAny(user, ['org.user.manage', 'org.role.view'])).toBe(true);
		expect(canAny(user, ['org.user.manage', 'org.company.manage'])).toBe(false);
		expect(canAny(null, ['org.user.view'])).toBe(false);
	});
});
