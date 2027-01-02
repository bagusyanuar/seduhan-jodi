import type { SessionEndedReason, SessionStatus, SessionStore } from '@seduhan/web-core';

export interface SessionHandlersDeps {
	session: Pick<SessionStore, 'status' | 'end' | 'signOut' | 'retryInit' | 'reloadProfile'>;
	/** `goto` in production; injected so the handlers need no SvelteKit runtime. */
	navigate: (url: string, options?: { replaceState?: boolean }) => unknown;
	/** The page the user is on now, as path plus search. */
	currentPath: () => string;
	queryClient: { clear: () => void };
}

export interface SessionHandlers {
	onSessionEnded: (reason: SessionEndedReason) => void;
	onPasswordChangeRequired: () => Promise<void>;
	retrySession: () => Promise<SessionStatus>;
	signOutAndRedirect: () => Promise<void>;
}

/**
 * Navigation around the session (docs/architecture/web-foundation.md section 7.4). It lives in
 * `@seduhan/web-kit` because `@seduhan/web-core` must not import SvelteKit.
 */
export function createSessionHandlers(deps: SessionHandlersDeps): SessionHandlers {
	return {
		onSessionEnded() {
			// The refresh flow calls setAccessToken(null) before this handler, so only the status
			// tells a live session from one that already ended (login page, manual sign out).
			if (deps.session.status !== 'authenticated') return;
			const target = deps.currentPath();
			deps.session.end();
			deps.queryClient.clear();
			void deps.navigate(`/login?redirectTo=${encodeURIComponent(target)}`, {
				replaceState: true
			});
		},
		async onPasswordChangeRequired() {
			await deps.session.reloadProfile();
			await deps.navigate('/account/password');
		},
		async retrySession() {
			const status = await deps.session.retryInit();
			if (status === 'anonymous') {
				const target = deps.currentPath();
				await deps.navigate(`/login?redirectTo=${encodeURIComponent(target)}`, {
					replaceState: true
				});
			}
			return status;
		},
		async signOutAndRedirect() {
			await deps.session.signOut();
			deps.queryClient.clear();
			await deps.navigate('/login', { replaceState: true });
		}
	};
}
