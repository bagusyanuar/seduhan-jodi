import { err, ServerError } from '@seduhan/web-core';
import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { UserUseCases } from '../../application/user.use-cases';
import UserListPageTestHost from './UserListPageTestHost.svelte';

describe('UserListPage', () => {
	it('renders EmptyState with "Coba lagi" when loading users fails', async () => {
		const failingUseCases: UserUseCases = {
			list: () =>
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

		const screen = await render(UserListPageTestHost, { useCases: failingUseCases });

		await expect.element(screen.getByText('Gagal memuat daftar user')).toBeVisible();
		await expect.element(screen.getByText('Gagal mengambil data user dari server.')).toBeVisible();
		await expect.element(screen.getByRole('button', { name: 'Coba lagi' })).toBeVisible();
	});
});
