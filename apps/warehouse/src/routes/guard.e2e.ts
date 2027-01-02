import { expect, test } from '@playwright/test';
import { signIn } from '$lib/testing/sign-in';

// The mock session lives in memory, so a full page load starts signed out: every test signs in
// itself (svelte-testing.md section 6).

test('an anonymous visitor to / is sent to the login page and lands back on / after signing in', async ({
	page
}) => {
	await page.goto('/');
	await expect(page).toHaveURL('/login?redirectTo=%2F');
	await expect(page.getByRole('heading', { level: 1, name: 'Masuk' })).toBeVisible();

	await signIn(page);

	await expect(page).toHaveURL('/');
	await expect(page.getByRole('heading', { level: 1, name: 'Dashboard' })).toBeVisible();
	await expect(page.getByText('Selamat datang, Admin Gudang')).toBeVisible();
});

test('signing in lands on the page the visitor asked for', async ({ page }) => {
	await page.goto('/settings');
	await expect(page).toHaveURL('/login?redirectTo=%2Fsettings');

	await signIn(page);

	await expect(page).toHaveURL('/settings');
	await expect(page.getByRole('heading', { level: 1, name: 'Pengaturan' })).toBeVisible();
});

test('a redirectTo that leaves the site is ignored', async ({ page }) => {
	await page.goto('/login?redirectTo=%2F%2Fevil.example');
	await signIn(page);
	await expect(page).toHaveURL('/');
});

test('signing out returns to the login page and guards the app again', async ({ page }) => {
	await page.goto('/');
	await signIn(page);
	await expect(page).toHaveURL('/');

	await page.getByRole('button', { name: /Menu akun/ }).click();
	await page.getByRole('menuitem', { name: 'Keluar' }).click();

	await expect(page).toHaveURL('/login');
	await page.goto('/');
	await expect(page).toHaveURL('/login?redirectTo=%2F');
});

test('the shell has one main, a labelled navigation, and a sticky header', async ({ page }) => {
	await page.goto('/');
	await signIn(page);

	await expect(page.getByRole('main')).toHaveCount(1);
	await expect(page.getByRole('navigation', { name: 'Navigasi utama' })).toBeVisible();
	await expect(page.getByRole('banner')).toHaveCSS('position', 'sticky');
	await expect(page.getByText('Data mock')).toBeVisible();
	await expect(page).toHaveTitle('Warehouse App');
	await expect(
		page.getByRole('navigation', { name: 'Navigasi utama' }).getByText('Warehouse App')
	).toBeVisible();
});

test('the menu offers Dashboard and Pengaturan and marks the current page', async ({ page }) => {
	await page.goto('/');
	await signIn(page);

	const nav = page.getByRole('navigation', { name: 'Navigasi utama' });
	await expect(nav.getByRole('link', { name: 'Dashboard' })).toHaveAttribute(
		'aria-current',
		'page'
	);
	await nav.getByRole('link', { name: 'Pengaturan' }).click();
	await expect(page).toHaveURL('/settings');
	await expect(nav.getByRole('link', { name: 'Pengaturan' })).toHaveAttribute(
		'aria-current',
		'page'
	);
});

test('the settings hub links available cards and shows the others as "Segera"', async ({
	page
}) => {
	await page.goto('/settings');
	await signIn(page);

	await expect(page.getByRole('link', { name: /User/ })).toHaveAttribute('href', '/settings/users');
	await expect(page.getByRole('link', { name: /Company dan lokasi/ })).toHaveAttribute(
		'href',
		'/settings/company'
	);
	await expect(page.getByText('Segera')).toHaveCount(2);
});

test('collapsing the sidebar to rail mode survives a reload', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 720 });
	await page.goto('/');
	await signIn(page);

	const collapseButton = page.getByRole('button', { name: 'Ciutkan sidebar' });
	await expect(collapseButton).toHaveAttribute('aria-expanded', 'true');
	await collapseButton.click();

	const expandButton = page.getByRole('button', { name: 'Lebarkan sidebar' });
	await expect(expandButton).toHaveAttribute('aria-expanded', 'false');

	await page.reload();
	await signIn(page);

	await expect(page.getByRole('button', { name: 'Lebarkan sidebar' })).toHaveAttribute(
		'aria-expanded',
		'false'
	);
});
