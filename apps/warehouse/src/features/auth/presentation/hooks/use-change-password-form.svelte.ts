import { toast } from '@seduhan/ui';
import {
	AppError,
	isErrorCode,
	LockedError,
	mapApiError,
	type Result,
	type SessionProfile
} from '@seduhan/web-core';
import { applyServerErrors } from '@seduhan/web-kit';
import { defaults, setError, superForm } from 'sveltekit-superforms';
import { zod4 } from 'sveltekit-superforms/adapters';
import type { CredentialUseCases } from '$features/auth/application/credential.use-cases';
import { changePasswordSchema } from '$features/auth/domain/auth.schema';
import { lockedMessage } from '$features/auth/domain/locked-message';
import { session } from '$lib/shared/infrastructure/api';
import { useAuthMutations } from './use-auth-mutations.svelte';

export interface UseChangePasswordFormOptions {
	useCases?: CredentialUseCases;
	isForced?: () => boolean;
	onReloadProfile?: () => Promise<Result<SessionProfile>>;
	onSuccess?: (wasForced: boolean) => Promise<void> | void;
}

export function useChangePasswordForm(options: UseChangePasswordFormOptions = {}) {
	const mutations = useAuthMutations(options.useCases);
	const reloadProfile = options.onReloadProfile ?? (() => session.reloadProfile());

	const form = superForm(defaults(zod4(changePasswordSchema)), {
		SPA: true,
		applyAction: false,
		validators: zod4(changePasswordSchema),
		resetForm: false,
		async onUpdate({ form: validated }) {
			if (!validated.valid) return;
			validated.message = undefined;

			const wasForced = options.isForced?.() ?? Boolean(session.profile?.user.mustChangePassword);

			try {
				await mutations.changePassword.mutateAsync({
					currentPassword: validated.data.currentPassword,
					newPassword: validated.data.newPassword
				});
			} catch (error) {
				const appError = error instanceof AppError ? error : mapApiError(error);
				if (isErrorCode(appError, 'CURRENT_PASSWORD_WRONG')) {
					setError(validated, 'currentPassword', appError.message);
					return;
				}
				if (appError instanceof LockedError) {
					validated.message = lockedMessage(appError.lockedUntil, appError.message);
					return;
				}
				const unmatched = applyServerErrors(validated, appError, {
					keyMap: {
						current_password: 'currentPassword',
						new_password: 'newPassword'
					},
					labels: {
						currentPassword: 'Password saat ini',
						newPassword: 'Password baru',
						confirmPassword: 'Konfirmasi password baru'
					}
				});
				validated.message = [appError.message, ...unmatched].filter(Boolean).join('; ');
				return;
			}

			await reloadProfile();

			if (wasForced) {
				await options.onSuccess?.(true);
				return;
			}

			form.reset();
			toast.success('Password berhasil diubah');
			await options.onSuccess?.(false);
		}
	});

	return {
		form: form.form,
		errors: form.errors,
		constraints: form.constraints,
		enhance: form.enhance,
		message: form.message,
		submitting: form.submitting
	};
}
