import { expect, test } from '@playwright/test';

test('the splash screen is removed after the first page is ready and stays gone on navigation', async ({
	page
}) => {
	await page.goto('/');
	await expect(page).toHaveURL('/login?redirectTo=%2F');
	await expect(page.locator('#splash')).toHaveCount(0);

	await page.getByRole('button', { name: 'Masuk (mock)' }).click();
	await expect(page).toHaveURL('/');
	await expect(page.locator('#splash')).toHaveCount(0);

	await page
		.getByRole('navigation', { name: 'Navigasi utama' })
		.getByRole('link', { name: 'Pengaturan' })
		.click();
	await expect(page).toHaveURL('/settings');
	await expect(page.locator('#splash')).toHaveCount(0);
});

test('the splash screen shows slow-connection hint and reload button when app scripts fail', async ({
	page
}) => {
	await page.route('**/_app/**', (route) => route.abort());
	await page.goto('/');

	const splash = page.locator('#splash');
	await expect(splash).toBeVisible();
	await expect(splash.getByText('Warehouse App')).toBeVisible();
	await expect(splash.locator('[data-status]')).toHaveText('Memuat aplikasi...');
	await expect(splash.getByText('Koneksi lambat')).toBeVisible();
	await expect(splash.getByRole('button', { name: 'Muat ulang' })).toBeVisible();
});

test('the splash screen adapts to dark theme', async ({ page }) => {
	await page.route('**/_app/**', (route) => route.abort());

	await page.addInitScript(() => localStorage.setItem('seduhan.theme', 'light'));
	await page.goto('/');
	const lightBg = await page
		.locator('#splash')
		.evaluate((el) => getComputedStyle(el).backgroundColor);

	await page.addInitScript(() => localStorage.setItem('seduhan.theme', 'dark'));
	await page.goto('/');
	const darkBg = await page
		.locator('#splash')
		.evaluate((el) => getComputedStyle(el).backgroundColor);

	expect(darkBg).not.toBe(lightBg);
});
