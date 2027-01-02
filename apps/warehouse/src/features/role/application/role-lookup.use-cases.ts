import type { Result } from '@seduhan/web-core';
import type { RoleOption } from '../domain/role-lookup.entity';
import type { RoleLookupRepository } from '../domain/role-lookup.repository';
import { createRoleLookupRepository } from './role-lookup.container';

export interface RoleLookupUseCases {
	listActiveRoles(): Promise<Result<RoleOption[]>>;
}

export function createRoleLookupUseCases(repository: RoleLookupRepository): RoleLookupUseCases {
	return {
		listActiveRoles: () => repository.listActive()
	};
}

export const roleLookupUseCases: RoleLookupUseCases = createRoleLookupUseCases(
	createRoleLookupRepository()
);
