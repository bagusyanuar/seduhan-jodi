import type { SessionProfile } from '@seduhan/web-core';

export const PASSWORD_CHANGE_PATH = '/account/password';

export function passwordChangeRedirect(
	profile: SessionProfile | null,
	pathname: string
): string | null {
	if (!profile?.user.mustChangePassword) return null;
	const normalized = pathname.length > 1 ? pathname.replace(/\/+$/, '') : pathname;
	return normalized === PASSWORD_CHANGE_PATH ? null : PASSWORD_CHANGE_PATH;
}
