import type { PaginatedResult, Result } from '@seduhan/web-core';
import type { CreatedUser, User } from '../domain/user.entity';
import type { UserListFilters, UserListParams, UserRepository } from '../domain/user.repository';
import type { CreateUserInput } from '../domain/user.schema';
import { createUserRepository } from './user.container';

export interface UserUseCases {
	listUsers(
		params: UserListParams,
		filters?: UserListFilters
	): Promise<Result<PaginatedResult<User>>>;
	createUser(input: CreateUserInput): Promise<Result<CreatedUser>>;
}

export function createUserUseCases(repository: UserRepository): UserUseCases {
	return {
		listUsers: (params, filters) => repository.list(params, filters),
		createUser: (input) => repository.create(input)
	};
}

export const userUseCases: UserUseCases = createUserUseCases(createUserRepository());
