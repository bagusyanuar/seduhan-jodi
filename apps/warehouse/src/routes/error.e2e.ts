import { expect, test } from '@playwright/test';

test('an unknown URL shows the 404 page and links back to the dashboard', async ({ page }) => {
	await page.goto('/halaman-yang-tidak-ada');

	await expect(
		page.getByRole('heading', { level: 1, name: 'Halaman tidak ditemukan' })
	).toBeVisible();

	await page.getByRole('link', { name: 'Ke Dashboard' }).click();
	await expect(page).toHaveURL('/login?redirectTo=%2F');
});
