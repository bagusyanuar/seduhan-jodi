import { apiClient } from '$lib/shared/infrastructure/api';
import { MOCK_FLAGS } from '$lib/shared/infrastructure/di/mock-config';
import type { LocationLookupRepository } from '../domain/location-lookup.repository';
import { LocationLookupRepositoryImpl } from '../infrastructure/location-lookup.repository.impl';
import { LocationLookupRepositoryMock } from '../infrastructure/location-lookup.repository.mock';
import { createLocationLookupUseCases } from './location-lookup.use-cases';

const repository: LocationLookupRepository = MOCK_FLAGS.company
	? new LocationLookupRepositoryMock()
	: new LocationLookupRepositoryImpl(() => apiClient.http);

export const locationLookupUseCases = createLocationLookupUseCases(repository);
