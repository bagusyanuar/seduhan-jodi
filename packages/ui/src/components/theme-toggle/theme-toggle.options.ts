import type { ThemePreference } from '../../theme/theme.svelte';

export interface ThemeToggleLabels {
	trigger: string;
	light: string;
	dark: string;
	system: string;
}

export const DEFAULT_THEME_LABELS: ThemeToggleLabels = {
	trigger: 'Tema',
	light: 'Terang',
	dark: 'Gelap',
	system: 'Ikuti sistem'
};

export const THEME_OPTIONS: readonly { value: ThemePreference; key: keyof ThemeToggleLabels }[] = [
	{ value: 'light', key: 'light' },
	{ value: 'dark', key: 'dark' },
	{ value: 'system', key: 'system' }
];
