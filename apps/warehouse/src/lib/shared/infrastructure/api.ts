import { goto } from '$app/navigation';
import { createAppSession } from '@seduhan/web-kit';
import { createAuthRepository, selectRefresher } from '$features/auth/application/auth.container';
import { MOCK_FLAGS } from './di/mock-config';
import { queryClient } from './query-client';

const { apiClient, session, handlers } = createAppSession({
	baseURL: import.meta.env.VITE_API_BASE_URL,
	createAuthRepository,
	selectRefresher,
	queryClient,
	// The targets are fixed in-app paths, not user input.
	// eslint-disable-next-line svelte/no-navigation-without-resolve
	navigate: (url, options) => goto(url, options),
	currentPath: () => `${window.location.pathname}${window.location.search}`
});

export { apiClient, handlers, MOCK_FLAGS, session };
