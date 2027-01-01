import { afterEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { setThemePreference, THEME_STORAGE_KEY } from '../../theme/theme.svelte';
import ThemeToggle from './ThemeToggle.svelte';

afterEach(() => {
	localStorage.removeItem(THEME_STORAGE_KEY);
	setThemePreference('system');
});

describe('ThemeToggle', () => {
	it('offers Terang, Gelap, and Ikuti sistem as radio items with aria-checked', async () => {
		const screen = await render(ThemeToggle);
		await screen.getByRole('button', { name: 'Tema' }).click();
		const light = page.getByRole('menuitemradio', { name: 'Terang' });
		const dark = page.getByRole('menuitemradio', { name: 'Gelap' });
		const system = page.getByRole('menuitemradio', { name: 'Ikuti sistem' });
		await expect.element(light).toHaveAttribute('aria-checked', 'false');
		await expect.element(dark).toHaveAttribute('aria-checked', 'false');
		await expect.element(system).toHaveAttribute('aria-checked', 'true');
	});

	it('sets data-theme="dark" when Gelap is chosen and stores the preference', async () => {
		const screen = await render(ThemeToggle);
		await screen.getByRole('button', { name: 'Tema' }).click();
		await page.getByRole('menuitemradio', { name: 'Gelap' }).click();
		expect(document.documentElement.dataset.theme).toBe('dark');
		expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe('dark');
	});

	it('sets data-theme="light" when Terang is chosen', async () => {
		setThemePreference('dark');
		const screen = await render(ThemeToggle);
		await screen.getByRole('button', { name: 'Tema' }).click();
		await expect
			.element(page.getByRole('menuitemradio', { name: 'Gelap' }))
			.toHaveAttribute('aria-checked', 'true');
		await page.getByRole('menuitemradio', { name: 'Terang' }).click();
		expect(document.documentElement.dataset.theme).toBe('light');
	});
});
