import type { ListParams, PaginatedResult, Result } from '@seduhan/web-core';
import type { CreatedUser, User, UserStatus } from './user.entity';
import type { CreateUserInput } from './user.schema';

export type UserSortField = 'name' | 'username' | 'created_at' | 'last_login_at';

export type UserListParams = ListParams<UserSortField>;

export interface UserListFilters {
	status?: UserStatus;
	roleId?: string;
}

export interface UserRepository {
	list(params: UserListParams, filters?: UserListFilters): Promise<Result<PaginatedResult<User>>>;
	create(input: CreateUserInput): Promise<Result<CreatedUser>>;
}
