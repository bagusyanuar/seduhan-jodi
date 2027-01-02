import type { Component, Snippet } from 'svelte';
import type { HTMLAttributes } from 'svelte/elements';

/** Icon component (an `unplugin-icons` import); the sidebar sets its size through `class`. */
export type NavIcon = Component<{ class?: string; 'aria-hidden'?: 'true' }>;

/**
 * One entry of the sidebar (docs/architecture/web-foundation.md section 6.5). The app fills it,
 * `filterNav` from `@seduhan/web-core` removes what the user may not see, `@seduhan/ui` only renders.
 * An item with `children` is a group: its `label` becomes the group heading and its own `href`
 * is not rendered as a link.
 */
export interface NavItem {
	label: string;
	href: string;
	icon?: NavIcon;
	permission?: string;
	children?: NavItem[];
}

export type SidebarProps = Omit<HTMLAttributes<HTMLElement>, 'children'> & {
	items: NavItem[];
	/** The current pathname; the item whose `href` matches it (or a parent path) is the current page. */
	currentPath: string;
	brand: Snippet;
	collapsed?: boolean;
	labels?: { navigation: string };
};
