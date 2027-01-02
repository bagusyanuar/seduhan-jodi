import type { Result } from '@seduhan/web-core';
import type { LocationOption } from './company.entity';

export interface LocationLookupRepository {
	listWarehouses(): Promise<Result<LocationOption[]>>;
}
