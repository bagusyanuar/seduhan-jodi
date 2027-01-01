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
import { mapUserListItemDtoToEntity } from './user.mapper';
import { USER_SEED_RECORDS } from './user.seed';

const MOCK_DELAY_MS = 150;
const MAX_PER_PAGE = 100;

/** Matches PostgreSQL default ordering: NULLS LAST on ASC, NULLS FIRST on DESC. */
function compareNullableTimestamp(
	a: string | null | undefined,
	b: string | null | undefined
): number {
	if (!a && !b) return 0;
	if (!a) return 1;
	if (!b) return -1;
	return Date.parse(a) - Date.parse(b);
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
		const filtered = USER_SEED_RECORDS.filter(({ dto }) => {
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
