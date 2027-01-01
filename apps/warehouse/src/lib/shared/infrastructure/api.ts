import { goto } from '$app/navigation';
import { createApiClient, createSessionStore, type SessionStore } from '@seduhan/web-core';
import { createAuthRepository, selectRefresher } from '$features/auth/application/auth.container';
import { MOCK_FLAGS } from './di/mock-config';
import { queryClient } from './query-client';
import { createSessionHandlers } from './session-handlers';

/**
 * Wiring of docs/architecture/web-foundation.md section 7.4. The three pieces need each other
 * (client -> session -> repository -> client), so the callbacks read `session` and `handlers`
 * through closures that run only after this module finished evaluating.
 */
const apiClient = createApiClient({
	baseURL: import.meta.env.VITE_API_BASE_URL,
	getAccessToken: () => session.accessToken,
	setAccessToken: (token) => session.setAccessToken(token),
	onSessionEnded: (reason) => handlers.onSessionEnded(reason),
	onPasswordChangeRequired: () => handlers.onPasswordChangeRequired()
});

export const session: SessionStore = createSessionStore({
	refresher: selectRefresher(apiClient),
	repository: createAuthRepository(() => apiClient.http)
});

export const handlers = createSessionHandlers({
	session,
	// The targets are fixed in-app paths, not user input.
	// eslint-disable-next-line svelte/no-navigation-without-resolve
	navigate: (url, options) => goto(url, options),
	currentPath: () => `${window.location.pathname}${window.location.search}`,
	queryClient
});

export { apiClient, MOCK_FLAGS };
