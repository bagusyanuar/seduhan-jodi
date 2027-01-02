import {
	ConflictError,
	err,
	ForbiddenError,
	mockDelay,
	ok,
	ValidationError,
	type PaginatedResult,
	type Result
} from '@seduhan/web-core';
import { ROLE_SEEDS } from '$features/role/infrastructure/role.seed';
import type { CreatedUser, User } from '../domain/user.entity';
import type { UserListFilters, UserListParams, UserRepository } from '../domain/user.repository';
import type { CreateUserInput } from '../domain/user.schema';
import type { UserListItemDto } from './user.dto';
import { mapCreateUserInputToDto, mapUserListItemDtoToEntity } from './user.mapper';
import { USER_SEED_RECORDS, type UserSeedRecord } from './user.seed';

const MOCK_DELAY_MS = 150;
const MAX_PER_PAGE = 100;
const MOCK_TEMPORARY_PASSWORD = 'Sementara#2027';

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
	readonly #isOwner: () => boolean;
	readonly #records: UserSeedRecord[];

	constructor(isOwner: () => boolean = () => true) {
		this.#isOwner = isOwner;
		this.#records = [...USER_SEED_RECORDS];
	}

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
		const filtered = this.#records.filter(({ dto }) => {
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

	async create(input: CreateUserInput): Promise<Result<CreatedUser>> {
		await mockDelay(MOCK_DELAY_MS);
		const request = mapCreateUserInputToDto(input);

		const activeRoleMap = new Map(
			ROLE_SEEDS.filter((role) => role.status === 'active').map((role) => [role.id, role])
		);
		const resolvedRoles = request.role_ids.map((id) => activeRoleMap.get(id));
		if (resolvedRoles.some((role) => role === undefined)) {
			return err(
				new ValidationError({
					code: 'VALIDATION_ERROR',
					message: 'Data yang dikirim belum valid',
					status: 422,
					fieldErrors: {
						role_ids: ['memuat role yang tidak ditemukan atau tidak aktif']
					}
				})
			);
		}

		const roles = resolvedRoles.map((role) => ({
			id: role!.id,
			name: role!.name,
			code: role!.code
		}));

		if (roles.some((role) => role.code === 'owner') && !this.#isOwner()) {
			return err(
				new ForbiddenError({
					code: 'OWNER_ONLY',
					message: 'Hanya Owner yang dapat mengelola akun atau role Owner',
					status: 403
				})
			);
		}

		if (
			this.#records.some(({ dto }) => dto.username.toLowerCase() === request.username.toLowerCase())
		) {
			return err(
				new ConflictError({
					code: 'USERNAME_TAKEN',
					message: 'Username sudah digunakan user lain',
					status: 409
				})
			);
		}

		if (
			request.email &&
			this.#records.some(({ dto }) => dto.email?.toLowerCase() === request.email!.toLowerCase())
		) {
			return err(
				new ConflictError({
					code: 'EMAIL_TAKEN',
					message: 'Email sudah digunakan user lain',
					status: 409
				})
			);
		}

		const dto: UserListItemDto = {
			id: crypto.randomUUID(),
			name: request.name,
			username: request.username,
			email: request.email ?? null,
			status: 'active',
			must_change_password: true,
			last_login_at: null,
			roles
		};

		this.#records.push({
			dto,
			createdAtMs: Date.now()
		});

		return ok({
			user: mapUserListItemDtoToEntity(dto),
			temporaryPassword: MOCK_TEMPORARY_PASSWORD
		});
	}
}
