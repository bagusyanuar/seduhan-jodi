import { expect, test } from '@playwright/test';
import { signIn } from '$lib/testing/sign-in';

test('admin opens company settings from hub, updates company name and warehouse address, and sees new name in header', async ({
	page
}) => {
	await page.setViewportSize({ width: 1280, height: 720 });
	await page.goto('/settings');
	await signIn(page, 'admin', 'Rahasia#2027');

	await expect(page).toHaveURL('/settings');
	await expect(
		page.getByRole('banner').getByText('PT Yuli Distribusi · Gudang Utama Surabaya')
	).toBeVisible();

	await page.getByRole('link', { name: /Company dan lokasi/ }).click();
	await expect(page).toHaveURL('/settings/company');
	await expect(page.getByRole('heading', { level: 1, name: 'Company dan lokasi' })).toBeVisible();

	await page.locator('#company-name').fill('PT Yuli Mandiri');
	await page.getByRole('button', { name: 'Simpan' }).first().click();
	await expect(page.getByText('Profil company berhasil disimpan')).toBeVisible();

	await expect(
		page.getByRole('banner').getByText('PT Yuli Mandiri · Gudang Utama Surabaya')
	).toBeVisible();

	await page.locator('#warehouse-address').fill('Jl. Pergudangan Barat No. 9');
	await page.getByRole('button', { name: 'Simpan' }).nth(1).click();
	await expect(page.getByText('Data gudang berhasil disimpan')).toBeVisible();
	await expect(page.locator('#warehouse-address')).toHaveValue('Jl. Pergudangan Barat No. 9');
});

test('staf sees both names in header and ForbiddenState on /settings/company', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 720 });
	await page.goto('/settings/company');
	await signIn(page, 'staf', 'Rahasia#2027');

	await expect(page).toHaveURL('/settings/company');
	await expect(
		page.getByRole('banner').getByText('PT Yuli Distribusi · Gudang Utama Surabaya')
	).toBeVisible();
	await expect(page.getByText('Kamu tidak punya akses ke halaman ini')).toBeVisible();
});
