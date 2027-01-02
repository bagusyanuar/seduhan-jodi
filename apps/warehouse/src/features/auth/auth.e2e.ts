import { expect, test } from '@playwright/test';
import { signIn } from '$lib/testing/sign-in';

test('admin logs in and reaches the dashboard', async ({ page }) => {
	await page.goto('/login');
	await signIn(page, 'admin', 'Rahasia#2027');

	await expect(page).toHaveURL('/');
	await expect(page.getByRole('heading', { level: 1, name: 'Dashboard' })).toBeVisible();
	await expect(page.getByText('Selamat datang, Admin Gudang')).toBeVisible();
});

test('wrong password shows invalid credentials alert', async ({ page }) => {
	await page.goto('/login');
	await signIn(page, 'admin', 'salah');

	await expect(page.getByRole('alert')).toHaveText('Email/username atau password salah');
});

test('terkunci shows locked message', async ({ page }) => {
	await page.goto('/login');
	await signIn(page, 'terkunci', 'apapun');

	await expect(page.getByRole('alert')).toContainText('Akun terkunci. Coba lagi setelah');
});

test('baru lands on /account/password without navigation, validates rules, and reaches / after changing password', async ({
	page
}) => {
	await page.goto('/login');
	await signIn(page, 'baru', 'Sementara#2027');

	await expect(page).toHaveURL('/account/password');
	await expect(page.getByRole('heading', { level: 1, name: 'Ganti password' })).toBeVisible();
	await expect(page.getByRole('navigation')).toHaveCount(0);

	await page.locator('#current-password').fill('Sementara#2027');
	await page.locator('#new-password').fill('gudang2026');
	await page.locator('#confirm-password').fill('gudang2026');
	await page.getByRole('button', { name: 'Simpan' }).click();

	await expect(page.getByText('Minimal 1 huruf besar', { exact: true })).toBeVisible();
	await expect(page.getByText('Minimal 1 karakter khusus', { exact: true })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Simpan' })).toBeEnabled();

	await page.locator('#new-password').click();
	await page.locator('#new-password').fill('Gudang#2027');
	await expect(page.locator('#new-password')).toHaveValue('Gudang#2027');
	await page.locator('#confirm-password').fill('Gudang#2027');
	await expect(page.locator('#confirm-password')).toHaveValue('Gudang#2027');
	await page.getByRole('button', { name: 'Simpan' }).click();

	await expect(page).toHaveURL('/');
	await expect(page.getByRole('navigation', { name: 'Navigasi utama' })).toBeVisible();
});

test('staf opening /settings/users sees ForbiddenState and no Pengaturan menu', async ({
	page
}) => {
	await page.goto('/settings/users');
	await expect(page).toHaveURL('/login?redirectTo=%2Fsettings%2Fusers');
	await signIn(page, 'staf', 'Rahasia#2027');

	await expect(page).toHaveURL('/settings/users');
	await expect(page.getByText('Kamu tidak punya akses ke halaman ini')).toBeVisible();
	await expect(
		page
			.getByRole('navigation', { name: 'Navigasi utama' })
			.getByRole('link', { name: 'Pengaturan' })
	).toHaveCount(0);
});

test('after Keluar, Back shows the login page', async ({ page }) => {
	await page.goto('/');
	await signIn(page);
	await expect(page).toHaveURL('/');

	await page.getByRole('button', { name: /Menu akun/ }).click();
	await page.getByRole('menuitem', { name: 'Keluar' }).click();
	await expect(page).toHaveURL('/login');

	await page.goBack();
	await expect(page).toHaveURL(/\/login/);
});
