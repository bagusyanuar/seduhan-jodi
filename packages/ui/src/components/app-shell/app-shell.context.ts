import { getContext, setContext } from 'svelte';

/** What the AppShell offers the Header: sheet opening on small screens and rail toggle from lg. */
export interface AppShellContext {
	openSidebar(): void;
	readonly collapsed: boolean;
	toggleSidebar(): void;
}

const KEY = Symbol('seduhan-app-shell');

export function setAppShellContext(context: AppShellContext): void {
	setContext(KEY, context);
}

/** The surrounding AppShell, or undefined when the Header is used on its own. */
export function getAppShellContext(): AppShellContext | undefined {
	return getContext<AppShellContext | undefined>(KEY);
}
