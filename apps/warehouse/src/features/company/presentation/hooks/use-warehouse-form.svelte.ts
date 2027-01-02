import { toast } from '@seduhan/ui';
import { AppError, isErrorCode, mapApiError, type Result } from '@seduhan/web-core';
import { applyServerErrors } from '@seduhan/web-kit';
import { defaults, setError, superForm } from 'sveltekit-superforms';
import { zod4 } from 'sveltekit-superforms/adapters';
import { companyUseCases } from '$features/company/application/company.container';
import type { CompanyUseCases } from '$features/company/application/company.use-cases';
import type { Warehouse } from '$features/company/domain/company.entity';
import { warehouseSchema, type WarehouseInput } from '$features/company/domain/company.schema';
import { useCompanyMutations } from './use-company-mutations.svelte';

export interface UseWarehouseFormOptions {
	useCases?: CompanyUseCases;
	initialWarehouse: Warehouse;
	onRefetchWarehouse?: () => Promise<Result<Warehouse | null>>;
}

const fieldLabels: Record<keyof WarehouseInput, string> = {
	code: 'Kode gudang',
	name: 'Nama gudang',
	address: 'Alamat',
	city: 'Kota',
	postalCode: 'Kode pos',
	phone: 'Telepon'
};

function toFormValues(warehouse: Warehouse): WarehouseInput {
	return {
		code: warehouse.code,
		name: warehouse.name,
		address: warehouse.address ?? '',
		city: warehouse.city ?? '',
		postalCode: warehouse.postalCode ?? '',
		phone: warehouse.phone ?? ''
	};
}

export function useWarehouseForm(options: UseWarehouseFormOptions) {
	const useCases = options.useCases ?? companyUseCases;
	const mutations = useCompanyMutations(useCases);
	const refetchWarehouse = options.onRefetchWarehouse ?? (() => useCases.getWarehouse());

	let currentVersion = $state(options.initialWarehouse.version);
	let reloading = $state(false);
	let staleConflict = $state(false);

	const form = superForm(defaults(toFormValues(options.initialWarehouse), zod4(warehouseSchema)), {
		SPA: true,
		applyAction: false,
		validators: zod4(warehouseSchema),
		resetForm: false,
		async onUpdate({ form: validated }) {
			if (!validated.valid) return;
			validated.message = undefined;
			staleConflict = false;

			let updated: Warehouse;
			try {
				updated = await mutations.updateWarehouse.mutateAsync({
					id: options.initialWarehouse.id,
					input: {
						...validated.data,
						version: currentVersion
					}
				});
			} catch (error) {
				const appError = error instanceof AppError ? error : mapApiError(error);
				if (isErrorCode(appError, 'CONFLICT_STALE')) {
					staleConflict = true;
					validated.message = appError.message;
					return;
				}
				if (isErrorCode(appError, 'LOCATION_CODE_TAKEN')) {
					setError(validated, 'code', appError.message);
					return;
				}
				const unmatched = applyServerErrors(validated, appError, {
					keyMap: {
						code: 'code',
						name: 'name',
						address: 'address',
						city: 'city',
						postal_code: 'postalCode',
						phone: 'phone'
					},
					labels: fieldLabels
				});
				validated.message = [appError.message, ...unmatched].filter(Boolean).join('; ');
				return;
			}

			currentVersion = updated.version;
			Object.assign(validated.data, toFormValues(updated));
			toast.success('Data gudang berhasil disimpan');
		}
	});

	async function reloadStale(): Promise<void> {
		if (reloading) return;
		reloading = true;
		try {
			const result = await refetchWarehouse();
			if (!result.success) {
				form.message.set(result.error.message);
				return;
			}
			if (!result.data) {
				form.message.set('Data gudang tidak ditemukan.');
				return;
			}
			staleConflict = false;
			currentVersion = result.data.version;
			form.message.set(undefined);
			form.form.set(toFormValues(result.data), { taint: false });
		} finally {
			reloading = false;
		}
	}

	return {
		form: form.form,
		errors: form.errors,
		constraints: form.constraints,
		enhance: form.enhance,
		message: form.message,
		submitting: form.submitting,
		get reloading() {
			return reloading;
		},
		get staleConflict() {
			return staleConflict;
		},
		reloadStale
	};
}
