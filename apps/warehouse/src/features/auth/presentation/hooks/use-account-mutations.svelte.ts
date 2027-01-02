import type { Result } from '@seduhan/web-core';
import { createMutation, useQueryClient } from '@tanstack/svelte-query';
import {
	accountUseCases,
	type AccountUseCases
} from '$features/auth/application/account.use-cases';
import { accountKeys } from './account.query-keys';

function unwrap<T>(result: Result<T>): T {
	if (!result.success) throw result.error;
	return result.data;
}

export function useAccountMutations(useCases: AccountUseCases = accountUseCases) {
	const queryClient = useQueryClient();

	const updateName = createMutation(() => ({
		mutationFn: async (name: string) => unwrap(await useCases.updateName(name))
	}));

	const revokeSession = createMutation(() => ({
		mutationFn: async (id: string) => unwrap(await useCases.revokeSession(id)),
		onSettled: () => queryClient.invalidateQueries({ queryKey: accountKeys.sessions() })
	}));

	const logoutAll = createMutation(() => ({
		mutationFn: async () => unwrap(await useCases.logoutAll())
	}));

	return { updateName, revokeSession, logoutAll };
}
