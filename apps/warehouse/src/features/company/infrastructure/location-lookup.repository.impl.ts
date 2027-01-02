import {
	parseApiResponseWithMeta,
	safeApiCall,
	type ApiClient,
	type Result
} from '@seduhan/web-core';
import { z } from 'zod';
import type { LocationOption } from '../domain/company.entity';
import type { LocationLookupRepository } from '../domain/location-lookup.repository';
import { locationLookupItemDto } from './company.dto';
import { mapLocationLookupDtoToOption } from './company.mapper';

const locationLookupListResponseDto = z.array(locationLookupItemDto);

export class LocationLookupRepositoryImpl implements LocationLookupRepository {
	readonly #http: () => ApiClient['http'];

	constructor(http: () => ApiClient['http']) {
		this.#http = http;
	}

	listWarehouses(): Promise<Result<LocationOption[]>> {
		return safeApiCall(async () => {
			const response = await this.#http().get<unknown>('/locations/lookup', {
				params: { type: 'warehouse' }
			});
			const { data } = parseApiResponseWithMeta(locationLookupListResponseDto, response.data);
			return data.map(mapLocationLookupDtoToOption);
		});
	}
}
