import { isErrorCode } from '@seduhan/web-core';
import { beforeEach, describe, expect, it } from 'vitest';
import {
	authRepositoryMock,
	credentialRepositoryMock,
	resetAuthMock,
	setMockCompanyName
} from '$features/auth/infrastructure/auth.repository.mock';
import { CompanyRepositoryMock, resetCompanyMock } from './company.repository.mock';

describe('CompanyRepositoryMock', () => {
	beforeEach(() => {
		resetAuthMock();
		resetCompanyMock();
	});

	it('rejects stale version on company update', async () => {
		const repo = new CompanyRepositoryMock();
		const res = await repo.update({
			name: 'PT Baru',
			legalName: '',
			address: '',
			city: '',
			postalCode: '',
			phone: '',
			email: '',
			npwp: '',
			version: 99
		});

		expect(res.success).toBe(false);
		if (!res.success) {
			expect(isErrorCode(res.error, 'CONFLICT_STALE')).toBe(true);
		}
	});

	it('propagates company rename to authRepositoryMock.getMe()', async () => {
		await credentialRepositoryMock.login('admin', 'Rahasia#2027');
		const repo = new CompanyRepositoryMock(setMockCompanyName);

		const current = await repo.get();
		expect(current.success).toBe(true);
		if (!current.success) return;

		const updated = await repo.update({
			name: 'PT Yuli Jaya',
			legalName: current.data.legalName ?? '',
			address: current.data.address ?? '',
			city: current.data.city ?? '',
			postalCode: current.data.postalCode ?? '',
			phone: current.data.phone ?? '',
			email: current.data.email ?? '',
			npwp: current.data.npwp ?? '',
			version: current.data.version
		});
		expect(updated.success).toBe(true);

		const me = await authRepositoryMock.getMe();
		expect(me.success).toBe(true);
		if (me.success) {
			expect(me.data.company.name).toBe('PT Yuli Jaya');
		}
	});

	it('enforces warehouse code rule and version check', async () => {
		const repo = new CompanyRepositoryMock();
		const wh = await repo.getWarehouse();
		expect(wh.success).toBe(true);
		if (!wh.success || !wh.data) return;

		const badCode = await repo.updateWarehouse(wh.data.id, {
			code: 'gdg-1',
			name: wh.data.name,
			address: '',
			city: '',
			postalCode: '',
			phone: '',
			version: wh.data.version
		});
		expect(badCode.success).toBe(false);
		if (!badCode.success) {
			expect(isErrorCode(badCode.error, 'VALIDATION_ERROR')).toBe(true);
		}

		const stale = await repo.updateWarehouse(wh.data.id, {
			code: 'GDG',
			name: wh.data.name,
			address: '',
			city: '',
			postalCode: '',
			phone: '',
			version: wh.data.version + 5
		});
		expect(stale.success).toBe(false);
		if (!stale.success) {
			expect(isErrorCode(stale.error, 'CONFLICT_STALE')).toBe(true);
		}
	});
});
