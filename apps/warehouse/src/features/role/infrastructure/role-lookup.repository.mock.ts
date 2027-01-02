import { mockDelay, ok, type Result } from '@seduhan/web-core';
import type { RoleOption } from '../domain/role-lookup.entity';
import type { RoleLookupRepository } from '../domain/role-lookup.repository';
import { ROLE_SEEDS } from './role.seed';

const MOCK_DELAY_MS = 150;

export class RoleLookupRepositoryMock implements RoleLookupRepository {
	async listActive(): Promise<Result<RoleOption[]>> {
		await mockDelay(MOCK_DELAY_MS);
		return ok(
			ROLE_SEEDS.filter((role) => role.status === 'active').map(({ id, name, code }) => ({
				id,
				name,
				code
			}))
		);
	}
}
