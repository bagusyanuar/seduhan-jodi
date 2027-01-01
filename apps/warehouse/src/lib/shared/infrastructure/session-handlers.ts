import type { SessionEndedReason, SessionStore } from '@seduhan/web-core';

export interface SessionHandlersDeps {
	session: Pick<SessionStore, 'status' | 'end' | 'signOut'>;
	/** `goto` in production; injected so the handlers need no SvelteKit runtime. */
	navigate: (url: string, options?: { replaceState?: boolean }) => unknown;
	/** The page the user is on now, as path plus search. */
	currentPath: () => string;
	queryClient: { clear: () => void };
}

export interface SessionHandlers {
	onSessionEnded: (reason: SessionEndedReason) => void;
	onPasswordChangeRequired: () => void;
	signOutAndRedirect: () => Promise<void>;
}

/**
 * Navigation around the session (docs/architecture/web-foundation.md section 7.4). It lives in the
 * app because `@seduhan/web-core` must not import SvelteKit.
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
		onPasswordChangeRequired() {
			void deps.navigate('/account/password');
		},
		async signOutAndRedirect() {
			await deps.session.signOut();
			deps.queryClient.clear();
			await deps.navigate('/login', { replaceState: true });
		}
	};
}
