import type { PaginatedResult, Result } from '@seduhan/web-core';
import type { User } from '../domain/user.entity';
import type { UserListFilters, UserListParams, UserRepository } from '../domain/user.repository';
import { createUserRepository } from './user.container';

export interface UserUseCases {
	list(params: UserListParams, filters?: UserListFilters): Promise<Result<PaginatedResult<User>>>;
}

export function createUserUseCases(repository: UserRepository): UserUseCases {
	return {
		list: (params, filters) => repository.list(params, filters)
	};
}

export const userUseCases: UserUseCases = createUserUseCases(createUserRepository());
