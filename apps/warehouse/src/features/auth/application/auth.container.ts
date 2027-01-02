import {
	resolveRepository,
	type ApiClient,
	type AuthRepository,
	type TokenRefresher
} from '@seduhan/web-core';
import { MOCK_FLAGS } from '$lib/shared/infrastructure/di/mock-config';
import { AuthRepositoryImpl } from '../infrastructure/auth.repository.impl';
import { authRepositoryMock, mockRefresher } from '../infrastructure/auth.repository.mock';

export function createAuthRepository(http: () => ApiClient['http']): AuthRepository {
	return resolveRepository<AuthRepository>(
		MOCK_FLAGS.auth,
		() => authRepositoryMock,
		() => new AuthRepositoryImpl(http)
	);
}

/** The mock has no server to refresh against, so it answers from its own in-memory session. */
export function selectRefresher(real: TokenRefresher): TokenRefresher {
	return MOCK_FLAGS.auth ? mockRefresher : real;
}
