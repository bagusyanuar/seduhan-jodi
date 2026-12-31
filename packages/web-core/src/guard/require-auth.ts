import type { SessionStore } from '../session/session.store.svelte';
import { safeRedirectTarget } from './safe-redirect';

export type GuardDecision = { allow: true } | { allow: false; redirect: string };

export async function requireAuth(session: SessionStore, url: URL): Promise<GuardDecision> {
	const status = await session.init();
	if (status === 'anonymous') {
		const target = `${url.pathname}${url.search}`;
		return {
			allow: false,
			redirect: `/login?redirectTo=${encodeURIComponent(target)}`
		};
	}
	return { allow: true };
}

export async function redirectIfAuthenticated(
	session: SessionStore,
	url: URL
): Promise<GuardDecision> {
	const status = await session.init();
	if (status === 'authenticated') {
		return {
			allow: false,
			redirect: safeRedirectTarget(url.searchParams.get('redirectTo'), url.origin)
		};
	}
	return { allow: true };
}
