import type { Result } from '@seduhan/web-core';
import { createMutation, useQueryClient } from '@tanstack/svelte-query';
import { userUseCases, type UserUseCases } from '../../application/user.use-cases';
import type { CreateUserInput } from '../../domain/user.schema';
import { userKeys } from './user.query-keys';

function unwrap<T>(result: Result<T>): T {
	if (!result.success) throw result.error;
	return result.data;
}

export function useUserMutations(getUseCases: () => UserUseCases = () => userUseCases) {
	const queryClient = useQueryClient();

	const createUser = createMutation(() => ({
		gcTime: 0,
		retry: false,
		mutationFn: async (input: CreateUserInput) => unwrap(await getUseCases().createUser(input)),
		onSuccess: () => {
			void queryClient.invalidateQueries({ queryKey: userKeys.lists() });
		}
	}));

	return { createUser };
}
