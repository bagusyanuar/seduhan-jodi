import type { Result } from '@seduhan/web-core';
import { createMutation } from '@tanstack/svelte-query';
import {
	credentialUseCases,
	type CredentialUseCases
} from '$features/auth/application/credential.use-cases';
import type { LoginInput } from '$features/auth/domain/auth.schema';

function unwrap<T>(result: Result<T>): T {
	if (!result.success) throw result.error;
	return result.data;
}

export function useAuthMutations(useCases: CredentialUseCases = credentialUseCases) {
	const login = createMutation(() => ({
		mutationFn: async (input: LoginInput) =>
			unwrap(await useCases.login(input.identifier, input.password))
	}));

	const changePassword = createMutation(() => ({
		mutationFn: async (input: { currentPassword: string; newPassword: string }) =>
			unwrap(await useCases.changePassword(input.currentPassword, input.newPassword))
	}));

	return { login, changePassword };
}
