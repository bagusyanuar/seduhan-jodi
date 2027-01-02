import type { Result } from '@seduhan/web-core';
import type { AccountSession } from './account-session.entity';

export interface AccountRepository {
	updateName(name: string): Promise<Result<void>>;
	listSessions(): Promise<Result<AccountSession[]>>;
	revokeSession(id: string): Promise<Result<void>>;
	logoutAll(): Promise<Result<void>>;
}
