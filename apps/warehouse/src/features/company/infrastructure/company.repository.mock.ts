import {
	ConflictError,
	err,
	ForbiddenError,
	mockDelay,
	NotFoundError,
	ok,
	ValidationError,
	type Result
} from '@seduhan/web-core';
import type { Company, Warehouse } from '../domain/company.entity';
import type { CompanyRepository } from '../domain/company.repository';
import type { UpdateCompanyInput, UpdateWarehouseInput } from '../domain/company.schema';
import type { CompanyDto, LocationDto } from './company.dto';
import {
	mapCompanyDtoToEntity,
	mapLocationDtoToWarehouse,
	mapUpdateCompanyInputToDto,
	mapUpdateWarehouseInputToDto
} from './company.mapper';
import { SEED_COMPANY, SEED_WAREHOUSE } from './company.seed';

const MOCK_DELAY_MS = 150;
const LOCATION_CODE_PATTERN = /^[A-Z0-9]{2,10}$/;
const NPWP_PATTERN = /^[0-9]{15,16}$/;

let mockCompany: CompanyDto = structuredClone(SEED_COMPANY);
let mockLocations: LocationDto[] = [structuredClone(SEED_WAREHOUSE)];

/** Test helper: resets mock company and warehouse state to seed values. */
export function resetCompanyMock(): void {
	mockCompany = structuredClone(SEED_COMPANY);
	mockLocations = [structuredClone(SEED_WAREHOUSE)];
}

/** Shared mock state accessor for location lookup mock. */
export function getMockLocations(): readonly LocationDto[] {
	return mockLocations;
}

export class CompanyRepositoryMock implements CompanyRepository {
	readonly #onRenamed?: (name: string) => void;

	constructor(onRenamed?: (name: string) => void) {
		this.#onRenamed = onRenamed;
	}

	async get(): Promise<Result<Company>> {
		await mockDelay(MOCK_DELAY_MS);
		return ok(mapCompanyDtoToEntity(structuredClone(mockCompany)));
	}

	async update(input: UpdateCompanyInput): Promise<Result<Company>> {
		await mockDelay(MOCK_DELAY_MS);

		if (input.version !== mockCompany.version) {
			return err(
				new ConflictError({
					code: 'CONFLICT_STALE',
					message:
						'Data company sudah diubah oleh pengguna lain. Muat ulang untuk melihat versi terbaru.',
					status: 409
				})
			);
		}

		const dto = mapUpdateCompanyInputToDto(input);
		if (dto.npwp != null && !NPWP_PATTERN.test(dto.npwp)) {
			return err(
				new ValidationError({
					code: 'VALIDATION_ERROR',
					message: 'Validasi gagal.',
					status: 422,
					fieldErrors: {
						npwp: ['NPWP harus 15 atau 16 digit angka']
					}
				})
			);
		}

		if (mockCompany.tax.is_pkp && dto.npwp !== (mockCompany.npwp ?? null)) {
			return err(
				new ForbiddenError({
					code: 'FORBIDDEN',
					message: 'NPWP tidak dapat diubah saat status PKP aktif.',
					status: 403
				})
			);
		}

		mockCompany = {
			...mockCompany,
			name: dto.name,
			legal_name: dto.legal_name ?? null,
			address: dto.address ?? null,
			city: dto.city ?? null,
			postal_code: dto.postal_code ?? null,
			phone: dto.phone ?? null,
			email: dto.email ?? null,
			npwp: dto.npwp ?? null,
			version: mockCompany.version + 1
		};

		this.#onRenamed?.(mockCompany.name);
		return ok(mapCompanyDtoToEntity(structuredClone(mockCompany)));
	}

	async getWarehouse(): Promise<Result<Warehouse | null>> {
		await mockDelay(MOCK_DELAY_MS);
		const warehouse = mockLocations.find((loc) => loc.type === 'warehouse');
		return ok(warehouse ? mapLocationDtoToWarehouse(structuredClone(warehouse)) : null);
	}

	async updateWarehouse(id: string, input: UpdateWarehouseInput): Promise<Result<Warehouse>> {
		await mockDelay(MOCK_DELAY_MS);
		const index = mockLocations.findIndex((loc) => loc.id === id);
		if (index === -1) {
			return err(
				new NotFoundError({
					code: 'NOT_FOUND',
					message: 'Lokasi tidak ditemukan.',
					status: 404
				})
			);
		}

		const current = mockLocations[index];
		if (!current) {
			return err(
				new NotFoundError({
					code: 'NOT_FOUND',
					message: 'Lokasi tidak ditemukan.',
					status: 404
				})
			);
		}
		if (input.version !== current.version) {
			return err(
				new ConflictError({
					code: 'CONFLICT_STALE',
					message:
						'Data gudang sudah diubah oleh pengguna lain. Muat ulang untuk melihat versi terbaru.',
					status: 409
				})
			);
		}

		const dto = mapUpdateWarehouseInputToDto(input);
		if (!LOCATION_CODE_PATTERN.test(dto.code)) {
			return err(
				new ValidationError({
					code: 'VALIDATION_ERROR',
					message: 'Validasi gagal.',
					status: 422,
					fieldErrors: {
						code: ['Kode harus 2 sampai 10 huruf besar atau angka']
					}
				})
			);
		}

		const codeTaken = mockLocations.some((loc) => loc.id !== id && loc.code === dto.code);
		if (codeTaken) {
			return err(
				new ConflictError({
					code: 'LOCATION_CODE_TAKEN',
					message: 'Kode lokasi sudah digunakan.',
					status: 409
				})
			);
		}

		const updated: LocationDto = {
			...current,
			code: dto.code,
			name: dto.name,
			address: dto.address ?? null,
			city: dto.city ?? null,
			postal_code: dto.postal_code ?? null,
			phone: dto.phone ?? null,
			version: current.version + 1
		};
		mockLocations[index] = updated;
		return ok(mapLocationDtoToWarehouse(structuredClone(updated)));
	}
}
