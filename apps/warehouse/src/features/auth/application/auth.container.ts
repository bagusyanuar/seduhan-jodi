import {
	resolveRepository,
	type ApiClient,
	type AuthRepository,
	type SessionStore,
	type TokenRefresher
} from '@seduhan/web-core';
import { MOCK_FLAGS } from '$lib/shared/infrastructure/di/mock-config';
import { AuthRepositoryImpl } from '../infrastructure/auth.repository.impl';
import {
	authRepositoryMock,
	mockRefresher,
	signInMock
} from '../infrastructure/auth.repository.mock';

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

/** The temporary login of #90; the real login screen comes with epic #78. */
export function loginWithMock(session: SessionStore) {
	return session.signIn(signInMock());
}
