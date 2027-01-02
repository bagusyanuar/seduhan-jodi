import {
	parseApiResponseWithMeta,
	safeApiCall,
	type ApiClient,
	type Result
} from '@seduhan/web-core';
import { z } from 'zod';
import type { RoleOption } from '../domain/role-lookup.entity';
import type { RoleLookupRepository } from '../domain/role-lookup.repository';
import { roleLookupItemDto } from './role-lookup.dto';
import { mapRoleLookupItemDtoToEntity } from './role-lookup.mapper';

const roleLookupResponseDto = z.array(roleLookupItemDto);
const LOOKUP_PER_PAGE = 100;

export class RoleLookupRepositoryImpl implements RoleLookupRepository {
	readonly #http: () => ApiClient['http'];

	constructor(http: () => ApiClient['http']) {
		this.#http = http;
	}

	listActive(): Promise<Result<RoleOption[]>> {
		return safeApiCall(async () => {
			const response = await this.#http().get<unknown>('/roles/lookup', {
				params: { page: 1, per_page: LOOKUP_PER_PAGE }
			});
			const { data } = parseApiResponseWithMeta(roleLookupResponseDto, response.data);
			return data.map(mapRoleLookupItemDtoToEntity);
		});
	}
}
