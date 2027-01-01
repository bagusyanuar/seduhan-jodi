import type { ListParams, PaginatedResult, Result } from '@seduhan/web-core';
import type { User, UserStatus } from './user.entity';

export type UserSortField = 'name' | 'username' | 'created_at' | 'last_login_at';

export type UserListParams = ListParams<UserSortField>;

export interface UserListFilters {
	status?: UserStatus;
	roleId?: string;
}

export interface UserRepository {
	list(params: UserListParams, filters?: UserListFilters): Promise<Result<PaginatedResult<User>>>;
}
