import { AppError, isErrorCode, mapApiError } from '@seduhan/web-core';
import { applyServerErrors } from '@seduhan/web-kit';
import { defaults, setError, superForm } from 'sveltekit-superforms';
import { zod4 } from 'sveltekit-superforms/adapters';
import type { UserUseCases } from '../../application/user.use-cases';
import type { CreatedUser } from '../../domain/user.entity';
import { createUserSchema, userFieldLabels } from '../../domain/user.schema';
import { useUserMutations } from './use-user-mutations.svelte';

export interface UseUserFormOptions {
	getUseCases?: () => UserUseCases;
	onCreated: (created: CreatedUser) => Promise<void> | void;
}

export function useUserForm(options: UseUserFormOptions) {
	const mutations = useUserMutations(options.getUseCases);

	const form = superForm(defaults(zod4(createUserSchema)), {
		SPA: true,
		applyAction: false,
		dataType: 'json',
		validators: zod4(createUserSchema),
		resetForm: false,
		async onUpdate({ form: validated }) {
			if (!validated.valid) return;
			validated.message = undefined;

			let created: CreatedUser;
			try {
				created = await mutations.createUser.mutateAsync(validated.data);
			} catch (error) {
				const appError = error instanceof AppError ? error : mapApiError(error);
				if (isErrorCode(appError, 'USERNAME_TAKEN')) {
					setError(validated, 'username', appError.message);
					return;
				}
				if (isErrorCode(appError, 'EMAIL_TAKEN')) {
					setError(validated, 'email', appError.message);
					return;
				}
				if (isErrorCode(appError, 'VALIDATION_ERROR')) {
					const unmatched = applyServerErrors(validated, appError, {
						labels: userFieldLabels
					});
					validated.message = [appError.message, ...unmatched].filter(Boolean).join('; ');
					return;
				}
				validated.message = appError.message;
				return;
			}

			mutations.createUser.reset();
			await options.onCreated(created);
		}
	});

	function openCreate(): void {
		form.reset({
			data: {
				name: '',
				username: '',
				email: '',
				roleIds: []
			}
		});
	}

	return {
		form: form.form,
		errors: form.errors,
		constraints: form.constraints,
		enhance: form.enhance,
		message: form.message,
		submitting: form.submitting,
		submit: form.submit,
		openCreate
	};
}
