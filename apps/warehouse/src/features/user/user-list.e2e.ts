import { expect, test, type Page } from '@playwright/test';

async function signIn(page: Page): Promise<void> {
	await page.getByRole('button', { name: 'Masuk (mock)' }).click();
}

test('shows loading skeleton then user rows, supports search, pagination, and empty state', async ({
	page
}) => {
	await page.goto('/settings');
	await signIn(page);

	await page.getByRole('link', { name: /User/ }).click();
	await expect(page).toHaveURL('/settings/users');
	await expect(page.getByRole('heading', { level: 1, name: 'User' })).toBeVisible();

	// Loading skeleton appears first while the mock delay runs, then rows render.
	await expect(page.getByLabel('Memuat daftar user')).toBeVisible();
	await expect(page.getByRole('table')).toBeVisible();
	await expect(page.getByText('Adi Nugroho')).toBeVisible();
	await expect(page.getByText('Halaman 1 dari 4')).toBeVisible();

	// Next page shows page 2 of 4.
	await page.getByRole('button', { name: 'Halaman berikutnya' }).click();
	await expect(page.getByText('Halaman 2 dari 4')).toBeVisible();

	// Search narrows the rows.
	const search = page.getByPlaceholder('Cari nama, username, atau email...');
	await search.fill('siti.rahayu');
	await expect(page.getByText('Siti Rahayu')).toBeVisible();
	await expect(page.getByText('Halaman 1 dari 1')).toBeVisible();

	// A search with no result shows the empty state.
	await search.fill('tidak-ada-user-ini');
	await expect(page.getByText('User tidak ditemukan')).toBeVisible();
});
