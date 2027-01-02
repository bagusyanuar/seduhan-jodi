import { createMutation, useQueryClient } from '@tanstack/svelte-query';
import type { Result } from '@seduhan/web-core';
import { companyUseCases } from '$features/company/application/company.container';
import type { CompanyUseCases } from '$features/company/application/company.use-cases';
import type {
	UpdateCompanyInput,
	UpdateWarehouseInput
} from '$features/company/domain/company.schema';
import { companyKeys, locationLookupKeys } from './company.query-keys';

function unwrap<T>(result: Result<T>): T {
	if (!result.success) throw result.error;
	return result.data;
}

export function useCompanyMutations(useCases: CompanyUseCases = companyUseCases) {
	const queryClient = useQueryClient();

	const updateCompany = createMutation(() => ({
		mutationFn: async (input: UpdateCompanyInput) => unwrap(await useCases.update(input)),
		onSuccess: (updated) => {
			queryClient.setQueryData(companyKeys.detail(), updated);
		}
	}));

	const updateWarehouse = createMutation(() => ({
		mutationFn: async ({ id, input }: { id: string; input: UpdateWarehouseInput }) =>
			unwrap(await useCases.updateWarehouse(id, input)),
		onSuccess: (updated) => {
			queryClient.setQueryData(companyKeys.warehouse(), updated);
			void queryClient.invalidateQueries({ queryKey: locationLookupKeys.all });
		}
	}));

	return {
		updateCompany,
		updateWarehouse
	};
}
