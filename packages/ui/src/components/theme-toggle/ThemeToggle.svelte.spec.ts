import { afterEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { setThemePreference, THEME_STORAGE_KEY } from '../../theme/theme.svelte';
import ThemeToggle from './ThemeToggle.svelte';

afterEach(() => {
	localStorage.removeItem(THEME_STORAGE_KEY);
	setThemePreference('light');
});

describe('ThemeToggle', () => {
	it('offers Terang, Gelap, and Ikuti sistem', async () => {
		const screen = await render(ThemeToggle);
		await screen.getByRole('button', { name: 'Tema' }).click();
		await expect.element(page.getByRole('menuitem', { name: 'Terang' })).toBeVisible();
		await expect.element(page.getByRole('menuitem', { name: 'Gelap' })).toBeVisible();
		await expect.element(page.getByRole('menuitem', { name: 'Ikuti sistem' })).toBeVisible();
	});

	it('sets data-theme="dark" when Gelap is chosen and stores the preference', async () => {
		const screen = await render(ThemeToggle);
		await screen.getByRole('button', { name: 'Tema' }).click();
		await page.getByRole('menuitem', { name: 'Gelap' }).click();
		expect(document.documentElement.dataset.theme).toBe('dark');
		expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe('dark');
	});

	it('sets data-theme="light" when Terang is chosen', async () => {
		setThemePreference('dark');
		const screen = await render(ThemeToggle);
		await screen.getByRole('button', { name: 'Tema' }).click();
		await page.getByRole('menuitem', { name: 'Terang' }).click();
		expect(document.documentElement.dataset.theme).toBe('light');
	});
});
