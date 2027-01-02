import type { Result } from '@seduhan/web-core';

export interface AccountSession {
	id: string;
	userAgent: string | null;
	ip: string | null;
	createdAt: Date;
	lastUsedAt: Date;
	isCurrent: boolean;
}

export interface AccountRepository {
	updateName(name: string): Promise<Result<void>>;
	listSessions(): Promise<Result<AccountSession[]>>;
	revokeSession(id: string): Promise<Result<void>>;
	logoutAll(): Promise<Result<void>>;
}
