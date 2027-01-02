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
import type { AccountUseCases } from '$features/auth/application/account.use-cases';
import { profileSchema } from '$features/auth/domain/profile.schema';
import { session } from '$lib/shared/infrastructure/api';
import { useAccountMutations } from './use-account-mutations.svelte';

export interface UseProfileFormOptions {
	useCases?: AccountUseCases;
	initialName: string;
	onReloadProfile?: () => Promise<Result<SessionProfile>>;
}

export function useProfileForm(options: UseProfileFormOptions) {
	const mutations = useAccountMutations(options.useCases);
	const reloadProfile = options.onReloadProfile ?? (() => session.reloadProfile());

	let profileReloadFailed = $state(false);
	let reloadingProfile = $state(false);
	let staleConflict = $state(false);

	const form = superForm(defaults({ name: options.initialName }, zod4(profileSchema)), {
		SPA: true,
		applyAction: false,
		validators: zod4(profileSchema),
		resetForm: false,
		async onUpdate({ form: validated }) {
			if (!validated.valid) return;
			validated.message = undefined;
			profileReloadFailed = false;
			staleConflict = false;

			try {
				await mutations.updateName.mutateAsync(validated.data.name);
			} catch (error) {
				const appError = error instanceof AppError ? error : mapApiError(error);
				if (isErrorCode(appError, 'CONFLICT_STALE')) {
					staleConflict = true;
					validated.message = appError.message;
					return;
				}
				const unmatched = applyServerErrors(validated, appError, {
					keyMap: { name: 'name' },
					labels: { name: 'Nama' }
				});
				validated.message = [appError.message, ...unmatched].filter(Boolean).join('; ');
				return;
			}

			const reloadResult = await reloadProfile();
			if (!reloadResult.success) {
				profileReloadFailed = true;
				validated.message = 'Nama sudah tersimpan, tetapi profil gagal dimuat ulang.';
				return;
			}

			validated.data.name = reloadResult.data.user.name;
			toast.success('Nama berhasil diubah');
		}
	});

	async function retryReloadProfile(): Promise<void> {
		if (reloadingProfile) return;
		reloadingProfile = true;
		try {
			const reloadResult = await reloadProfile();
			if (!reloadResult.success) {
				form.message.set(
					'Nama sudah tersimpan, tetapi profil masih gagal dimuat ulang. Coba lagi.'
				);
				return;
			}
			profileReloadFailed = false;
			form.message.set(undefined);
			form.form.update((d) => ({ ...d, name: reloadResult.data.user.name }), { taint: false });
			toast.success('Nama berhasil diubah');
		} finally {
			reloadingProfile = false;
		}
	}

	async function reloadStaleProfile(): Promise<void> {
		if (reloadingProfile) return;
		reloadingProfile = true;
		try {
			const reloadResult = await reloadProfile();
			if (!reloadResult.success) {
				form.message.set(reloadResult.error.message);
				return;
			}
			staleConflict = false;
			form.message.set(undefined);
			form.form.update((d) => ({ ...d, name: reloadResult.data.user.name }), { taint: false });
		} finally {
			reloadingProfile = false;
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
		get reloadingProfile() {
			return reloadingProfile;
		},
		get staleConflict() {
			return staleConflict;
		},
		retryReloadProfile,
		reloadStaleProfile
	};
}
