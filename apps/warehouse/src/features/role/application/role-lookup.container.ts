import { resolveRepository } from '@seduhan/web-core';
import { apiClient, MOCK_FLAGS } from '$lib/shared/infrastructure/api';
import type { RoleLookupRepository } from '../domain/role-lookup.repository';
import { RoleLookupRepositoryImpl } from '../infrastructure/role-lookup.repository.impl';
import { RoleLookupRepositoryMock } from '../infrastructure/role-lookup.repository.mock';

export function createRoleLookupRepository(): RoleLookupRepository {
	return resolveRepository(
		MOCK_FLAGS.role,
		() => new RoleLookupRepositoryMock(),
		() => new RoleLookupRepositoryImpl(() => apiClient.http)
	);
}
