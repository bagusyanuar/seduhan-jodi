import { mockDelay, ok, type Result } from '@seduhan/web-core';
import type { LocationOption } from '../domain/company.entity';
import type { LocationLookupRepository } from '../domain/location-lookup.repository';
import { getMockLocations } from './company.repository.mock';

const MOCK_DELAY_MS = 150;

export class LocationLookupRepositoryMock implements LocationLookupRepository {
	async listWarehouses(): Promise<Result<LocationOption[]>> {
		await mockDelay(MOCK_DELAY_MS);
		const warehouses = getMockLocations()
			.filter((loc) => loc.type === 'warehouse' && loc.status === 'active')
			.map((loc) => ({
				id: loc.id,
				code: loc.code,
				name: loc.name
			}));
		return ok(warehouses);
	}
}
