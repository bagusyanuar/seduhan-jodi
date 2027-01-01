import {
	err,
	mockDelay,
	ok,
	ValidationError,
	type PaginatedResult,
	type Result
} from '@seduhan/web-core';
import type { User } from '../domain/user.entity';
import type { UserListFilters, UserListParams, UserRepository } from '../domain/user.repository';
import type { RoleRefDto, UserListItemDto } from './user.dto';
import { mapUserListItemDtoToEntity } from './user.mapper';

const MOCK_DELAY_MS = 150;
const MAX_PER_PAGE = 100;

const ROLES: readonly RoleRefDto[] = [
	{ id: '0195a1b2-0000-7000-8000-000000000101', name: 'Admin Gudang', code: 'warehouse_admin' },
	{ id: '0195a1b2-0000-7000-8000-000000000102', name: 'Staf Gudang', code: 'warehouse_staff' },
	{ id: '0195a1b2-0000-7000-8000-000000000103', name: 'Keuangan', code: 'finance' },
	{ id: '0195a1b2-0000-7000-8000-000000000104', name: 'Kurir', code: null }
];

const SEED_NAMES: readonly [string, string][] = [
	['Adi Nugroho', 'adi.nugroho'],
	['Agus Pratama', 'agus.pratama'],
	['Aisyah Putri', 'aisyah.putri'],
	['Andi Wijaya', 'andi.wijaya'],
	['Anita Kusuma', 'anita.kusuma'],
	['Arif Hidayat', 'arif.hidayat'],
	['Ayu Lestari', 'ayu.lestari'],
	['Bagas Saputra', 'bagas.saputra'],
	['Bambang Susanto', 'bambang.susanto'],
	['Bayu Permana', 'bayu.permana'],
	['Budi Santoso', 'budi.santoso'],
	['Cahya Ramadhan', 'cahya.ramadhan'],
	['Citra Dewi', 'citra.dewi'],
	['Dani Kurniawan', 'dani.kurniawan'],
	['Dewi Anggraini', 'dewi.anggraini'],
	['Dian Kartika', 'dian.kartika'],
	['Dimas Prasetyo', 'dimas.prasetyo'],
	['Eka Wulandari', 'eka.wulandari'],
	['Eko Wahyudi', 'eko.wahyudi'],
	['Fajar Maulana', 'fajar.maulana'],
	['Fitri Handayani', 'fitri.handayani'],
	['Gilang Ramadhan', 'gilang.ramadhan'],
	['Hana Safitri', 'hana.safitri'],
	['Hendra Gunawan', 'hendra.gunawan'],
	['Indah Permata', 'indah.permata'],
	['Irfan Hakim', 'irfan.hakim'],
	['Joko Purnomo', 'joko.purnomo'],
	['Kartika Sari', 'kartika.sari'],
	['Larasati Utami', 'larasati.utami'],
	['Maya Puspita', 'maya.puspita'],
	['Nadia Rahma', 'nadia.rahma'],
	['Putra Mahendra', 'putra.mahendra'],
	['Rina Melati', 'rina.melati'],
	['Rizky Fauzan', 'rizky.fauzan'],
	['Siti Rahayu', 'siti.rahayu']
];

interface SeedRecord {
	dto: UserListItemDto;
	createdAtMs: number;
}

const SEED_RECORDS: readonly SeedRecord[] = SEED_NAMES.map(([name, username], index) => {
	const num = String(index + 1).padStart(2, '0');
	const role = ROLES[index % ROLES.length]!;
	const secondaryRole = index % 5 === 0 ? ROLES[(index + 1) % ROLES.length]! : null;
	const status = index % 7 === 6 ? 'inactive' : 'active';
	const hasEmail = index % 6 !== 5;
	const hasLogin = index % 4 !== 3;
	const createdAtMs = Date.UTC(2026, 0, 1 + index, 8, 0, 0);
	const lastLoginMs = Date.UTC(2026, 11, 1 + (index % 28), 9 + (index % 8), 15, 0);

	const dto: UserListItemDto = {
		id: `0195a1b2-0000-7000-8000-0000000010${num}`,
		name,
		username,
		email: hasEmail ? `${username}@yuli.example` : null,
		status,
		must_change_password: index % 9 === 0,
		last_login_at: hasLogin ? new Date(lastLoginMs).toISOString() : null,
		roles: secondaryRole ? [role, secondaryRole] : [role]
	};

	return { dto, createdAtMs };
});

export const MOCK_USER_SEEDS: readonly UserListItemDto[] = SEED_RECORDS.map((r) => r.dto);

function compareNullableTimestamp(
	a: string | null | undefined,
	b: string | null | undefined
): number {
	const ta = a ? Date.parse(a) : -1;
	const tb = b ? Date.parse(b) : -1;
	return ta - tb;
}

export class UserRepositoryMock implements UserRepository {
	async list(
		params: UserListParams,
		filters?: UserListFilters
	): Promise<Result<PaginatedResult<User>>> {
		await mockDelay(MOCK_DELAY_MS);

		if (params.page < 1) {
			return err(
				new ValidationError({
					code: 'VALIDATION_ERROR',
					message: 'Nomor halaman minimal 1.',
					status: 422,
					fieldErrors: { page: ['Minimal 1'] }
				})
			);
		}

		if (params.perPage < 1 || params.perPage > MAX_PER_PAGE) {
			return err(
				new ValidationError({
					code: 'VALIDATION_ERROR',
					message: `Jumlah data per halaman harus antara 1 dan ${MAX_PER_PAGE}.`,
					status: 422,
					fieldErrors: { per_page: [`Maksimal ${MAX_PER_PAGE}`] }
				})
			);
		}

		const query = params.search?.trim().toLowerCase() ?? '';
		const filtered = SEED_RECORDS.filter(({ dto }) => {
			if (filters?.status && dto.status !== filters.status) return false;
			if (filters?.roleId && !dto.roles.some((role) => role.id === filters.roleId)) return false;
			if (!query) return true;
			return (
				dto.name.toLowerCase().includes(query) ||
				dto.username.toLowerCase().includes(query) ||
				(dto.email?.toLowerCase().includes(query) ?? false)
			);
		});

		const sortBy = params.sortBy ?? 'name';
		const direction = params.sortOrder === 'desc' ? -1 : 1;

		const sorted = [...filtered].sort((a, b) => {
			let cmp = 0;
			switch (sortBy) {
				case 'name':
					cmp = a.dto.name.localeCompare(b.dto.name, 'id');
					break;
				case 'username':
					cmp = a.dto.username.localeCompare(b.dto.username, 'en');
					break;
				case 'created_at':
					cmp = a.createdAtMs - b.createdAtMs;
					break;
				case 'last_login_at':
					cmp = compareNullableTimestamp(a.dto.last_login_at, b.dto.last_login_at);
					break;
			}
			return cmp * direction;
		});

		const totalData = sorted.length;
		const totalPages = Math.max(1, Math.ceil(totalData / params.perPage));
		const start = (params.page - 1) * params.perPage;
		const paged = sorted.slice(start, start + params.perPage);

		return ok({
			items: paged.map((record) => mapUserListItemDtoToEntity(record.dto)),
			meta: {
				page: params.page,
				perPage: params.perPage,
				totalData,
				totalPages
			}
		});
	}
}
