import { err, ForbiddenError, ok, ServerError } from '@seduhan/web-core';
import { createFakeListUrl } from '@seduhan/web-core/testing';
import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { UserUseCases } from '../../application/user.use-cases';
import type { UserListFilters, UserListParams } from '../../domain/user.repository';
import UserListPageDemo from './UserListPage.demo.svelte';

const SAMPLE_USER = {
	id: '0195a1b2-0000-7000-8000-000000000010',
	name: 'Adi Nugroho',
	username: 'adi.nugroho',
	email: 'adi.nugroho@yuli.example',
	status: 'active' as const,
	mustChangePassword: false,
	lastLoginAt: null,
	roles: []
};

describe('UserListPage', () => {
	it('renders EmptyState with "Coba lagi" when loading users fails', async () => {
		const failingUseCases: UserUseCases = {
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
		};

		const screen = await render(UserListPageDemo, {
			useCases: failingUseCases,
			listUrl: createFakeListUrl('http://localhost/settings/users')
		});

		await expect.element(screen.getByText('Gagal memuat daftar user')).toBeVisible();
		await expect.element(screen.getByText('Gagal mengambil data user dari server.')).toBeVisible();
		await expect.element(screen.getByRole('button', { name: 'Coba lagi' })).toBeVisible();
	});

	it('renders EmptyState with "Coba lagi" when page 2 fails instead of snapping back to page 1', async () => {
		const requestedPages: number[] = [];
		const page2FailingUseCases: UserUseCases = {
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
		};

		const screen = await render(UserListPageDemo, {
			useCases: page2FailingUseCases,
			listUrl: createFakeListUrl('http://localhost/settings/users')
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
		const recordingUseCases: UserUseCases = {
			listUsers: (params, filters) => {
				calls.push({ params, filters });
				return Promise.resolve(
					ok({
						items: [SAMPLE_USER],
						meta: { page: params.page, perPage: params.perPage, totalData: 20, totalPages: 2 }
					})
				);
			}
		};

		const listUrl = createFakeListUrl(
			'http://localhost/settings/users?search=adi&status=active&sort=username&order=desc&page=2'
		);
		const screen = await render(UserListPageDemo, { useCases: recordingUseCases, listUrl });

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
				status: 'active'
			}
		});
	});

	it('clamps an out-of-range page (page=99) to the last page', async () => {
		const requestedPages: number[] = [];
		const clampedUseCases: UserUseCases = {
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
		};

		const listUrl = createFakeListUrl('http://localhost/settings/users?page=99');
		const screen = await render(UserListPageDemo, { useCases: clampedUseCases, listUrl });

		await expect.element(screen.getByText('Budi Santoso')).toBeVisible();
		expect(listUrl.read().searchParams.get('page')).toBe('2');
		expect(requestedPages).toEqual([99, 2]);
	});

	it('keeps trailing space when typing a two-word search across debounce', async () => {
		const searches: Array<string | undefined> = [];
		const recordingUseCases: UserUseCases = {
			listUsers: (params) => {
				searches.push(params.search);
				return Promise.resolve(
					ok({
						items: [SAMPLE_USER],
						meta: { page: params.page, perPage: params.perPage, totalData: 1, totalPages: 1 }
					})
				);
			}
		};

		const listUrl = createFakeListUrl('http://localhost/settings/users');
		const screen = await render(UserListPageDemo, { useCases: recordingUseCases, listUrl });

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
			const forbiddenUseCases: UserUseCases = {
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
			};

			const screen = await render(UserListPageDemo, {
				useCases: forbiddenUseCases,
				listUrl: createFakeListUrl('http://localhost/settings/users')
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
});
