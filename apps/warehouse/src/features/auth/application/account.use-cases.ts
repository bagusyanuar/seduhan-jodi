import type { Result } from '@seduhan/web-core';
import type { AccountSession } from '../domain/account-session.entity';
import type { AccountRepository } from '../domain/account.repository';
import { accountRepository } from './account.container';

export interface AccountUseCases {
	updateName(name: string): Promise<Result<void>>;
	listSessions(): Promise<Result<AccountSession[]>>;
	revokeSession(id: string): Promise<Result<void>>;
	logoutAll(): Promise<Result<void>>;
}

export function createAccountUseCases(repository: AccountRepository): AccountUseCases {
	return {
		updateName: (name) => repository.updateName(name),
		listSessions: () => repository.listSessions(),
		revokeSession: (id) => repository.revokeSession(id),
		logoutAll: () => repository.logoutAll()
	};
}

export const accountUseCases: AccountUseCases = createAccountUseCases(accountRepository);
