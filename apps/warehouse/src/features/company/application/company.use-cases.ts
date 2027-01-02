import type { CompanyRepository } from '../domain/company.repository';
import type { UpdateCompanyInput, UpdateWarehouseInput } from '../domain/company.schema';

export function createCompanyUseCases(repository: CompanyRepository) {
	return {
		get: () => repository.get(),
		update: (input: UpdateCompanyInput) => repository.update(input),
		getWarehouse: () => repository.getWarehouse(),
		updateWarehouse: (id: string, input: UpdateWarehouseInput) =>
			repository.updateWarehouse(id, input)
	};
}

export type CompanyUseCases = ReturnType<typeof createCompanyUseCases>;
