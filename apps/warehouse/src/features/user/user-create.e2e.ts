import { expect, test } from '@playwright/test';
import { signIn } from '$lib/testing/sign-in';

test('admin creates user without email and with two roles, sees password once, and duplicate username is refused', async ({
	page
}) => {
	await page.goto('/settings/users');
	await signIn(page, 'admin');

	await expect(page.getByRole('heading', { level: 1, name: 'User' })).toBeVisible();
	await expect(page.getByRole('table')).toBeVisible();

	await page.getByRole('button', { name: 'Tambah user' }).click();
	const formDialog = page.getByRole('dialog', { name: 'Tambah user' });
	await expect(formDialog).toBeVisible();

	await formDialog.locator('#user-name').fill('Andi Gudang');
	await formDialog.locator('#user-username').fill('andi.gudang');
	await formDialog.getByRole('checkbox', { name: 'Admin', exact: true }).click();
	await formDialog.getByRole('checkbox', { name: 'Staf gudang', exact: true }).click();
	await formDialog.getByRole('button', { name: 'Simpan' }).click();

	await expect(formDialog).toBeHidden();

	const passwordDialog = page.getByRole('dialog', { name: 'Password sementara' });
	await expect(passwordDialog).toBeVisible();
	await expect(passwordDialog.locator('#temporary-password')).toHaveValue('Sementara#2027');

	await passwordDialog.getByRole('button', { name: 'Selesai' }).click();
	await expect(passwordDialog).toBeHidden();

	// Verify focus and search/scroll still work after closing both dialogs in a row.
	const search = page.getByPlaceholder('Cari nama, username, atau email...');
	await search.fill('andi.gudang');
	await expect(page.getByText('Andi Gudang')).toBeVisible();

	// Duplicate username is refused.
	await page.getByRole('button', { name: 'Tambah user' }).click();
	await expect(formDialog).toBeVisible();
	await formDialog.locator('#user-name').fill('Andi Duplikat');
	await formDialog.locator('#user-username').fill('andi.gudang');
	await formDialog.getByRole('checkbox', { name: 'Staf gudang' }).click();
	await formDialog.getByRole('button', { name: 'Simpan' }).click();

	await expect(formDialog.getByText('Username sudah digunakan user lain')).toBeVisible();
});

test('kantor picking Owner role sees server OWNER_ONLY message', async ({ page }) => {
	await page.goto('/settings/users');
	await signIn(page, 'kantor');

	await expect(page.getByRole('table')).toBeVisible();

	await page.getByRole('button', { name: 'Tambah user' }).click();
	const formDialog = page.getByRole('dialog', { name: 'Tambah user' });
	await expect(formDialog).toBeVisible();

	await formDialog.locator('#user-name').fill('Calon Owner');
	await formDialog.locator('#user-username').fill('calon.owner');
	await formDialog.getByRole('checkbox', { name: 'Owner' }).click();
	await formDialog.getByRole('button', { name: 'Simpan' }).click();

	await expect(
		formDialog.getByText('Hanya Owner yang dapat mengelola akun atau role Owner')
	).toBeVisible();
});

test('staf opening /settings/users sees ForbiddenState', async ({ page }) => {
	await page.goto('/settings/users');
	await signIn(page, 'staf');

	await expect(page.getByText('Kamu tidak punya akses ke halaman ini')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Tambah user' })).toBeHidden();
});
