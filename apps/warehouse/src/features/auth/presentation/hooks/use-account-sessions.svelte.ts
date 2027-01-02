import { createQuery } from '@tanstack/svelte-query';
import {
	accountUseCases,
	type AccountUseCases
} from '$features/auth/application/account.use-cases';
import { accountKeys } from './account.query-keys';

export function useSessionsQuery(useCases: AccountUseCases = accountUseCases) {
	return createQuery(() => ({
		queryKey: accountKeys.sessions(),
		queryFn: async () => {
			const res = await useCases.listSessions();
			if (!res.success) throw res.error;
			return res.data;
		}
	}));
}
