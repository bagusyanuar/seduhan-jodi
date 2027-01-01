import { resolveRepository } from '@seduhan/web-core';
import { apiClient, MOCK_FLAGS } from '$lib/shared/infrastructure/api';
import type { UserRepository } from '../domain/user.repository';
import { UserRepositoryImpl } from '../infrastructure/user.repository.impl';
import { UserRepositoryMock } from '../infrastructure/user.repository.mock';

export function createUserRepository(): UserRepository {
	return resolveRepository(
		MOCK_FLAGS.user,
		() => new UserRepositoryMock(),
		() => new UserRepositoryImpl(() => apiClient.http)
	);
}
