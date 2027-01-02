import { createQuery } from '@tanstack/svelte-query';
import {
	roleLookupUseCases,
	type RoleLookupUseCases
} from '../../application/role-lookup.use-cases';
import { roleLookupKeys } from './role-lookup.query-keys';

export function useRoleLookup(getUseCases: () => RoleLookupUseCases = () => roleLookupUseCases) {
	return createQuery(() => ({
		queryKey: roleLookupKeys.all,
		queryFn: async () => {
			const result = await getUseCases().listActiveRoles();
			if (!result.success) throw result.error;
			return result.data;
		}
	}));
}
