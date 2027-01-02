import type { Company, LocationOption, Warehouse } from '../domain/company.entity';
import type { UpdateCompanyInput, UpdateWarehouseInput } from '../domain/company.schema';
import type {
	CompanyDto,
	LocationDto,
	LocationLookupItemDto,
	UpdateCompanyRequestDto,
	UpdateLocationRequestDto
} from './company.dto';

function emptyToNull(value: string): string | null {
	const trimmed = value.trim();
	return trimmed === '' ? null : trimmed;
}

export function mapCompanyDtoToEntity(dto: CompanyDto): Company {
	return {
		id: dto.id,
		name: dto.name,
		legalName: dto.legal_name ?? null,
		address: dto.address ?? null,
		city: dto.city ?? null,
		postalCode: dto.postal_code ?? null,
		phone: dto.phone ?? null,
		email: dto.email ?? null,
		npwp: dto.npwp ?? null,
		tax: {
			isPkp: dto.tax.is_pkp,
			pkpSince: dto.tax.pkp_since ?? null,
			locked: dto.tax.locked
		},
		timezone: dto.timezone,
		currency: dto.currency,
		version: dto.version
	};
}

export function mapUpdateCompanyInputToDto(input: UpdateCompanyInput): UpdateCompanyRequestDto {
	const normalizedNpwp = input.npwp.trim().replace(/[.-]/g, '');
	return {
		name: input.name.trim(),
		legal_name: emptyToNull(input.legalName),
		address: emptyToNull(input.address),
		city: emptyToNull(input.city),
		postal_code: emptyToNull(input.postalCode),
		phone: emptyToNull(input.phone),
		email: emptyToNull(input.email),
		npwp: normalizedNpwp === '' ? null : normalizedNpwp,
		version: input.version
	};
}

export function mapLocationDtoToWarehouse(dto: LocationDto): Warehouse {
	return {
		id: dto.id,
		code: dto.code,
		name: dto.name,
		address: dto.address ?? null,
		city: dto.city ?? null,
		postalCode: dto.postal_code ?? null,
		phone: dto.phone ?? null,
		version: dto.version
	};
}

export function mapUpdateWarehouseInputToDto(
	input: UpdateWarehouseInput
): UpdateLocationRequestDto {
	return {
		code: input.code.trim(),
		name: input.name.trim(),
		address: emptyToNull(input.address),
		city: emptyToNull(input.city),
		postal_code: emptyToNull(input.postalCode),
		phone: emptyToNull(input.phone),
		version: input.version
	};
}

export function mapLocationLookupDtoToOption(dto: LocationLookupItemDto): LocationOption {
	return {
		id: dto.id,
		code: dto.code,
		name: dto.name
	};
}
