import {
	createApiClient,
	createSessionStore,
	type ApiClient,
	type AuthRepository,
	type SessionStore,
	type TokenRefresher
} from '@seduhan/web-core';
import {
	createSessionHandlers,
	type SessionHandlers,
	type SessionHandlersDeps
} from './session-handlers.ts';

export interface AppSessionDeps {
	baseURL: string;
	createAuthRepository: (http: () => ApiClient['http']) => AuthRepository;
	selectRefresher: (real: TokenRefresher) => TokenRefresher;
	queryClient: { clear: () => void };
	navigate: SessionHandlersDeps['navigate'];
	currentPath: () => string;
}

/**
 * Wires `apiClient`, `session`, and `handlers` together (docs/architecture/web-foundation.md
 * section 7.4). The three pieces reference each other, so the callbacks read `session` and
 * `handlers` through closures that run only after this function finishes evaluating.
 */
export function createAppSession(deps: AppSessionDeps): {
	apiClient: ApiClient;
	session: SessionStore;
	handlers: SessionHandlers;
} {
	const apiClient = createApiClient({
		baseURL: deps.baseURL,
		getAccessToken: () => session.accessToken,
		setAccessToken: (token) => session.setAccessToken(token),
		onSessionEnded: (reason) => handlers.onSessionEnded(reason),
		onPasswordChangeRequired: () => {
			void handlers.onPasswordChangeRequired();
		}
	});

	const session: SessionStore = createSessionStore({
		refresher: deps.selectRefresher(apiClient),
		repository: deps.createAuthRepository(() => apiClient.http)
	});

	const handlers = createSessionHandlers({
		session,
		navigate: deps.navigate,
		currentPath: deps.currentPath,
		queryClient: deps.queryClient
	});

	return { apiClient, session, handlers };
}
