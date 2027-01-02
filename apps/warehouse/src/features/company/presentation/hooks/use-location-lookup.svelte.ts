import { createQuery } from '@tanstack/svelte-query';
import { locationLookupUseCases } from '$features/company/application/location-lookup.container';
import type { LocationLookupUseCases } from '$features/company/application/location-lookup.use-cases';
import { locationLookupKeys } from './company.query-keys';

export function useLocationLookup(useCases: LocationLookupUseCases = locationLookupUseCases) {
	return createQuery(() => ({
		queryKey: locationLookupKeys.all,
		queryFn: async () => {
			const result = await useCases.listWarehouses();
			if (!result.success) throw result.error;
			return result.data;
		}
	}));
}
