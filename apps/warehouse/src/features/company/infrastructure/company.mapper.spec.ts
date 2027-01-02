import { describe, expect, it } from 'vitest';
import {
	mapCompanyDtoToEntity,
	mapLocationDtoToWarehouse,
	mapLocationLookupDtoToOption,
	mapUpdateCompanyInputToDto,
	mapUpdateWarehouseInputToDto
} from './company.mapper';

describe('company.mapper', () => {
	it('maps missing optional company DTO fields to null', () => {
		const entity = mapCompanyDtoToEntity({
			id: '0195a1b2-0000-7000-8000-000000000002',
			name: 'PT Yuli',
			tax: { is_pkp: false, locked: true },
			timezone: 'Asia/Jakarta',
			currency: 'IDR',
			version: 1
		});

		expect(entity).toEqual({
			id: '0195a1b2-0000-7000-8000-000000000002',
			name: 'PT Yuli',
			legalName: null,
			address: null,
			city: null,
			postalCode: null,
			phone: null,
			email: null,
			npwp: null,
			tax: { isPkp: false, pkpSince: null, locked: true },
			timezone: 'Asia/Jakarta',
			currency: 'IDR',
			version: 1
		});
	});

	it('maps empty company form strings to null and normalizes NPWP', () => {
		const dto = mapUpdateCompanyInputToDto({
			name: '  PT Yuli  ',
			legalName: '',
			address: '   ',
			city: 'Surabaya',
			postalCode: '',
			phone: '',
			email: '',
			npwp: '01.234.567.8-901.000',
			version: 2
		});

		expect(dto).toEqual({
			name: 'PT Yuli',
			legal_name: null,
			address: null,
			city: 'Surabaya',
			postal_code: null,
			phone: null,
			email: null,
			npwp: '012345678901000',
			version: 2
		});
	});

	it('maps missing optional location DTO fields to null', () => {
		const warehouse = mapLocationDtoToWarehouse({
			id: '0195a1b2-0000-7000-8000-000000000010',
			type: 'warehouse',
			code: 'GDG',
			name: 'Gudang Utama',
			status: 'active',
			version: 1
		});

		expect(warehouse).toEqual({
			id: '0195a1b2-0000-7000-8000-000000000010',
			code: 'GDG',
			name: 'Gudang Utama',
			address: null,
			city: null,
			postalCode: null,
			phone: null,
			version: 1
		});
	});

	it('maps empty warehouse form strings to null', () => {
		const dto = mapUpdateWarehouseInputToDto({
			code: 'GDG',
			name: '  Gudang Utama  ',
			address: '',
			city: '  ',
			postalCode: '60111',
			phone: '',
			version: 3
		});

		expect(dto).toEqual({
			code: 'GDG',
			name: 'Gudang Utama',
			address: null,
			city: null,
			postal_code: '60111',
			phone: null,
			version: 3
		});
	});

	it('maps location lookup item to LocationOption', () => {
		expect(
			mapLocationLookupDtoToOption({
				id: '0195a1b2-0000-7000-8000-000000000010',
				code: 'GDG',
				name: 'Gudang Utama',
				type: 'warehouse'
			})
		).toEqual({
			id: '0195a1b2-0000-7000-8000-000000000010',
			code: 'GDG',
			name: 'Gudang Utama'
		});
	});
});
