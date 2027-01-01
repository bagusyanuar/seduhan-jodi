import {
	mapPaginationMeta,
	parseApiResponseWithMeta,
	safeApiCall,
	toListQuery,
	type ApiClient,
	type PaginatedResult,
	type Result
} from '@seduhan/web-core';
import { z } from 'zod';
import type { User } from '../domain/user.entity';
import type { UserListFilters, UserListParams, UserRepository } from '../domain/user.repository';
import { userListItemDto } from './user.dto';
import { mapUserListItemDtoToEntity } from './user.mapper';

const userListResponseDto = z.array(userListItemDto);

export class UserRepositoryImpl implements UserRepository {
	readonly #http: () => ApiClient['http'];

	constructor(http: () => ApiClient['http']) {
		this.#http = http;
	}

	list(params: UserListParams, filters?: UserListFilters): Promise<Result<PaginatedResult<User>>> {
		return safeApiCall(async () => {
			const response = await this.#http().get<unknown>('/users', {
				params: toListQuery(params, {
					status: filters?.status,
					role_id: filters?.roleId
				})
			});
			const { data, meta } = parseApiResponseWithMeta(userListResponseDto, response.data);
			return {
				items: data.map(mapUserListItemDtoToEntity),
				meta: mapPaginationMeta(meta)
			};
		});
	}
}
