import { expect, test } from '@playwright/test';
import { signIn } from '$lib/testing/sign-in';

test('the splash screen shows session check status then disappears and stays gone on navigation', async ({
	page
}) => {
	await page.addInitScript(() => {
		const seen: string[] = [];
		(window as unknown as { __splashStatuses: string[] }).__splashStatuses = seen;
		const observer = new MutationObserver(() => {
			const status = document.querySelector('#splash [data-status]')?.textContent?.trim();
			if (status && seen[seen.length - 1] !== status) {
				seen.push(status);
			}
		});
		observer.observe(document, { childList: true, subtree: true, characterData: true });
	});

	await page.goto('/');
	await expect(page).toHaveURL('/login?redirectTo=%2F');
	await expect(page.locator('#splash')).toHaveCount(0);

	const statuses = await page.evaluate(
		() => (window as unknown as { __splashStatuses: string[] }).__splashStatuses
	);
	expect(statuses).toContain('Memeriksa akun...');

	await signIn(page);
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

test('the splash screen shows slow-connection hint and reload button after 15 seconds', async ({
	page
}) => {
	await page.clock.install();
	await page.route('**/_app/**/*.js', () => {
		// Keep app scripts pending so the app never finishes loading.
	});
	await page.goto('/', { waitUntil: 'domcontentloaded' });

	const splash = page.locator('#splash');
	await expect(splash).toBeVisible();
	await expect(splash.getByText('Koneksi lambat')).toBeHidden();

	await page.clock.runFor(15_000);
	await expect(splash.getByText('Koneksi lambat')).toBeVisible();
	await expect(splash.getByRole('button', { name: 'Muat ulang' })).toBeVisible();
});

test('the splash screen adapts to dark theme', async ({ page }) => {
	await page.emulateMedia({ colorScheme: 'dark' });
	await page.route('**/_app/**', (route) => route.abort());
	await page.goto('/');

	await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
	const darkBg = await page
		.locator('#splash')
		.evaluate((el) => getComputedStyle(el).backgroundColor);
	expect(darkBg).toBe('oklch(0.145 0.008 286)');
});
