import {
	parseApiResponse,
	parseApiResponseWithMeta,
	safeApiCall,
	type ApiClient,
	type Result
} from '@seduhan/web-core';
import { z } from 'zod';
import type { Company, Warehouse } from '../domain/company.entity';
import type { CompanyRepository } from '../domain/company.repository';
import type { UpdateCompanyInput, UpdateWarehouseInput } from '../domain/company.schema';
import { companyDto, locationDto } from './company.dto';
import {
	mapCompanyDtoToEntity,
	mapLocationDtoToWarehouse,
	mapUpdateCompanyInputToDto,
	mapUpdateWarehouseInputToDto
} from './company.mapper';

const locationListResponseDto = z.array(locationDto);

export class CompanyRepositoryImpl implements CompanyRepository {
	readonly #http: () => ApiClient['http'];

	constructor(http: () => ApiClient['http']) {
		this.#http = http;
	}

	get(): Promise<Result<Company>> {
		return safeApiCall(async () => {
			const response = await this.#http().get<unknown>('/company');
			const dto = parseApiResponse(companyDto, response.data);
			return mapCompanyDtoToEntity(dto);
		});
	}

	update(input: UpdateCompanyInput): Promise<Result<Company>> {
		return safeApiCall(async () => {
			const response = await this.#http().put<unknown>(
				'/company',
				mapUpdateCompanyInputToDto(input)
			);
			const dto = parseApiResponse(companyDto, response.data);
			return mapCompanyDtoToEntity(dto);
		});
	}

	getWarehouse(): Promise<Result<Warehouse | null>> {
		return safeApiCall(async () => {
			const response = await this.#http().get<unknown>('/locations');
			const { data } = parseApiResponseWithMeta(locationListResponseDto, response.data);
			const warehouse = data.find((loc) => loc.type === 'warehouse');
			return warehouse ? mapLocationDtoToWarehouse(warehouse) : null;
		});
	}

	updateWarehouse(id: string, input: UpdateWarehouseInput): Promise<Result<Warehouse>> {
		return safeApiCall(async () => {
			const response = await this.#http().put<unknown>(
				`/locations/${id}`,
				mapUpdateWarehouseInputToDto(input)
			);
			const dto = parseApiResponse(locationDto, response.data);
			return mapLocationDtoToWarehouse(dto);
		});
	}
}
