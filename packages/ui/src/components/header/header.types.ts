import type { Snippet } from 'svelte';
import type { HTMLAttributes } from 'svelte/elements';

export interface Breadcrumb {
	label: string;
	/** Last crumb and crumbs without a page have no link. */
	href?: string;
}

export interface HeaderLabels {
	breadcrumbs: string;
	openSidebar: string;
	collapseSidebar: string;
	expandSidebar: string;
	account: string;
	openProfile: string;
	changePassword: string;
	logout: string;
}

export type HeaderProps = Omit<HTMLAttributes<HTMLElement>, 'children' | 'title'> & {
	/** The page title; the only `<h1>` of the page. */
	title: string;
	breadcrumbs?: Breadcrumb[];
	actions?: Snippet;
	user: { name: string; companyName: string };
	onLogout: () => void;
	onOpenProfile?: () => void;
	onChangePassword?: () => void;
	labels?: Partial<HeaderLabels>;
};
