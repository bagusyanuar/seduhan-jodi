import { canAny, filterNav, type SessionProfile } from '@seduhan/web-core';
import type { Breadcrumb, NavItem } from '@seduhan/ui';
import IconHouse from '~icons/lucide/house';
import IconSettings from '~icons/lucide/settings';
import { APP_NAME } from './brand';

export const SETTINGS_HREF = '/settings';

export interface SettingsSection {
	label: string;
	description: string;
	href: string;
	permission: string;
	/** False until the page exists; the hub then shows the card disabled with "Segera". */
	available: boolean;
}

/** Cards of the settings hub (docs/architecture/web-foundation.md section 9.2). */
export const SETTINGS_SECTIONS: readonly SettingsSection[] = [
	{
		label: 'User',
		description: 'Kelola akun pengguna sistem.',
		href: '/settings/users',
		permission: 'org.user.view',
		available: true
	},
	{
		label: 'Role',
		description: 'Atur role dan hak akses.',
		href: '/settings/roles',
		permission: 'org.role.view',
		available: false
	},
	{
		label: 'Riwayat login',
		description: 'Lihat percobaan masuk ke sistem.',
		href: '/settings/login-history',
		permission: 'org.login_history.view',
		available: false
	},
	{
		label: 'Company dan lokasi',
		description: 'Ubah data perusahaan, pajak, dan gudang.',
		href: '/settings/company',
		permission: 'org.company.manage',
		available: true
	}
];

export const SETTINGS_PERMISSIONS: readonly string[] = SETTINGS_SECTIONS.map(
	(section) => section.permission
);

/** Phase 0 menu (section 9.2). The Yuli modules add their own groups in their epics. */
export const NAV_ITEMS: NavItem[] = [
	{ label: 'Dashboard', href: '/', icon: IconHouse },
	{
		label: 'Sistem',
		href: SETTINGS_HREF,
		children: [{ label: 'Pengaturan', href: SETTINGS_HREF, icon: IconSettings }]
	}
];

/**
 * The menu this user may see. "Pengaturan" needs any one of the hub's permissions, which a single
 * `NavItem.permission` cannot say, so it is dropped here before `filterNav` prunes empty groups.
 */
export function visibleNavItems(profile: SessionProfile | null): NavItem[] {
	const settingsVisible = canAny(profile, SETTINGS_PERMISSIONS);
	const allowed = NAV_ITEMS.map((item): NavItem => {
		if (item.children === undefined) return item;
		return {
			...item,
			children: item.children.filter((child) => child.href !== SETTINGS_HREF || settingsVisible)
		};
	});
	return filterNav(allowed, profile);
}

export interface PageMeta {
	title: string;
	breadcrumbs?: Breadcrumb[];
}

const SETTINGS_CRUMB: Breadcrumb = { label: 'Pengaturan', href: SETTINGS_HREF };

interface PageEntry {
	path: string;
	meta: PageMeta;
	permissions?: readonly string[];
}

const PAGES: readonly PageEntry[] = [
	{
		path: '/account/password',
		meta: {
			title: 'Ganti password',
			breadcrumbs: [{ label: 'Akun saya', href: '/account' }, { label: 'Ganti password' }]
		}
	},
	{
		path: '/account',
		meta: { title: 'Akun saya' }
	},
	{
		path: '/settings/users',
		meta: { title: 'User', breadcrumbs: [SETTINGS_CRUMB, { label: 'User' }] },
		permissions: ['org.user.view']
	},
	{
		path: '/settings/company',
		meta: {
			title: 'Company dan lokasi',
			breadcrumbs: [SETTINGS_CRUMB, { label: 'Company dan lokasi' }]
		},
		permissions: ['org.company.manage']
	},
	{ path: SETTINGS_HREF, meta: { title: 'Pengaturan' }, permissions: SETTINGS_PERMISSIONS },
	{ path: '/', meta: { title: 'Dashboard' } }
];

function matchPage(pathname: string): PageEntry | undefined {
	const path = pathname.length > 1 ? pathname.replace(/\/+$/, '') : pathname;
	return PAGES.find(
		(page) => path === page.path || (page.path !== '/' && path.startsWith(`${page.path}/`))
	);
}

/** Header title and breadcrumbs of the page at `pathname`; the longest matching path wins. */
export function resolvePageMeta(pathname: string): PageMeta {
	return matchPage(pathname)?.meta ?? { title: APP_NAME };
}

/** Client-side UX gate; returns true when no permission is required or the user holds any of them. */
export function canViewPage(profile: SessionProfile | null, pathname: string): boolean {
	const match = matchPage(pathname);
	if (match?.permissions === undefined || match.permissions.length === 0) return true;
	return canAny(profile, match.permissions);
}
