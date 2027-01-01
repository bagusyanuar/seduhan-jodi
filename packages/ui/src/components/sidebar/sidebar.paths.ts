/**
 * True when `href` is the current page or one of its parents (`/settings` is current on
 * `/settings/users`). The root `/` only matches itself, otherwise it would be current everywhere.
 */
export function isCurrentPath(href: string, currentPath: string): boolean {
	const path = stripTrailingSlash(currentPath);
	const target = stripTrailingSlash(href);
	if (target === '/') return path === '/';
	return path === target || path.startsWith(`${target}/`);
}

function stripTrailingSlash(value: string): string {
	return value.length > 1 ? value.replace(/\/+$/, '') : value;
}
