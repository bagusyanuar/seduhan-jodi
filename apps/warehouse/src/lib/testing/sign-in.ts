import type { Page } from '@playwright/test';

export async function signIn(
	page: Page,
	username: string = 'admin',
	password: string = 'Rahasia#2027'
): Promise<void> {
	await page.getByRole('textbox', { name: /Username atau email/ }).fill(username);
	await page.locator('#password').fill(password);
	await page.getByRole('button', { name: 'Masuk', exact: true }).click();
}
