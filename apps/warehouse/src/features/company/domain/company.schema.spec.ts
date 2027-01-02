import { describe, expect, it } from 'vitest';
import { companyProfileSchema, warehouseSchema } from './company.schema';

describe('companyProfileSchema', () => {
	const baseProfile = {
		name: 'PT Yuli Distribusi',
		legalName: '',
		address: '',
		city: '',
		postalCode: '',
		phone: '',
		email: '',
		npwp: ''
	};

	it('normalizes NPWP by stripping dots and hyphens', () => {
		const result = companyProfileSchema.safeParse({
			...baseProfile,
			npwp: '01.234.567.8-901.000'
		});
		expect(result.success).toBe(true);
		if (result.success) {
			expect(result.data.npwp).toBe('012345678901000');
		}
	});

	it('accepts 16-digit NPWP and empty NPWP', () => {
		expect(
			companyProfileSchema.safeParse({ ...baseProfile, npwp: '1234567890123456' }).success
		).toBe(true);
		expect(companyProfileSchema.safeParse({ ...baseProfile, npwp: '' }).success).toBe(true);
	});

	it('rejects NPWP with letters, 14 digits, or 17 digits', () => {
		for (const bad of ['01.234.567.8-901.00A', '12345678901234', '12345678901234567']) {
			const result = companyProfileSchema.safeParse({ ...baseProfile, npwp: bad });
			expect(result.success).toBe(false);
		}
	});

	it('rejects only spaces as company name and trims all text', () => {
		expect(companyProfileSchema.safeParse({ ...baseProfile, name: '   ' }).success).toBe(false);

		const result = companyProfileSchema.safeParse({
			...baseProfile,
			name: '  PT Yuli  ',
			city: '  Surabaya  ',
			email: '  admin@yuli.example  '
		});
		expect(result.success).toBe(true);
		if (result.success) {
			expect(result.data.name).toBe('PT Yuli');
			expect(result.data.city).toBe('Surabaya');
			expect(result.data.email).toBe('admin@yuli.example');
		}
	});
});

describe('warehouseSchema', () => {
	const baseWarehouse = {
		code: 'GDG',
		name: 'Gudang Utama',
		address: '',
		city: '',
		postalCode: '',
		phone: ''
	};

	it('accepts 2 to 10 uppercase alphanumeric code', () => {
		expect(warehouseSchema.safeParse(baseWarehouse).success).toBe(true);
		expect(warehouseSchema.safeParse({ ...baseWarehouse, code: 'GDG01' }).success).toBe(true);
	});

	it('rejects gdg-1, lowercase code, and out-of-range length', () => {
		for (const bad of ['gdg-1', 'gdg', 'A', 'ABCDEFGHIJK']) {
			expect(warehouseSchema.safeParse({ ...baseWarehouse, code: bad }).success).toBe(false);
		}
	});

	it('rejects only spaces as warehouse name and trims text', () => {
		expect(warehouseSchema.safeParse({ ...baseWarehouse, name: '   ' }).success).toBe(false);

		const result = warehouseSchema.safeParse({
			...baseWarehouse,
			name: '  Gudang Baru  ',
			address: '  Jl. Industri  '
		});
		expect(result.success).toBe(true);
		if (result.success) {
			expect(result.data.name).toBe('Gudang Baru');
			expect(result.data.address).toBe('Jl. Industri');
		}
	});
});
