import type { Result } from '@seduhan/web-core';

export interface CredentialRepository {
	login(identifier: string, password: string): Promise<Result<{ accessToken: string }>>;
	changePassword(currentPassword: string, newPassword: string): Promise<Result<void>>;
}
