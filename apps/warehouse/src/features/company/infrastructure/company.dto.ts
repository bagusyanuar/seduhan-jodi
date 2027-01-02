import { defineDto, isoDateSchema } from '@seduhan/web-core';
import { z } from 'zod';

export const taxStatusDto = defineDto(
	'org/company#TaxStatus',
	z.object({
		is_pkp: z.boolean(),
		pkp_since: isoDateSchema.nullable().optional(),
		locked: z.boolean()
	})
);
export type TaxStatusDto = z.output<typeof taxStatusDto>;

export const companyDto = defineDto(
	'org/company#Company',
	z.object({
		id: z.uuid(),
		name: z.string(),
		legal_name: z.string().nullable().optional(),
		address: z.string().nullable().optional(),
		city: z.string().nullable().optional(),
		postal_code: z.string().nullable().optional(),
		phone: z.string().nullable().optional(),
		email: z.email().nullable().optional(),
		npwp: z
			.string()
			.regex(/^[0-9]{15,16}$/)
			.nullable()
			.optional(),
		tax: taxStatusDto,
		timezone: z.string(),
		currency: z.enum(['IDR']),
		version: z.number().int().min(1)
	})
);
export type CompanyDto = z.output<typeof companyDto>;

export const updateCompanyRequestDto = defineDto(
	'org/company#UpdateCompanyRequest',
	z.object({
		name: z.string().min(1).max(150),
		legal_name: z.string().max(200).nullable().optional(),
		address: z.string().nullable().optional(),
		city: z.string().max(100).nullable().optional(),
		postal_code: z.string().max(10).nullable().optional(),
		phone: z.string().max(30).nullable().optional(),
		email: z.email().max(254).nullable().optional(),
		npwp: z.string().nullable().optional(),
		version: z.number().int().min(1)
	})
);
export type UpdateCompanyRequestDto = z.output<typeof updateCompanyRequestDto>;

export const locationDto = defineDto(
	'org/company#Location',
	z.object({
		id: z.uuid(),
		type: z.enum(['warehouse', 'outlet']),
		code: z.string().regex(/^[A-Z0-9]{2,10}$/),
		name: z.string(),
		address: z.string().nullable().optional(),
		city: z.string().nullable().optional(),
		postal_code: z.string().nullable().optional(),
		phone: z.string().nullable().optional(),
		status: z.enum(['active', 'inactive']),
		version: z.number().int().min(1)
	})
);
export type LocationDto = z.output<typeof locationDto>;

export const updateLocationRequestDto = defineDto(
	'org/company#UpdateLocationRequest',
	z.object({
		code: z.string().regex(/^[A-Z0-9]{2,10}$/),
		name: z.string().min(1).max(150),
		address: z.string().nullable().optional(),
		city: z.string().max(100).nullable().optional(),
		postal_code: z.string().max(10).nullable().optional(),
		phone: z.string().max(30).nullable().optional(),
		version: z.number().int().min(1)
	})
);
export type UpdateLocationRequestDto = z.output<typeof updateLocationRequestDto>;

export const locationLookupItemDto = defineDto(
	'org/company#LocationLookupItem',
	z.object({
		id: z.uuid(),
		code: z.string(),
		name: z.string(),
		type: z.enum(['warehouse', 'outlet'])
	})
);
export type LocationLookupItemDto = z.output<typeof locationLookupItemDto>;
