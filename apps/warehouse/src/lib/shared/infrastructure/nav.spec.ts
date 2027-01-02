import type { SessionProfile } from '@seduhan/web-core';
import { describe, expect, it } from 'vitest';
import {
	canViewPage,
	resolvePageMeta,
	SETTINGS_PERMISSIONS,
	SETTINGS_SECTIONS,
	visibleNavItems
} from './nav';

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

	it('titles /account and /account/password with breadcrumb back to /account', () => {
		expect(resolvePageMeta('/account')).toEqual({ title: 'Akun saya' });
		expect(resolvePageMeta('/account/password')).toEqual({
			title: 'Ganti password',
			breadcrumbs: [{ label: 'Akun saya', href: '/account' }, { label: 'Ganti password' }]
		});
	});

	it('titles /settings/company with breadcrumb back to Pengaturan', () => {
		expect(resolvePageMeta('/settings/company')).toEqual({
			title: 'Company dan lokasi',
			breadcrumbs: [{ label: 'Pengaturan', href: '/settings' }, { label: 'Company dan lokasi' }]
		});
	});
});

describe('canViewPage', () => {
	it('requires org.user.view for the user list and org.company.manage for company settings', () => {
		expect(canViewPage(profileWith('org.user.view'), '/settings/users')).toBe(true);
		expect(canViewPage(profileWith('org.role.view'), '/settings/users')).toBe(false);
		expect(canViewPage(profileWith('org.company.manage'), '/settings/company')).toBe(true);
		expect(canViewPage(profileWith('org.user.view'), '/settings/company')).toBe(false);
	});

	it('accepts any hub permission for /settings and rejects none', () => {
		expect(canViewPage(profileWith('org.role.view'), '/settings')).toBe(true);
		expect(canViewPage(profileWith(), '/settings')).toBe(false);
		expect(canViewPage(profileWith('inventory.stock.view'), '/settings')).toBe(false);
	});

	it('denies each available settings section to a profile holding only the other hub permissions', () => {
		for (const section of SETTINGS_SECTIONS.filter((item) => item.available)) {
			const otherPermissions = SETTINGS_PERMISSIONS.filter((p) => p !== section.permission);
			expect(canViewPage(profileWith(...otherPermissions), section.href)).toBe(false);
		}
	});

	it('allows / and unknown paths', () => {
		expect(canViewPage(profileWith(), '/')).toBe(true);
		expect(canViewPage(profileWith(), '/nowhere')).toBe(true);
	});

	it('tolerates a trailing slash', () => {
		expect(canViewPage(profileWith('org.user.view'), '/settings/users/')).toBe(true);
		expect(canViewPage(profileWith('org.role.view'), '/settings/users/')).toBe(false);
		expect(canViewPage(profileWith('org.role.view'), '/settings/')).toBe(true);
	});

	it('denies /settings when profile is null', () => {
		expect(canViewPage(null, '/settings')).toBe(false);
	});
});
