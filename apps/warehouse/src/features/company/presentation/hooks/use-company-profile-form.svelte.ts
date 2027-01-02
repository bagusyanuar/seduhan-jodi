import { toast } from '@seduhan/ui';
import {
	AppError,
	isErrorCode,
	mapApiError,
	type Result,
	type SessionProfile
} from '@seduhan/web-core';
import { applyServerErrors } from '@seduhan/web-kit';
import { defaults, superForm } from 'sveltekit-superforms';
import { zod4 } from 'sveltekit-superforms/adapters';
import { companyUseCases } from '$features/company/application/company.container';
import type { CompanyUseCases } from '$features/company/application/company.use-cases';
import type { Company } from '$features/company/domain/company.entity';
import {
	companyProfileSchema,
	type CompanyProfileInput
} from '$features/company/domain/company.schema';
import { session } from '$lib/shared/infrastructure/api';
import { useCompanyMutations } from './use-company-mutations.svelte';

export interface UseCompanyProfileFormOptions {
	useCases?: CompanyUseCases;
	initialCompany: Company;
	onReloadProfile?: () => Promise<Result<SessionProfile>>;
	onRefetchCompany?: () => Promise<Result<Company>>;
}

const fieldLabels: Record<keyof CompanyProfileInput, string> = {
	name: 'Nama company',
	legalName: 'Nama badan usaha',
	address: 'Alamat',
	city: 'Kota',
	postalCode: 'Kode pos',
	phone: 'Telepon',
	email: 'Email',
	npwp: 'NPWP'
};

function toFormValues(company: Company): CompanyProfileInput {
	return {
		name: company.name,
		legalName: company.legalName ?? '',
		address: company.address ?? '',
		city: company.city ?? '',
		postalCode: company.postalCode ?? '',
		phone: company.phone ?? '',
		email: company.email ?? '',
		npwp: company.npwp ?? ''
	};
}

export function useCompanyProfileForm(options: UseCompanyProfileFormOptions) {
	const useCases = options.useCases ?? companyUseCases;
	const mutations = useCompanyMutations(useCases);
	const reloadProfile = options.onReloadProfile ?? (() => session.reloadProfile());
	const refetchCompany = options.onRefetchCompany ?? (() => useCases.get());

	let currentVersion = $state(options.initialCompany.version);
	let profileReloadFailed = $state(false);
	let reloading = $state(false);
	let staleConflict = $state(false);

	const form = superForm(
		defaults(toFormValues(options.initialCompany), zod4(companyProfileSchema)),
		{
			SPA: true,
			applyAction: false,
			validators: zod4(companyProfileSchema),
			resetForm: false,
			async onUpdate({ form: validated }) {
				if (!validated.valid) return;
				validated.message = undefined;
				profileReloadFailed = false;
				staleConflict = false;

				let updated: Company;
				try {
					updated = await mutations.updateCompany.mutateAsync({
						...validated.data,
						version: currentVersion
					});
				} catch (error) {
					const appError = error instanceof AppError ? error : mapApiError(error);
					if (isErrorCode(appError, 'CONFLICT_STALE')) {
						staleConflict = true;
						validated.message = appError.message;
						return;
					}
					const unmatched = applyServerErrors(validated, appError, {
						keyMap: {
							name: 'name',
							legal_name: 'legalName',
							address: 'address',
							city: 'city',
							postal_code: 'postalCode',
							phone: 'phone',
							email: 'email',
							npwp: 'npwp'
						},
						labels: fieldLabels
					});
					validated.message = [appError.message, ...unmatched].filter(Boolean).join('; ');
					return;
				}

				currentVersion = updated.version;
				Object.assign(validated.data, toFormValues(updated));

				const reloadResult = await reloadProfile();
				if (!reloadResult.success) {
					profileReloadFailed = true;
					validated.message = 'Profil company sudah tersimpan, tetapi sesi gagal dimuat ulang.';
					return;
				}

				toast.success('Profil company berhasil disimpan');
			}
		}
	);

	async function retryReloadProfile(): Promise<void> {
		if (reloading) return;
		reloading = true;
		try {
			const reloadResult = await reloadProfile();
			if (!reloadResult.success) {
				form.message.set(
					'Profil company sudah tersimpan, tetapi sesi masih gagal dimuat ulang. Coba lagi.'
				);
				return;
			}
			profileReloadFailed = false;
			form.message.set(undefined);
			toast.success('Profil company berhasil disimpan');
		} finally {
			reloading = false;
		}
	}

	async function reloadStale(): Promise<void> {
		if (reloading) return;
		reloading = true;
		try {
			const result = await refetchCompany();
			if (!result.success) {
				form.message.set(result.error.message);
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
		get profileReloadFailed() {
			return profileReloadFailed;
		},
		get reloading() {
			return reloading;
		},
		get staleConflict() {
			return staleConflict;
		},
		retryReloadProfile,
		reloadStale
	};
}
