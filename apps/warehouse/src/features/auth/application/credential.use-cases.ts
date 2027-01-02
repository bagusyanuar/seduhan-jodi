import type { Result } from '@seduhan/web-core';
import type { CredentialRepository } from '../domain/credential.repository';
import { credentialRepository } from './credential.container';

export interface CredentialUseCases {
	login(identifier: string, password: string): Promise<Result<{ accessToken: string }>>;
	changePassword(currentPassword: string, newPassword: string): Promise<Result<void>>;
}

export function createCredentialUseCases(repository: CredentialRepository): CredentialUseCases {
	return {
		login: (identifier, password) => repository.login(identifier, password),
		changePassword: (currentPassword, newPassword) =>
			repository.changePassword(currentPassword, newPassword)
	};
}

export const credentialUseCases: CredentialUseCases =
	createCredentialUseCases(credentialRepository);
