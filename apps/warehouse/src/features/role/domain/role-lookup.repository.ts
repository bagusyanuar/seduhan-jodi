import type { Result } from '@seduhan/web-core';
import type { RoleOption } from './role-lookup.entity';

export interface RoleLookupRepository {
	listActive(): Promise<Result<RoleOption[]>>;
}
