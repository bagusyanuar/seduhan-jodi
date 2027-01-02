import { isErrorCode, ValidationError } from '@seduhan/web-core';
import { describe, expect, it } from 'vitest';
import { ROLE_SEEDS } from '$features/role/infrastructure/role.seed';
import { userListItemDto } from './user.dto';
import { UserRepositoryMock } from './user.repository.mock';
import { MOCK_USER_SEEDS } from './user.seed';

describe('UserRepositoryMock', () => {
	const repo = new UserRepositoryMock();

	it('validates every seed against userListItemDto', () => {
		expect(MOCK_USER_SEEDS.length).toBe(35);
		for (const seed of MOCK_USER_SEEDS) {
			expect(() => userListItemDto.parse(seed)).not.toThrow();
		}
	});

	it('searches name, username, and email case-insensitively', async () => {
		const byName = await repo.list({ page: 1, perPage: 10, search: 'SITI RAHAYU' });
		const byUsername = await repo.list({ page: 1, perPage: 10, search: 'BUDI.SANTOSO' });
		const byEmail = await repo.list({ page: 1, perPage: 10, search: 'FAJAR.MAULANA@YULI' });

		expect(byName.success && byName.data.items.some((u) => u.username === 'siti.rahayu')).toBe(
			true
		);
		expect(
			byUsername.success && byUsername.data.items.some((u) => u.username === 'budi.santoso')
		).toBe(true);
		expect(byEmail.success && byEmail.data.items.some((u) => u.username === 'fajar.maulana')).toBe(
			true
		);
	});

	it('filters by status', async () => {
		const inactive = await repo.list({ page: 1, perPage: 50 }, { status: 'inactive' });
		expect(inactive.success).toBe(true);
		if (inactive.success) {
			expect(inactive.data.items.length).toBeGreaterThan(0);
			expect(inactive.data.items.every((u) => u.status === 'inactive')).toBe(true);
		}
	});

	it('sorts by name ascending and descending', async () => {
		const asc = await repo.list({ page: 1, perPage: 10, sortBy: 'name', sortOrder: 'asc' });
		const desc = await repo.list({ page: 1, perPage: 10, sortBy: 'name', sortOrder: 'desc' });

		expect(asc.success && asc.data.items[0]?.name).toBe('Adi Nugroho');
		expect(desc.success && desc.data.items[0]?.name).toBe('Siti Rahayu');
	});

	it('sorts last_login_at with nulls last on asc and nulls first on desc', async () => {
		const asc = await repo.list({
			page: 1,
			perPage: 35,
			sortBy: 'last_login_at',
			sortOrder: 'asc'
		});
		const desc = await repo.list({
			page: 1,
			perPage: 35,
			sortBy: 'last_login_at',
			sortOrder: 'desc'
		});

		expect(asc.success && asc.data.items[0]?.lastLoginAt).not.toBeNull();
		expect(asc.success && asc.data.items.at(-1)?.lastLoginAt).toBeNull();
		expect(desc.success && desc.data.items[0]?.lastLoginAt).toBeNull();
		expect(desc.success && desc.data.items.at(-1)?.lastLoginAt).not.toBeNull();
	});

	it('paginates page 2 of 10 with items 11 to 20 and totalPages 4', async () => {
		const page1 = await repo.list({ page: 1, perPage: 10, sortBy: 'name', sortOrder: 'asc' });
		const page2 = await repo.list({ page: 2, perPage: 10, sortBy: 'name', sortOrder: 'asc' });

		expect(page1.success && page1.data.items).toHaveLength(10);
		expect(page2.success).toBe(true);
		if (page1.success && page2.success) {
			expect(page2.data.items).toHaveLength(10);
			expect(page2.data.meta.totalData).toBe(35);
			expect(page2.data.meta.totalPages).toBe(4);
			expect(page2.data.items[0]?.id).not.toBe(page1.data.items[9]?.id);
			expect(
				page2.data.items[0]?.name.localeCompare(page1.data.items[9]!.name, 'id')
			).toBeGreaterThan(0);
		}
	});

	it('fails with VALIDATION_ERROR when perPage is 101', async () => {
		const result = await repo.list({ page: 1, perPage: 101 });
		expect(result.success).toBe(false);
		if (!result.success) {
			expect(isErrorCode(result.error, 'VALIDATION_ERROR')).toBe(true);
		}
	});

	it('creates a user and includes it in subsequent list calls', async () => {
		const instance = new UserRepositoryMock();
		const staffRole = ROLE_SEEDS.find((r) => r.code === 'warehouse_staff')!;

		const created = await instance.create({
			name: 'Andi Gudang',
			username: 'andi.gudang',
			email: '',
			roleIds: [staffRole.id]
		});

		expect(created.success).toBe(true);
		if (created.success) {
			expect(created.data.temporaryPassword).toBe('Sementara#2027');
			expect(created.data.user.username).toBe('andi.gudang');
			expect(created.data.user.email).toBeNull();
		}

		const listed = await instance.list({ page: 1, perPage: 10, search: 'andi.gudang' });
		expect(listed.success && listed.data.items.some((u) => u.username === 'andi.gudang')).toBe(
			true
		);
	});

	it('rejects duplicate username and email even when the existing user is inactive', async () => {
		const inactiveSeed = MOCK_USER_SEEDS.find((u) => u.status === 'inactive' && u.email)!;
		const staffRole = ROLE_SEEDS.find((r) => r.code === 'warehouse_staff')!;

		const dupUsername = await repo.create({
			name: 'Duplikat Username',
			username: inactiveSeed.username,
			email: 'unik@yuli.example',
			roleIds: [staffRole.id]
		});
		expect(dupUsername.success).toBe(false);
		if (!dupUsername.success) {
			expect(isErrorCode(dupUsername.error, 'USERNAME_TAKEN')).toBe(true);
			expect(dupUsername.error.message).toBe('Username sudah digunakan user lain');
		}

		const dupEmail = await repo.create({
			name: 'Duplikat Email',
			username: 'user.unik.baru',
			email: inactiveSeed.email!,
			roleIds: [staffRole.id]
		});
		expect(dupEmail.success).toBe(false);
		if (!dupEmail.success) {
			expect(isErrorCode(dupEmail.error, 'EMAIL_TAKEN')).toBe(true);
			expect(dupEmail.error.message).toBe('Email sudah digunakan user lain');
		}
	});

	it('rejects assigning Owner role when caller is not Owner, before checking duplicate username', async () => {
		const nonOwnerRepo = new UserRepositoryMock(() => false);
		const ownerRole = ROLE_SEEDS.find((r) => r.code === 'owner')!;
		const existingSeed = MOCK_USER_SEEDS[0]!;

		const result = await nonOwnerRepo.create({
			name: 'Calon Owner',
			username: existingSeed.username,
			email: existingSeed.email ?? '',
			roleIds: [ownerRole.id]
		});

		expect(result.success).toBe(false);
		if (!result.success) {
			expect(isErrorCode(result.error, 'OWNER_ONLY')).toBe(true);
			expect(result.error.message).toBe('Hanya Owner yang dapat mengelola akun atau role Owner');
		}
	});

	it('rejects inactive role with VALIDATION_ERROR on role_ids', async () => {
		const inactiveRole = ROLE_SEEDS.find((r) => r.status === 'inactive')!;

		const result = await repo.create({
			name: 'Pakai Role Nonaktif',
			username: 'role.nonaktif',
			email: '',
			roleIds: [inactiveRole.id]
		});

		expect(result.success).toBe(false);
		if (!result.success) {
			expect(result.error).toBeInstanceOf(ValidationError);
			expect(result.error.message).toBe('Data yang dikirim belum valid');
			if (result.error instanceof ValidationError) {
				expect(result.error.fieldErrors).toHaveProperty('role_ids');
			}
		}
	});
});
