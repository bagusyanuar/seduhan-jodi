import { cdp } from 'vitest/browser';
import { afterEach, describe, expect, it } from 'vitest';
import { getThemePreference, setThemePreference } from './theme.svelte';

/** Emulates the OS color scheme in Chromium, which fires real `change` events. */
async function emulateColorScheme(value: 'light' | 'dark'): Promise<void> {
	await cdp().send('Emulation.setEmulatedMedia', {
		features: [{ name: 'prefers-color-scheme', value }]
	});
}

/** The media `change` event arrives asynchronously after the emulation call. */
function currentTheme(): string | undefined {
	return document.documentElement.dataset.theme;
}

afterEach(async () => {
	await cdp().send('Emulation.setEmulatedMedia', { features: [] });
	localStorage.clear();
});

describe('system theme listener', () => {
	it('follows OS changes while the preference is system', async () => {
		// No setThemePreference call: the module listens from load, and with nothing
		// stored the preference is system (the inline script in app.html sets the start value).
		expect(getThemePreference()).toBe('system');
		await emulateColorScheme('light');
		document.documentElement.dataset.theme = 'light';

		await emulateColorScheme('dark');
		await expect.poll(currentTheme, { message: 'after OS dark' }).toBe('dark');

		await emulateColorScheme('light');
		await expect.poll(currentTheme, { message: 'after OS light' }).toBe('light');
	});

	it('ignores OS changes while the preference is light', async () => {
		await emulateColorScheme('light');
		setThemePreference('light');

		await emulateColorScheme('dark');
		// Give a stray listener time to run before asserting nothing changed.
		await new Promise((resolve) => setTimeout(resolve, 300));
		expect(matchMedia('(prefers-color-scheme: dark)').matches).toBe(true);
		expect(currentTheme()).toBe('light');
	});
});
