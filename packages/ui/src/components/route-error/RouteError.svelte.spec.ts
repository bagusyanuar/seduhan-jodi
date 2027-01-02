import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import RouteError from './RouteError.svelte';

describe('RouteError', () => {
	it('renders the 404 copy and dashboard link without a reload button', async () => {
		const screen = await render(RouteError, { status: 404, homeHref: '/dashboard' });

		await expect
			.element(screen.getByRole('heading', { level: 1, name: 'Halaman tidak ditemukan' }))
			.toBeVisible();
		await expect
			.element(screen.getByText('Alamat yang kamu buka tidak ada atau sudah dipindahkan.'))
			.toBeVisible();
		await expect
			.element(screen.getByRole('link', { name: 'Ke Dashboard' }))
			.toHaveAttribute('href', '/dashboard');
		await expect
			.element(screen.getByRole('button', { name: 'Muat ulang' }))
			.not.toBeInTheDocument();
	});

	it('renders the generic error copy and calls onReload for non-404 statuses', async () => {
		const onReload = vi.fn();
		const screen = await render(RouteError, { status: 500, homeHref: '/dashboard', onReload });

		await expect
			.element(screen.getByRole('heading', { level: 1, name: 'Terjadi kesalahan' }))
			.toBeVisible();
		await expect
			.element(screen.getByText('Halaman tidak bisa ditampilkan. Coba muat ulang.'))
			.toBeVisible();
		await expect
			.element(screen.getByRole('link', { name: 'Ke Dashboard' }))
			.toHaveAttribute('href', '/dashboard');

		await screen.getByRole('button', { name: 'Muat ulang' }).click();
		expect(onReload).toHaveBeenCalledTimes(1);
	});
});
