import { resolveRepository } from '@seduhan/web-core';
import { apiClient, MOCK_FLAGS } from '$lib/shared/infrastructure/api';
import type { CredentialRepository } from '../domain/credential.repository';
import { CredentialRepositoryImpl } from '../infrastructure/auth.repository.impl';
import { credentialRepositoryMock } from '../infrastructure/auth.repository.mock';

export const credentialRepository: CredentialRepository = resolveRepository<CredentialRepository>(
	MOCK_FLAGS.auth,
	() => credentialRepositoryMock,
	() => new CredentialRepositoryImpl(() => apiClient.http)
);
