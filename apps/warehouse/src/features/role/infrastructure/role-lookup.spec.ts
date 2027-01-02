import { describe, expect, it } from 'vitest';
import { mapRoleLookupItemDtoToEntity } from './role-lookup.mapper';
import { RoleLookupRepositoryMock } from './role-lookup.repository.mock';
import { ROLE_SEEDS } from './role.seed';

describe('mapRoleLookupItemDtoToEntity', () => {
	it('maps missing or null code to null', () => {
		expect(
			mapRoleLookupItemDtoToEntity({
				id: '0195a1b2-0000-7000-8000-000000000107',
				name: 'Kurir'
			})
		).toEqual({
			id: '0195a1b2-0000-7000-8000-000000000107',
			name: 'Kurir',
			code: null
		});

		expect(
			mapRoleLookupItemDtoToEntity({
				id: '0195a1b2-0000-7000-8000-000000000107',
				name: 'Kurir',
				code: null
			})
		).toEqual({
			id: '0195a1b2-0000-7000-8000-000000000107',
			name: 'Kurir',
			code: null
		});
	});
});

describe('RoleLookupRepositoryMock', () => {
	it('returns only active roles and excludes inactive roles', async () => {
		const repo = new RoleLookupRepositoryMock();
		const result = await repo.listActive();

		expect(result.success).toBe(true);
		if (result.success) {
			const inactiveIds = ROLE_SEEDS.filter((r) => r.status === 'inactive').map((r) => r.id);
			expect(inactiveIds.length).toBeGreaterThan(0);
			expect(result.data.every((r) => !inactiveIds.includes(r.id))).toBe(true);
			expect(result.data).toHaveLength(ROLE_SEEDS.filter((r) => r.status === 'active').length);
		}
	});
});
