import { describe, expect, it } from 'vitest';
import type { UserListItemDto, UserWithTemporaryPasswordDto } from './user.dto';
import {
	mapCreateUserInputToDto,
	mapUserListItemDtoToEntity,
	mapUserWithTemporaryPasswordDtoToEntity
} from './user.mapper';

describe('mapUserListItemDtoToEntity', () => {
	it('maps every field of a full DTO', () => {
		const dto: UserListItemDto = {
			id: '0195a1b2-0000-7000-8000-000000000010',
			name: 'Budi Santoso',
			username: 'budi.santoso',
			email: 'budi.santoso@yuli.example',
			status: 'active',
			must_change_password: true,
			last_login_at: '2026-12-01T09:15:00.000Z',
			roles: [{ id: '0195a1b2-0000-7000-8000-000000000101', name: 'Admin Gudang', code: 'admin' }]
		};

		const entity = mapUserListItemDtoToEntity(dto);

		expect(entity).toEqual({
			id: '0195a1b2-0000-7000-8000-000000000010',
			name: 'Budi Santoso',
			username: 'budi.santoso',
			email: 'budi.santoso@yuli.example',
			status: 'active',
			mustChangePassword: true,
			lastLoginAt: new Date('2026-12-01T09:15:00.000Z'),
			roles: [{ id: '0195a1b2-0000-7000-8000-000000000101', name: 'Admin Gudang', code: 'admin' }]
		});
	});

	it('maps null and absent last_login_at to null', () => {
		const base: UserListItemDto = {
			id: '0195a1b2-0000-7000-8000-000000000011',
			name: 'Siti Rahayu',
			username: 'siti.rahayu',
			status: 'inactive',
			roles: []
		};

		expect(mapUserListItemDtoToEntity({ ...base, last_login_at: null }).lastLoginAt).toBeNull();
		expect(mapUserListItemDtoToEntity(base).lastLoginAt).toBeNull();
	});

	it('defaults absent must_change_password to false', () => {
		const dto: UserListItemDto = {
			id: '0195a1b2-0000-7000-8000-000000000012',
			name: 'Adi Nugroho',
			username: 'adi.nugroho',
			status: 'active',
			roles: []
		};

		expect(mapUserListItemDtoToEntity(dto).mustChangePassword).toBe(false);
	});

	it('keeps null roles[].code as null', () => {
		const dto: UserListItemDto = {
			id: '0195a1b2-0000-7000-8000-000000000013',
			name: 'Joko Purnomo',
			username: 'joko.purnomo',
			status: 'active',
			roles: [{ id: '0195a1b2-0000-7000-8000-000000000104', name: 'Kurir', code: null }]
		};

		expect(mapUserListItemDtoToEntity(dto).roles).toEqual([
			{ id: '0195a1b2-0000-7000-8000-000000000104', name: 'Kurir', code: null }
		]);
	});
});

describe('mapCreateUserInputToDto', () => {
	it('maps empty email to null and normalizes name and username', () => {
		expect(
			mapCreateUserInputToDto({
				name: ' Andi Gudang ',
				username: ' Andi.Gudang ',
				email: '  ',
				roleIds: ['0195a1b2-0000-7000-8000-000000000103']
			})
		).toEqual({
			name: 'Andi Gudang',
			username: 'andi.gudang',
			email: null,
			role_ids: ['0195a1b2-0000-7000-8000-000000000103']
		});
	});
});

describe('mapUserWithTemporaryPasswordDtoToEntity', () => {
	it('maps user and temporary_password', () => {
		const dto: UserWithTemporaryPasswordDto = {
			user: {
				id: '0195a1b2-0000-7000-8000-000000000099',
				name: 'Andi Gudang',
				username: 'andi.gudang',
				email: null,
				status: 'active',
				must_change_password: true,
				last_login_at: null,
				roles: [{ id: '0195a1b2-0000-7000-8000-000000000103', name: 'Staf gudang' }],
				version: 1,
				active_session_count: 0,
				created_at: '2026-12-01T09:15:00.000Z',
				updated_at: '2026-12-01T09:15:00.000Z'
			},
			temporary_password: 'Sementara#2027'
		};

		expect(mapUserWithTemporaryPasswordDtoToEntity(dto)).toEqual({
			user: {
				id: '0195a1b2-0000-7000-8000-000000000099',
				name: 'Andi Gudang',
				username: 'andi.gudang',
				email: null,
				status: 'active',
				mustChangePassword: true,
				lastLoginAt: null,
				roles: [{ id: '0195a1b2-0000-7000-8000-000000000103', name: 'Staf gudang', code: null }]
			},
			temporaryPassword: 'Sementara#2027'
		});
	});
});
