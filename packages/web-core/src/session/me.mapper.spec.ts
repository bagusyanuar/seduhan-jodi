import { describe, expect, it } from 'vitest';
import { mapMeDtoToProfile } from './me.mapper';

describe('mapMeDtoToProfile', () => {
	it('maps snake_case fields to camelCase and converts permissions to a Set', () => {
		const profile = mapMeDtoToProfile({
			user: {
				id: '0195a1b2-0000-7000-8000-000000000001',
				name: 'Budi Santoso',
				username: 'budi',
				email: 'budi@seduhan.id',
				must_change_password: true
			},
			company: {
				id: '0195a1b2-0000-7000-8000-000000000002',
				name: 'PT Yuli Distribusi'
			},
			is_owner: false,
			permissions: ['org.user.view', 'org.role.view', 'org.user.view']
		});

		expect(profile.user).toEqual({
			id: '0195a1b2-0000-7000-8000-000000000001',
			name: 'Budi Santoso',
			username: 'budi',
			email: 'budi@seduhan.id',
			mustChangePassword: true
		});
		expect(profile.company).toEqual({
			id: '0195a1b2-0000-7000-8000-000000000002',
			name: 'PT Yuli Distribusi'
		});
		expect(profile.isOwner).toBe(false);
		expect(profile.permissions).toBeInstanceOf(Set);
		expect([...profile.permissions]).toEqual(['org.user.view', 'org.role.view']);
	});

	it('normalizes omitted email to null', () => {
		const profile = mapMeDtoToProfile({
			user: {
				id: '0195a1b2-0000-7000-8000-000000000001',
				name: 'Budi',
				username: 'budi',
				must_change_password: false
			},
			company: {
				id: '0195a1b2-0000-7000-8000-000000000002',
				name: 'PT Yuli'
			},
			is_owner: true,
			permissions: []
		});

		expect(profile.user.email).toBeNull();
		expect(profile.isOwner).toBe(true);
	});
});
