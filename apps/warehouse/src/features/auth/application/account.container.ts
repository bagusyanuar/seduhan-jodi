import { resolveRepository } from '@seduhan/web-core';
import { apiClient, MOCK_FLAGS } from '$lib/shared/infrastructure/api';
import type { AccountRepository } from '../domain/account.repository';
import { AccountRepositoryImpl } from '../infrastructure/account.repository.impl';
import { accountRepositoryMock } from '../infrastructure/auth.repository.mock';

export const accountRepository: AccountRepository = resolveRepository<AccountRepository>(
	MOCK_FLAGS.auth,
	() => accountRepositoryMock,
	() => new AccountRepositoryImpl(() => apiClient.http)
);
