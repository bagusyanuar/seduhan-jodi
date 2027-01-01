import { err, ok, ServerError } from '@seduhan/web-core';
import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { UserUseCases } from '../../application/user.use-cases';
import UserListPageDemo from './UserListPage.demo.svelte';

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

		const screen = await render(UserListPageDemo, { useCases: failingUseCases });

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
						items: [
							{
								id: '0195a1b2-0000-7000-8000-000000000010',
								name: 'Adi Nugroho',
								username: 'adi.nugroho',
								email: 'adi.nugroho@yuli.example',
								status: 'active',
								mustChangePassword: false,
								lastLoginAt: null,
								roles: []
							}
						],
						meta: { page: 1, perPage: 10, totalData: 20, totalPages: 2 }
					})
				);
			}
		};

		const screen = await render(UserListPageDemo, { useCases: page2FailingUseCases });

		await expect.element(screen.getByText('Adi Nugroho')).toBeVisible();
		await screen.getByRole('button', { name: 'Halaman berikutnya' }).click();

		await expect.element(screen.getByText('Gagal memuat daftar user')).toBeVisible();
		await expect.element(screen.getByText('Gagal memuat halaman 2.')).toBeVisible();
		await expect.element(screen.getByRole('button', { name: 'Coba lagi' })).toBeVisible();
		expect(requestedPages).toEqual([1, 2]);
	});
});
