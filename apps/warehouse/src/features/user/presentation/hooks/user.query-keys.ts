import type { UserListFilters, UserListParams } from '../../domain/user.repository';

export const userKeys = {
	all: ['user'] as const,
	lists: () => [...userKeys.all, 'list'] as const,
	list: (params: UserListParams, filters?: UserListFilters) =>
		[...userKeys.lists(), params, filters ?? {}] as const
};
