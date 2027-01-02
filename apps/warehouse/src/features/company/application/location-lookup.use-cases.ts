import type { LocationLookupRepository } from '../domain/location-lookup.repository';

export function createLocationLookupUseCases(repository: LocationLookupRepository) {
	return {
		listWarehouses: () => repository.listWarehouses()
	};
}

export type LocationLookupUseCases = ReturnType<typeof createLocationLookupUseCases>;
