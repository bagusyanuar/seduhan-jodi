import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
	THEME_STORAGE_KEY,
	getThemePreference,
	resolveTheme,
	setThemePreference
} from './theme.svelte';

function stubColorScheme(dark: boolean): void {
	vi.spyOn(window, 'matchMedia').mockImplementation(
		(query: string) =>
			({
				matches: dark && query === '(prefers-color-scheme: dark)',
				media: query,
				addEventListener: () => {},
				removeEventListener: () => {}
			}) as unknown as MediaQueryList
	);
}

beforeEach(() => {
	localStorage.clear();
	delete document.documentElement.dataset.theme;
});

afterEach(() => {
	vi.restoreAllMocks();
});

describe('theme preference', () => {
	it('stores the preference and sets data-theme on <html>', () => {
		setThemePreference('dark');
		expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe('dark');
		expect(document.documentElement.dataset.theme).toBe('dark');
		expect(getThemePreference()).toBe('dark');

		setThemePreference('light');
		expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe('light');
		expect(document.documentElement.dataset.theme).toBe('light');
	});

	it('follows prefers-color-scheme for system', () => {
		stubColorScheme(true);
		expect(resolveTheme('system')).toBe('dark');
		setThemePreference('system');
		expect(document.documentElement.dataset.theme).toBe('dark');

		stubColorScheme(false);
		setThemePreference('system');
		expect(document.documentElement.dataset.theme).toBe('light');
		expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe('system');
	});
});
