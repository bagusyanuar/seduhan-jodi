import type { Result } from '@seduhan/web-core';
import type { Company, Warehouse } from './company.entity';
import type { UpdateCompanyInput, UpdateWarehouseInput } from './company.schema';

export interface CompanyRepository {
	get(): Promise<Result<Company>>;
	update(input: UpdateCompanyInput): Promise<Result<Company>>;
	getWarehouse(): Promise<Result<Warehouse | null>>;
	updateWarehouse(id: string, input: UpdateWarehouseInput): Promise<Result<Warehouse>>;
}
