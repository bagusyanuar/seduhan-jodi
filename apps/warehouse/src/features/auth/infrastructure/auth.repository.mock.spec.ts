import { isErrorCode, LockedError } from '@seduhan/web-core';
import { afterEach, describe, expect, it } from 'vitest';
import {
	accountRepositoryMock,
	authRepositoryMock,
	credentialRepositoryMock,
	mockRefresher,
	resetAuthMock
} from './auth.repository.mock';

afterEach(resetAuthMock);

describe('mockRefresher', () => {
	it('fails with SESSION_INVALID until the user signs in', async () => {
		const result = await mockRefresher.refresh();
		expect(result.success).toBe(false);
		if (!result.success) expect(isErrorCode(result.error, 'SESSION_INVALID')).toBe(true);
	});

	it('returns the fake token after login', async () => {
		const loginResult = await credentialRepositoryMock.login('admin', 'Rahasia#2027');
		expect(loginResult.success).toBe(true);
		const refreshResult = await mockRefresher.refresh();
		expect(refreshResult.success && refreshResult.data.access_token).toBe('mock-access-token');
	});
});

describe('authRepositoryMock and credentialRepositoryMock', () => {
	it('rejects getMe for a visitor', async () => {
		const result = await authRepositoryMock.getMe();
		expect(result.success).toBe(false);
	});

	it('logs in admin (owner, all 8 org permissions) with trimmed case-insensitive identifier or email', async () => {
		const loginResult = await credentialRepositoryMock.login(
			'  ADMIN@yuli.example  ',
			'Rahasia#2027'
		);
		expect(loginResult.success).toBe(true);

		const me = await authRepositoryMock.getMe();
		expect(me.success).toBe(true);
		if (me.success) {
			expect(me.data.isOwner).toBe(true);
			expect(me.data.permissions.has('org.company_tax.manage')).toBe(true);
			expect(me.data.permissions.size).toBe(8);
		}
	});

	it('logs in kantor (all except org.company_tax.manage) and staf (no permissions)', async () => {
		await credentialRepositoryMock.login('kantor', 'Rahasia#2027');
		const kantor = await authRepositoryMock.getMe();
		expect(kantor.success).toBe(true);
		if (kantor.success) {
			expect(kantor.data.isOwner).toBe(false);
			expect(kantor.data.permissions.has('org.user.view')).toBe(true);
			expect(kantor.data.permissions.has('org.company_tax.manage')).toBe(false);
		}

		await credentialRepositoryMock.login('staf', 'Rahasia#2027');
		const staf = await authRepositoryMock.getMe();
		expect(staf.success).toBe(true);
		if (staf.success) {
			expect(staf.data.permissions.size).toBe(0);
		}
	});

	it('logs in baru with mustChangePassword and clears it after changePassword', async () => {
		await credentialRepositoryMock.login('baru', 'Sementara#2027');
		const before = await authRepositoryMock.getMe();
		expect(before.success && before.data.user.mustChangePassword).toBe(true);

		const wrongCurrent = await credentialRepositoryMock.changePassword('Salah#2027', 'Baru#2027');
		expect(!wrongCurrent.success && isErrorCode(wrongCurrent.error, 'CURRENT_PASSWORD_WRONG')).toBe(
			true
		);

		const same = await credentialRepositoryMock.changePassword('Sementara#2027', 'Sementara#2027');
		expect(!same.success && isErrorCode(same.error, 'VALIDATION_ERROR')).toBe(true);

		const changed = await credentialRepositoryMock.changePassword('Sementara#2027', 'Baru#2027!');
		expect(changed.success).toBe(true);

		const after = await authRepositoryMock.getMe();
		expect(after.success && after.data.user.mustChangePassword).toBe(false);
	});

	it('rejects terkunci with ACCOUNT_LOCKED', async () => {
		const res = await credentialRepositoryMock.login('terkunci', 'apapun');
		expect(res.success).toBe(false);
		if (!res.success) {
			expect(res.error).toBeInstanceOf(LockedError);
			expect(isErrorCode(res.error, 'ACCOUNT_LOCKED')).toBe(true);
		}
	});

	it('returns INVALID_CREDENTIALS through the 5th failure and locks on the 6th across username and email', async () => {
		for (let i = 1; i <= 5; i++) {
			const identifier = i % 2 === 0 ? 'admin@yuli.example' : 'admin';
			const res = await credentialRepositoryMock.login(identifier, 'salah');
			expect(res.success).toBe(false);
			if (!res.success) {
				expect(isErrorCode(res.error, 'INVALID_CREDENTIALS')).toBe(true);
			}
		}

		const sixth = await credentialRepositoryMock.login('admin@yuli.example', 'Rahasia#2027');
		expect(sixth.success).toBe(false);
		if (!sixth.success) {
			expect(sixth.error).toBeInstanceOf(LockedError);
			expect(isErrorCode(sixth.error, 'ACCOUNT_LOCKED')).toBe(true);
		}
	});

	it('ends the mock session on logout', async () => {
		await credentialRepositoryMock.login('admin', 'Rahasia#2027');
		await authRepositoryMock.logout();
		expect((await mockRefresher.refresh()).success).toBe(false);
	});
});

describe('accountRepositoryMock', () => {
	it('updates name and reflects it in getMe', async () => {
		await credentialRepositoryMock.login('admin', 'Rahasia#2027');
		const updated = await accountRepositoryMock.updateName('  Admin Baru  ');
		expect(updated.success).toBe(true);

		const me = await authRepositoryMock.getMe();
		expect(me.success && me.data.user.name).toBe('Admin Baru');
	});

	it('lists seeded tablet + current session, revokes a session, and returns NOT_FOUND for unknown id', async () => {
		await credentialRepositoryMock.login('admin', 'Rahasia#2027');
		const before = await accountRepositoryMock.listSessions();
		expect(before.success).toBe(true);
		if (!before.success) return;

		expect(before.data).toHaveLength(2);
		const other = before.data.find((s) => !s.isCurrent);
		expect(other).toBeDefined();
		if (!other) return;

		const revoked = await accountRepositoryMock.revokeSession(other.id);
		expect(revoked.success).toBe(true);

		const after = await accountRepositoryMock.listSessions();
		expect(after.success && after.data).toHaveLength(1);

		const unknown = await accountRepositoryMock.revokeSession(
			'0195a1b2-0000-7000-8000-999999999999'
		);
		expect(!unknown.success && isErrorCode(unknown.error, 'NOT_FOUND')).toBe(true);
	});

	it('ends the active session on logoutAll', async () => {
		await credentialRepositoryMock.login('admin', 'Rahasia#2027');
		const res = await accountRepositoryMock.logoutAll();
		expect(res.success).toBe(true);
		expect((await mockRefresher.refresh()).success).toBe(false);
		expect((await authRepositoryMock.getMe()).success).toBe(false);
	});

	it('leaves only the current session after changePassword', async () => {
		await credentialRepositoryMock.login('admin', 'Rahasia#2027');
		const before = await accountRepositoryMock.listSessions();
		expect(before.success && before.data).toHaveLength(2);

		await credentialRepositoryMock.changePassword('Rahasia#2027', 'Baru#2027!');
		const after = await accountRepositoryMock.listSessions();
		expect(after.success).toBe(true);
		if (after.success) {
			expect(after.data).toHaveLength(1);
			expect(after.data[0]?.isCurrent).toBe(true);
		}
	});
});
