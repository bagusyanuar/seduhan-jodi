import { createQuery } from '@tanstack/svelte-query';
import { AppError, err, mapApiError, ok, type Result } from '@seduhan/web-core';
import { companyUseCases } from '$features/company/application/company.container';
import type { CompanyUseCases } from '$features/company/application/company.use-cases';
import type { Company, Warehouse } from '$features/company/domain/company.entity';
import { companyKeys } from './company.query-keys';

function toAppError(error: unknown): AppError {
	return error instanceof AppError ? error : mapApiError(error);
}

export function useCompany(useCases: CompanyUseCases = companyUseCases) {
	const companyQuery = createQuery(() => ({
		queryKey: companyKeys.detail(),
		queryFn: async () => {
			const result = await useCases.get();
			if (!result.success) throw result.error;
			return result.data;
		}
	}));

	const warehouseQuery = createQuery(() => ({
		queryKey: companyKeys.warehouse(),
		queryFn: async () => {
			const result = await useCases.getWarehouse();
			if (!result.success) throw result.error;
			return result.data;
		}
	}));

	async function refetchCompany(): Promise<Result<Company>> {
		const res = await companyQuery.refetch();
		if (res.isError) {
			return err(toAppError(res.error));
		}
		if (!res.data) {
			return err(
				new AppError({
					code: 'NOT_FOUND',
					message: 'Data company tidak ditemukan.',
					status: 404
				})
			);
		}
		return ok(res.data);
	}

	async function refetchWarehouse(): Promise<Result<Warehouse | null>> {
		const res = await warehouseQuery.refetch();
		if (res.isError) {
			return err(toAppError(res.error));
		}
		return ok(res.data ?? null);
	}

	return {
		companyQuery,
		warehouseQuery,
		refetchCompany,
		refetchWarehouse
	};
}
