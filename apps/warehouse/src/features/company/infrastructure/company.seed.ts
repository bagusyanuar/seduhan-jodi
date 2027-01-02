import { companyDto, locationDto, type CompanyDto, type LocationDto } from './company.dto';

export const SEED_COMPANY: CompanyDto = companyDto.parse({
	id: '0195a1b2-0000-7000-8000-000000000002',
	name: 'PT Yuli Distribusi',
	legal_name: 'PT Yuli Distribusi Nusantara',
	address: 'Jl. Raya Industri No. 18',
	city: 'Surabaya',
	postal_code: null,
	phone: '031-5550199',
	email: null,
	npwp: null,
	tax: {
		is_pkp: false,
		pkp_since: null,
		locked: true
	},
	timezone: 'Asia/Jakarta',
	currency: 'IDR',
	version: 1
});

export const SEED_WAREHOUSE: LocationDto = locationDto.parse({
	id: '0195a1b2-0000-7000-8000-000000000010',
	type: 'warehouse',
	code: 'GDG',
	name: 'Gudang Utama Surabaya',
	address: 'Jl. Raya Industri No. 18',
	city: 'Surabaya',
	postal_code: null,
	phone: null,
	status: 'active',
	version: 1
});
