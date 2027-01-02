import {
	AppError,
	isErrorCode,
	LockedError,
	mapApiError,
	type Result,
	type SessionProfile
} from '@seduhan/web-core';
import { applyServerErrors } from '@seduhan/web-kit';
import { defaults, superForm } from 'sveltekit-superforms';
import { zod4 } from 'sveltekit-superforms/adapters';
import type { CredentialUseCases } from '$features/auth/application/credential.use-cases';
import { loginSchema } from '$features/auth/domain/auth.schema';
import { lockedMessage } from '$features/auth/domain/locked-message';
import { session } from '$lib/shared/infrastructure/api';
import { useAuthMutations } from './use-auth-mutations.svelte';

export interface UseLoginFormOptions {
	useCases?: CredentialUseCases;
	onSignIn?: (accessToken: string) => Promise<Result<SessionProfile>>;
	onSuccess?: () => Promise<void> | void;
}

export function useLoginForm(options: UseLoginFormOptions = {}) {
	const mutations = useAuthMutations(options.useCases);
	const signIn = options.onSignIn ?? ((accessToken: string) => session.signIn(accessToken));

	const form = superForm(defaults(zod4(loginSchema)), {
		SPA: true,
		applyAction: false,
		validators: zod4(loginSchema),
		resetForm: false,
		async onUpdate({ form: validated }) {
			if (!validated.valid) return;
			validated.message = undefined;

			let accessToken: string;
			try {
				const result = await mutations.login.mutateAsync(validated.data);
				accessToken = result.accessToken;
			} catch (error) {
				const appError = error instanceof AppError ? error : mapApiError(error);
				if (appError instanceof LockedError) {
					validated.message = lockedMessage(appError.lockedUntil, appError.message);
					return;
				}
				if (isErrorCode(appError, 'VALIDATION_ERROR')) {
					const unmatched = applyServerErrors(validated, appError, {
						labels: { identifier: 'Username atau email', password: 'Password' }
					});
					validated.message = [appError.message, ...unmatched].filter(Boolean).join('; ');
					return;
				}
				validated.message = appError.message;
				return;
			}

			const profileResult = await signIn(accessToken);
			if (!profileResult.success) {
				validated.message = profileResult.error.message;
				return;
			}

			await options.onSuccess?.();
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
