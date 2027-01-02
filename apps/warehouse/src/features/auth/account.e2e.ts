import { expect, test } from '@playwright/test';
import { signIn } from '$lib/testing/sign-in';

test('admin manages profile, revokes tablet session, and logs out from all devices', async ({
	page
}) => {
	await page.goto('/login');
	await signIn(page, 'admin', 'Rahasia#2027');
	await expect(page).toHaveURL('/');

	// Open "Akun saya" from the account menu
	await page.getByRole('button', { name: /Menu akun/ }).click();
	await page.getByRole('menuitem', { name: 'Akun saya' }).click();
	await expect(page).toHaveURL('/account');
	await expect(page.getByRole('heading', { level: 1, name: 'Akun saya' })).toBeVisible();

	// Change display name and see it in the account menu
	await page.locator('#profile-name').fill('Admin Yuli Baru');
	await page.getByRole('button', { name: 'Simpan' }).click();
	await expect(page.getByText('Nama berhasil diubah')).toBeVisible();

	await page.getByRole('button', { name: /Menu akun/ }).click();
	await expect(page.getByRole('menu').getByText('Admin Yuli Baru')).toBeVisible();
	await page.keyboard.press('Escape');

	// Revoke the seeded tablet session (Chrome di Android)
	await page.getByRole('button', { name: 'Putuskan sesi Chrome di Android (10.10.1.40)' }).click();
	await page.getByRole('dialog').getByRole('button', { name: 'Putuskan', exact: true }).click();
	await expect(page.getByText('Sesi diputus')).toBeVisible();
	await expect(
		page.getByRole('button', { name: 'Putuskan sesi Chrome di Android (10.10.1.40)' })
	).toHaveCount(0);

	// Logout from all devices -> lands on /login without leftover overlay/scroll-lock
	await page.getByRole('button', { name: 'Keluar dari semua perangkat' }).click();
	await page.getByRole('dialog').getByRole('button', { name: 'Keluar semua', exact: true }).click();
	await expect(page).toHaveURL('/login');
	await expect(page.getByRole('dialog')).toHaveCount(0);

	await page.locator('#identifier').fill('admin');
	await page.locator('#password').fill('Rahasia#2027');
	await expect(page.locator('#identifier')).toHaveValue('admin');
});

test('admin opens Ganti password from menu inside shell with one h1', async ({ page }) => {
	await page.goto('/login');
	await signIn(page, 'admin', 'Rahasia#2027');
	await expect(page).toHaveURL('/');

	await page.getByRole('button', { name: /Menu akun/ }).click();
	await page.getByRole('menuitem', { name: 'Ganti password' }).click();

	await expect(page).toHaveURL('/account/password');
	await expect(page.getByRole('heading', { level: 1, name: 'Ganti password' })).toBeVisible();
	await expect(page.locator('h1')).toHaveCount(1);
	await expect(page.getByRole('navigation', { name: 'Navigasi utama' })).toBeVisible();
});

test('baru opening /account lands on /account/password', async ({ page }) => {
	await page.goto('/account');
	await expect(page).toHaveURL('/login?redirectTo=%2Faccount');
	await signIn(page, 'baru', 'Sementara#2027');

	await expect(page).toHaveURL('/account/password');
});
