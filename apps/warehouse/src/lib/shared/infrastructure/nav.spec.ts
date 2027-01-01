import type { SessionProfile } from '@seduhan/web-core';
import { describe, expect, it } from 'vitest';
import { resolvePageMeta, visibleNavItems } from './nav';

function profileWith(...permissions: string[]): SessionProfile {
	return {
		user: { id: 'u', name: 'N', username: 'n', email: null, mustChangePassword: false },
		company: { id: 'c', name: 'C' },
		isOwner: false,
		permissions: new Set(permissions)
	};
}

function labels(profile: SessionProfile | null): string[] {
	return visibleNavItems(profile).flatMap((item) => [
		item.label,
		...(item.children ?? []).map((child) => child.label)
	]);
}

describe('visibleNavItems', () => {
	it('shows Pengaturan to a user with one hub permission', () => {
		expect(labels(profileWith('org.user.view'))).toEqual(['Dashboard', 'Sistem', 'Pengaturan']);
	});

	it('hides Pengaturan and its empty group from a user with no hub permission', () => {
		expect(labels(profileWith('inventory.stock.view'))).toEqual(['Dashboard']);
	});

	it('always shows the Dashboard, also before a profile is known', () => {
		expect(labels(null)).toEqual(['Dashboard']);
	});

	it('does not change NAV_ITEMS', () => {
		visibleNavItems(profileWith());
		expect(labels(profileWith('org.role.view'))).toContain('Pengaturan');
	});
});

describe('resolvePageMeta', () => {
	it('titles the dashboard', () => {
		expect(resolvePageMeta('/')).toEqual({ title: 'Dashboard' });
	});

	it('titles the settings hub without breadcrumbs', () => {
		expect(resolvePageMeta('/settings')).toEqual({ title: 'Pengaturan' });
	});

	it('gives the user list a breadcrumb back to the hub', () => {
		expect(resolvePageMeta('/settings/users').breadcrumbs).toEqual([
			{ label: 'Pengaturan', href: '/settings' },
			{ label: 'User' }
		]);
	});

	it('tolerates a trailing slash and falls back to the app name', () => {
		expect(resolvePageMeta('/settings/').title).toBe('Pengaturan');
		expect(resolvePageMeta('/nowhere').title).toBe('Warehouse App');
	});
});
