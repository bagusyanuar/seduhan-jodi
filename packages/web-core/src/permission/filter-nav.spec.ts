import { describe, expect, it } from 'vitest';
import type { SessionProfile } from '../session/me.mapper';
import { filterNav } from './filter-nav';

interface NavNode {
	label: string;
	href: string;
	permission?: string;
	children?: NavNode[];
}

const MENU: NavNode[] = [
	{ label: 'Dasbor', href: '/' },
	{
		label: 'Pengaturan',
		href: '/settings',
		children: [
			{ label: 'Pengguna', href: '/settings/users', permission: 'org.user.view' },
			{ label: 'Peran', href: '/settings/roles', permission: 'org.role.view' }
		]
	},
	{
		label: 'Audit',
		href: '/audit',
		children: [
			{ label: 'Riwayat Login', href: '/audit/logins', permission: 'org.login_history.view' }
		]
	}
];

function makeProfile(permissions: string[]): SessionProfile {
	return {
		user: {
			id: '0195a1b2-0000-7000-8000-000000000001',
			name: 'User',
			username: 'user',
			email: null,
			mustChangePassword: false
		},
		company: { id: '0195a1b2-0000-7000-8000-000000000002', name: 'PT Yuli' },
		isOwner: false,
		permissions: new Set(permissions)
	};
}

describe('filterNav', () => {
	it('removes items lacking permission and drops groups whose children are all removed', () => {
		const filtered = filterNav(MENU, makeProfile(['org.user.view']));
		expect(filtered).toEqual([
			{ label: 'Dasbor', href: '/' },
			{
				label: 'Pengaturan',
				href: '/settings',
				children: [{ label: 'Pengguna', href: '/settings/users', permission: 'org.user.view' }]
			}
		]);
	});

	it('keeps only items without permission when profile is null', () => {
		expect(filterNav(MENU, null)).toEqual([{ label: 'Dasbor', href: '/' }]);
	});
});
