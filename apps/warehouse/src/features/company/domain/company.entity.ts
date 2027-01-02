export interface TaxStatus {
	isPkp: boolean;
	pkpSince: string | null;
	locked: boolean;
}

export interface Company {
	id: string;
	name: string;
	legalName: string | null;
	address: string | null;
	city: string | null;
	postalCode: string | null;
	phone: string | null;
	email: string | null;
	npwp: string | null;
	tax: TaxStatus;
	timezone: string;
	currency: 'IDR';
	version: number;
}

export interface Warehouse {
	id: string;
	code: string;
	name: string;
	address: string | null;
	city: string | null;
	postalCode: string | null;
	phone: string | null;
	version: number;
}

export interface LocationOption {
	id: string;
	code: string;
	name: string;
}
