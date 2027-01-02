import { resolveRepository } from '@seduhan/web-core';
import { apiClient, MOCK_FLAGS, session } from '$lib/shared/infrastructure/api';
import type { UserRepository } from '../domain/user.repository';
import { UserRepositoryImpl } from '../infrastructure/user.repository.impl';
import { UserRepositoryMock } from '../infrastructure/user.repository.mock';

export function createUserRepository(): UserRepository {
	return resolveRepository<UserRepository>(
		MOCK_FLAGS.user,
		() => new UserRepositoryMock(() => session.profile?.isOwner ?? false),
		() => new UserRepositoryImpl(() => apiClient.http)
	);
}
