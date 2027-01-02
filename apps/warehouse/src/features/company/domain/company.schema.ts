import { z } from 'zod';

export interface CompanyProfileInput {
	name: string;
	legalName: string;
	address: string;
	city: string;
	postalCode: string;
	phone: string;
	email: string;
	npwp: string;
}

export interface UpdateCompanyInput extends CompanyProfileInput {
	version: number;
}

export interface WarehouseInput {
	code: string;
	name: string;
	address: string;
	city: string;
	postalCode: string;
	phone: string;
}

export interface UpdateWarehouseInput extends WarehouseInput {
	version: number;
}

const optionalEmail = z
	.string()
	.trim()
	.max(254, 'Email maksimal 254 karakter')
	.refine((v) => v === '' || z.email().safeParse(v).success, 'Format email tidak valid');

const optionalNpwp = z
	.string()
	.trim()
	.transform((v) => v.replace(/[.-]/g, ''))
	.refine((v) => v === '' || /^[0-9]{15,16}$/.test(v), 'NPWP harus 15 atau 16 digit angka');

export const companyProfileSchema = z.object({
	name: z
		.string()
		.trim()
		.min(1, 'Nama company wajib diisi')
		.max(150, 'Nama company maksimal 150 karakter'),
	legalName: z.string().trim().max(200, 'Nama badan usaha maksimal 200 karakter'),
	address: z.string().trim(),
	city: z.string().trim().max(100, 'Kota maksimal 100 karakter'),
	postalCode: z.string().trim().max(10, 'Kode pos maksimal 10 karakter'),
	phone: z.string().trim().max(30, 'Telepon maksimal 30 karakter'),
	email: optionalEmail,
	npwp: optionalNpwp
}) satisfies z.ZodType<CompanyProfileInput>;

export const warehouseSchema = z.object({
	code: z
		.string()
		.trim()
		.regex(/^[A-Z0-9]{2,10}$/, 'Kode harus 2 sampai 10 huruf besar atau angka'),
	name: z
		.string()
		.trim()
		.min(1, 'Nama gudang wajib diisi')
		.max(150, 'Nama gudang maksimal 150 karakter'),
	address: z.string().trim(),
	city: z.string().trim().max(100, 'Kota maksimal 100 karakter'),
	postalCode: z.string().trim().max(10, 'Kode pos maksimal 10 karakter'),
	phone: z.string().trim().max(30, 'Telepon maksimal 30 karakter')
}) satisfies z.ZodType<WarehouseInput>;
