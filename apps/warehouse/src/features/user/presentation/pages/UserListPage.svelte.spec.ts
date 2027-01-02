import {
	ConflictError,
	err,
	ForbiddenError,
	ok,
	ServerError,
	type PaginatedResult
} from '@seduhan/web-core';
import { createFakeListUrl } from '@seduhan/web-core/testing';
import { QueryClient } from '@tanstack/svelte-query';
import { describe, expect, it } from 'vitest';
import { page as browserPage, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { RoleLookupUseCases } from '$features/role/application/role-lookup.use-cases';
import type { RoleOption } from '$features/role/domain/role-lookup.entity';
import type { UserUseCases } from '../../application/user.use-cases';
import type { CreatedUser, User } from '../../domain/user.entity';
import type { UserListFilters, UserListParams } from '../../domain/user.repository';
import type { CreateUserInput } from '../../domain/user.schema';
import UserListPageDemo from './UserListPage.demo.svelte';

const ROLE_OWNER: RoleOption = {
	id: '0195a1b2-0000-7000-8000-000000000101',
	name: 'Owner',
	code: 'owner'
};
const ROLE_ADMIN: RoleOption = {
	id: '0195a1b2-0000-7000-8000-000000000102',
	name: 'Admin',
	code: 'admin'
};
const ROLE_STAFF: RoleOption = {
	id: '0195a1b2-0000-7000-8000-000000000103',
	name: 'Staf gudang',
	code: 'warehouse_staff'
};

const DEFAULT_ROLES: RoleOption[] = [ROLE_OWNER, ROLE_ADMIN, ROLE_STAFF];

const SAMPLE_USER: User = {
	id: '0195a1b2-0000-7000-8000-000000000010',
	name: 'Adi Nugroho',
	username: 'adi.nugroho',
	email: 'adi.nugroho@yuli.example',
	status: 'active',
	mustChangePassword: false,
	lastLoginAt: null,
	roles: [ROLE_STAFF]
};

const EMPTY_LIST: PaginatedResult<User> = {
	items: [],
	meta: { page: 1, perPage: 10, totalData: 0, totalPages: 1 }
};

function createFakeRoleUseCases(roles: RoleOption[] = DEFAULT_ROLES): RoleLookupUseCases {
	return {
		listActiveRoles: () => Promise.resolve(ok(roles))
	};
}

function createFakeUserUseCases(overrides: Partial<UserUseCases> = {}): UserUseCases {
	return {
		listUsers: () =>
			Promise.resolve(
				ok({
					items: [SAMPLE_USER],
					meta: { page: 1, perPage: 10, totalData: 1, totalPages: 1 }
				})
			),
		createUser: (input) =>
			Promise.resolve(
				ok({
					user: {
						...SAMPLE_USER,
						id: '0195a1b2-0000-7000-8000-000000000099',
						name: input.name,
						username: input.username,
						email: input.email || null,
						mustChangePassword: true,
						roles: DEFAULT_ROLES.filter((r) => input.roleIds.includes(r.id))
					},
					temporaryPassword: 'Sementara#2027'
				} satisfies CreatedUser)
			),
		...overrides
	};
}

describe('UserListPage', () => {
	it('renders EmptyState with "Coba lagi" when loading users fails', async () => {
		const failingUseCases = createFakeUserUseCases({
			listUsers: () =>
				Promise.resolve(
					err(
						new ServerError({
							code: 'INTERNAL_ERROR',
							message: 'Gagal mengambil data user dari server.',
							status: 500
						})
					)
				)
		});

		const screen = await render(UserListPageDemo, {
			useCases: failingUseCases,
			roleUseCases: createFakeRoleUseCases(),
			listUrl: createFakeListUrl('http://localhost/settings/users'),
			canManage: false
		});

		await expect.element(screen.getByText('Gagal memuat daftar user')).toBeVisible();
		await expect.element(screen.getByText('Gagal mengambil data user dari server.')).toBeVisible();
		await expect.element(screen.getByRole('button', { name: 'Coba lagi' })).toBeVisible();
	});

	it('renders EmptyState with "Coba lagi" when page 2 fails instead of snapping back to page 1', async () => {
		const requestedPages: number[] = [];
		const page2FailingUseCases = createFakeUserUseCases({
			listUsers: (params) => {
				requestedPages.push(params.page);
				if (params.page === 2) {
					return Promise.resolve(
						err(
							new ServerError({
								code: 'INTERNAL_ERROR',
								message: 'Gagal memuat halaman 2.',
								status: 500
							})
						)
					);
				}
				return Promise.resolve(
					ok({
						items: [SAMPLE_USER],
						meta: { page: 1, perPage: 10, totalData: 20, totalPages: 2 }
					})
				);
			}
		});

		const screen = await render(UserListPageDemo, {
			useCases: page2FailingUseCases,
			roleUseCases: createFakeRoleUseCases(),
			listUrl: createFakeListUrl('http://localhost/settings/users'),
			canManage: false
		});

		await expect.element(screen.getByText('Adi Nugroho')).toBeVisible();
		await screen.getByRole('button', { name: 'Halaman berikutnya' }).click();

		await expect.element(screen.getByText('Gagal memuat daftar user')).toBeVisible();
		await expect.element(screen.getByText('Gagal memuat halaman 2.')).toBeVisible();
		await expect.element(screen.getByRole('button', { name: 'Coba lagi' })).toBeVisible();
		expect(requestedPages).toEqual([1, 2]);
	});

	it('opens with query parameters restored from the URL', async () => {
		const calls: Array<{ params: UserListParams; filters?: UserListFilters }> = [];
		const recordingUseCases = createFakeUserUseCases({
			listUsers: (params, filters) => {
				calls.push({ params, filters });
				return Promise.resolve(
					ok({
						items: [SAMPLE_USER],
						meta: { page: params.page, perPage: params.perPage, totalData: 20, totalPages: 2 }
					})
				);
			}
		});

		const listUrl = createFakeListUrl(
			`http://localhost/settings/users?search=adi&status=active&role=${ROLE_STAFF.id}&sort=username&order=desc&page=2`
		);
		const screen = await render(UserListPageDemo, {
			useCases: recordingUseCases,
			roleUseCases: createFakeRoleUseCases(),
			listUrl,
			canManage: false
		});

		await expect.element(screen.getByText('Adi Nugroho')).toBeVisible();
		await expect
			.element(screen.getByPlaceholder('Cari nama, username, atau email...'))
			.toHaveValue('adi');
		expect(calls[0]).toEqual({
			params: {
				page: 2,
				perPage: 10,
				search: 'adi',
				sortBy: 'username',
				sortOrder: 'desc'
			},
			filters: {
				status: 'active',
				roleId: ROLE_STAFF.id
			}
		});
	});

	it('ignores a non-UUID role query parameter', async () => {
		const calls: Array<{ filters?: UserListFilters }> = [];
		const recordingUseCases = createFakeUserUseCases({
			listUsers: (_params, filters) => {
				calls.push({ filters });
				return Promise.resolve(
					ok({
						items: [SAMPLE_USER],
						meta: { page: 1, perPage: 10, totalData: 1, totalPages: 1 }
					})
				);
			}
		});

		const listUrl = createFakeListUrl('http://localhost/settings/users?role=bukan-uuid');
		const screen = await render(UserListPageDemo, {
			useCases: recordingUseCases,
			roleUseCases: createFakeRoleUseCases(),
			listUrl,
			canManage: false
		});

		await expect.element(screen.getByText('Adi Nugroho')).toBeVisible();
		expect(calls[0]?.filters?.roleId).toBeUndefined();
	});

	it('shows "Role tidak tersedia" for an unknown role UUID and clears both filters on "Reset filter"', async () => {
		const unknownRoleId = '0195a1b2-0000-7000-8000-000000009999';
		const calls: Array<{ filters?: UserListFilters }> = [];
		const recordingUseCases = createFakeUserUseCases({
			listUsers: (_params, filters) => {
				calls.push({ filters });
				return Promise.resolve(ok(EMPTY_LIST));
			}
		});

		const listUrl = createFakeListUrl(
			`http://localhost/settings/users?status=inactive&role=${unknownRoleId}`
		);
		const screen = await render(UserListPageDemo, {
			useCases: recordingUseCases,
			roleUseCases: createFakeRoleUseCases(),
			listUrl,
			canManage: false
		});

		await expect.element(screen.getByText('User tidak ditemukan')).toBeVisible();
		await expect
			.element(screen.getByRole('combobox', { name: 'Filter role' }))
			.toHaveTextContent('Role tidak tersedia');

		await screen.getByRole('button', { name: 'Reset filter' }).click();

		await expect
			.poll(() => calls.at(-1)?.filters)
			.toEqual({
				status: undefined,
				roleId: undefined
			});
		expect(listUrl.read().searchParams.get('status')).toBeNull();
		expect(listUrl.read().searchParams.get('role')).toBeNull();
	});

	it('shows "Gagal memuat role" instead of "Role tidak tersedia" when role lookup fails', async () => {
		const failingRoleUseCases: RoleLookupUseCases = {
			listActiveRoles: () =>
				Promise.resolve(
					err(
						new ServerError({
							code: 'INTERNAL_ERROR',
							message: 'Gagal memuat role.',
							status: 500
						})
					)
				)
		};

		const listUrl = createFakeListUrl(`http://localhost/settings/users?role=${ROLE_STAFF.id}`);
		const screen = await render(UserListPageDemo, {
			useCases: createFakeUserUseCases(),
			roleUseCases: failingRoleUseCases,
			listUrl,
			canManage: false
		});

		await expect
			.element(screen.getByRole('combobox', { name: 'Filter role' }))
			.toHaveTextContent('Gagal memuat role');
	});

	it('clamps an out-of-range page (page=99) to the last page', async () => {
		const requestedPages: number[] = [];
		const clampedUseCases = createFakeUserUseCases({
			listUsers: (params) => {
				requestedPages.push(params.page);
				return Promise.resolve(
					ok({
						items:
							params.page === 2
								? [
										{
											...SAMPLE_USER,
											id: '0195a1b2-0000-7000-8000-000000000020',
											name: 'Budi Santoso'
										}
									]
								: [],
						meta: { page: params.page, perPage: 10, totalData: 20, totalPages: 2 }
					})
				);
			}
		});

		const listUrl = createFakeListUrl('http://localhost/settings/users?page=99');
		const screen = await render(UserListPageDemo, {
			useCases: clampedUseCases,
			roleUseCases: createFakeRoleUseCases(),
			listUrl,
			canManage: false
		});

		await expect.element(screen.getByText('Budi Santoso')).toBeVisible();
		expect(listUrl.read().searchParams.get('page')).toBe('2');
		expect(requestedPages).toEqual([99, 2]);
	});

	it('keeps trailing space when typing a two-word search across debounce', async () => {
		const searches: Array<string | undefined> = [];
		const recordingUseCases = createFakeUserUseCases({
			listUsers: (params) => {
				searches.push(params.search);
				return Promise.resolve(
					ok({
						items: [SAMPLE_USER],
						meta: { page: params.page, perPage: params.perPage, totalData: 1, totalPages: 1 }
					})
				);
			}
		});

		const listUrl = createFakeListUrl('http://localhost/settings/users');
		const screen = await render(UserListPageDemo, {
			useCases: recordingUseCases,
			roleUseCases: createFakeRoleUseCases(),
			listUrl,
			canManage: false
		});

		await expect.element(screen.getByText('Adi Nugroho')).toBeVisible();
		const input = screen.getByPlaceholder('Cari nama, username, atau email...');

		await input.fill('Adi ');
		await expect.poll(() => searches.at(-1)).toBe('Adi');
		await expect.element(input).toHaveValue('Adi ');

		await input.fill('Adi Nugroho');
		await expect.poll(() => searches.at(-1)).toBe('Adi Nugroho');
		await expect.element(input).toHaveValue('Adi Nugroho');
	});

	it.each(['FORBIDDEN', 'OWNER_ONLY'] as const)(
		'renders ForbiddenState without retry or search field when the API returns %s',
		async (code) => {
			const forbiddenUseCases = createFakeUserUseCases({
				listUsers: () =>
					Promise.resolve(
						err(
							new ForbiddenError({
								code,
								message: 'Akses ditolak.',
								status: 403
							})
						)
					)
			});

			const screen = await render(UserListPageDemo, {
				useCases: forbiddenUseCases,
				roleUseCases: createFakeRoleUseCases(),
				listUrl: createFakeListUrl('http://localhost/settings/users'),
				canManage: false
			});

			await expect.element(screen.getByText('Kamu tidak punya akses ke halaman ini')).toBeVisible();
			await expect
				.element(screen.getByRole('link', { name: 'Ke Dashboard' }))
				.toHaveAttribute('href', '/');
			await expect
				.element(screen.getByRole('button', { name: 'Coba lagi' }))
				.not.toBeInTheDocument();
			await expect
				.element(screen.getByPlaceholder('Cari nama, username, atau email...'))
				.not.toBeInTheDocument();
		}
	);

	it('hides "Tambah user" button when canManage is false', async () => {
		const screen = await render(UserListPageDemo, {
			useCases: createFakeUserUseCases(),
			roleUseCases: createFakeRoleUseCases(),
			listUrl: createFakeListUrl('http://localhost/settings/users'),
			canManage: false
		});

		await expect.element(screen.getByText('Adi Nugroho')).toBeVisible();
		await expect
			.element(screen.getByRole('button', { name: 'Tambah user' }))
			.not.toBeInTheDocument();
	});

	it('validates role requirement, submits two roles, and clears password from DOM and mutation cache on "Selesai"', async () => {
		const createdInputs: CreateUserInput[] = [];
		const queryClient = new QueryClient({
			defaultOptions: { queries: { retry: false } }
		});
		const useCases = createFakeUserUseCases({
			createUser: (input) => {
				createdInputs.push(input);
				return Promise.resolve(
					ok({
						user: {
							...SAMPLE_USER,
							id: '0195a1b2-0000-7000-8000-000000000099',
							name: input.name,
							username: input.username,
							email: input.email || null,
							mustChangePassword: true,
							roles: DEFAULT_ROLES.filter((r) => input.roleIds.includes(r.id))
						},
						temporaryPassword: 'Sementara#2027'
					})
				);
			}
		});

		const screen = await render(UserListPageDemo, {
			useCases,
			roleUseCases: createFakeRoleUseCases(),
			listUrl: createFakeListUrl('http://localhost/settings/users'),
			canManage: true,
			queryClient
		});

		await screen.getByRole('button', { name: 'Tambah user' }).click();
		await expect.element(browserPage.getByRole('dialog', { name: 'Tambah user' })).toBeVisible();

		await browserPage.getByLabelText(/^Nama/).fill('Andi Gudang');
		await browserPage.getByLabelText(/^Username/).fill('andi.gudang');
		await browserPage.getByRole('button', { name: 'Simpan' }).click();

		await expect.element(browserPage.getByText('Pilih minimal satu role')).toBeVisible();
		expect(createdInputs).toHaveLength(0);

		await browserPage.getByRole('checkbox', { name: 'Admin' }).click();
		await browserPage.getByRole('checkbox', { name: 'Staf gudang' }).click();
		await browserPage.getByRole('button', { name: 'Simpan' }).click();

		await expect
			.poll(() => createdInputs)
			.toEqual([
				{
					name: 'Andi Gudang',
					username: 'andi.gudang',
					email: '',
					roleIds: [ROLE_ADMIN.id, ROLE_STAFF.id]
				}
			]);

		const passwordDialog = browserPage.getByRole('dialog', { name: 'Password sementara' });
		await expect.element(passwordDialog).toBeVisible();
		await expect
			.element(browserPage.getByRole('textbox', { name: 'Password sementara' }))
			.toHaveValue('Sementara#2027');

		// Escape does not close the temporary password dialog.
		await userEvent.keyboard('{Escape}');
		await expect.element(passwordDialog).toBeVisible();

		await browserPage.getByRole('button', { name: 'Selesai' }).click();
		await expect.element(passwordDialog).not.toBeInTheDocument();
		await expect
			.element(browserPage.getByRole('textbox', { name: 'Password sementara' }))
			.not.toBeInTheDocument();
		expect(queryClient.getMutationCache().getAll()).toHaveLength(0);
	});

	it('shows USERNAME_TAKEN under username and OWNER_ONLY in Alert keeping inputs, and resets on reopen', async () => {
		let attempt = 0;
		const useCases = createFakeUserUseCases({
			createUser: () => {
				attempt += 1;
				if (attempt === 1) {
					return Promise.resolve(
						err(
							new ConflictError({
								code: 'USERNAME_TAKEN',
								message: 'Username sudah digunakan user lain',
								status: 409
							})
						)
					);
				}
				return Promise.resolve(
					err(
						new ForbiddenError({
							code: 'OWNER_ONLY',
							message: 'Hanya Owner yang dapat mengelola akun atau role Owner',
							status: 403
						})
					)
				);
			}
		});

		const screen = await render(UserListPageDemo, {
			useCases,
			roleUseCases: createFakeRoleUseCases(),
			listUrl: createFakeListUrl('http://localhost/settings/users'),
			canManage: true
		});

		await screen.getByRole('button', { name: 'Tambah user' }).click();
		await browserPage.getByLabelText(/^Nama/).fill('Andi Gudang');
		await browserPage.getByLabelText(/^Username/).fill('andi.gudang');
		await browserPage.getByRole('checkbox', { name: 'Owner' }).click();

		await browserPage.getByRole('button', { name: 'Simpan' }).click();
		const usernameInput = browserPage.getByLabelText(/^Username/);
		await expect.element(usernameInput).toHaveAttribute('aria-invalid', 'true');
		await expect
			.element(usernameInput)
			.toHaveAccessibleDescription('Username sudah digunakan user lain');

		await browserPage.getByRole('button', { name: 'Simpan' }).click();
		await expect
			.element(browserPage.getByRole('alert'))
			.toHaveTextContent('Hanya Owner yang dapat mengelola akun atau role Owner');
		await expect.element(browserPage.getByLabelText(/^Nama/)).toHaveValue('Andi Gudang');

		await browserPage.getByRole('button', { name: 'Batal' }).click();
		await screen.getByRole('button', { name: 'Tambah user' }).click();
		await expect.element(browserPage.getByLabelText(/^Nama/)).toHaveValue('');
		await expect.element(browserPage.getByLabelText(/^Username/)).toHaveValue('');
	});

	it('retries role lookup on failure inside the form dialog', async () => {
		let lookupCalls = 0;
		const retryingRoleUseCases: RoleLookupUseCases = {
			listActiveRoles: () => {
				lookupCalls += 1;
				if (lookupCalls === 1) {
					return Promise.resolve(
						err(
							new ServerError({
								code: 'INTERNAL_ERROR',
								message: 'Gagal memuat role.',
								status: 500
							})
						)
					);
				}
				return Promise.resolve(ok(DEFAULT_ROLES));
			}
		};

		const screen = await render(UserListPageDemo, {
			useCases: createFakeUserUseCases(),
			roleUseCases: retryingRoleUseCases,
			listUrl: createFakeListUrl('http://localhost/settings/users'),
			canManage: true
		});

		await screen.getByRole('button', { name: 'Tambah user' }).click();
		await expect.element(browserPage.getByText('Gagal memuat role.')).toBeVisible();

		await browserPage.getByRole('button', { name: 'Coba lagi' }).click();
		await expect.element(browserPage.getByRole('checkbox', { name: 'Admin' })).toBeVisible();
	});

	it('shows error toast when clipboard copy fails', async () => {
		const originalClipboard = navigator.clipboard;
		Object.defineProperty(navigator, 'clipboard', {
			value: {
				writeText: () => Promise.reject(new Error('Clipboard blocked'))
			},
			configurable: true
		});

		try {
			const screen = await render(UserListPageDemo, {
				useCases: createFakeUserUseCases(),
				roleUseCases: createFakeRoleUseCases(),
				listUrl: createFakeListUrl('http://localhost/settings/users'),
				canManage: true
			});

			await screen.getByRole('button', { name: 'Tambah user' }).click();
			await browserPage.getByLabelText(/^Nama/).fill('Andi Gudang');
			await browserPage.getByLabelText(/^Username/).fill('andi.gudang');
			await browserPage.getByRole('checkbox', { name: 'Staf gudang' }).click();
			await browserPage.getByRole('button', { name: 'Simpan' }).click();

			await expect
				.element(browserPage.getByRole('dialog', { name: 'Password sementara' }))
				.toBeVisible();
			await browserPage.getByRole('button', { name: 'Salin' }).click();

			await expect
				.element(browserPage.getByText('Gagal menyalin. Salin password secara manual.'))
				.toBeVisible();
		} finally {
			Object.defineProperty(navigator, 'clipboard', {
				value: originalClipboard,
				configurable: true
			});
		}
	});
});
