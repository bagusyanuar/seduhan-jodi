import { isErrorCode } from '@seduhan/web-core';
import { afterEach, describe, expect, it } from 'vitest';
import {
	authRepositoryMock,
	mockRefresher,
	resetAuthMock,
	signInMock
} from './auth.repository.mock';

afterEach(resetAuthMock);

describe('mockRefresher', () => {
	it('fails with SESSION_INVALID until the user signs in', async () => {
		const result = await mockRefresher.refresh();
		expect(result.success).toBe(false);
		if (!result.success) expect(isErrorCode(result.error, 'SESSION_INVALID')).toBe(true);
	});

	it('returns the fake token after signInMock', async () => {
		const token = signInMock();
		const result = await mockRefresher.refresh();
		expect(result.success && result.data.access_token).toBe(token);
	});
});

describe('authRepositoryMock', () => {
	it('rejects getMe for a visitor', async () => {
		const result = await authRepositoryMock.getMe();
		expect(result.success).toBe(false);
	});

	it('gives the mock user every org permission after sign in', async () => {
		signInMock();
		const result = await authRepositoryMock.getMe();
		expect(result.success).toBe(true);
		if (result.success) {
			expect(result.data.permissions.has('org.company_tax.manage')).toBe(true);
			expect(result.data.permissions.size).toBe(8);
		}
	});

	it('ends the mock session on logout', async () => {
		signInMock();
		await authRepositoryMock.logout();
		expect((await mockRefresher.refresh()).success).toBe(false);
	});
});
