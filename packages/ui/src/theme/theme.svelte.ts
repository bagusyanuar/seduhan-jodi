/**
 * Light and dark theme preference (docs/architecture/web-foundation.md section 5.5).
 * The preference lives in localStorage; the resolved theme is the `data-theme`
 * attribute on `<html>`. An inline script in each app's `app.html` applies it
 * before the first render; these helpers change it afterwards.
 */

export type ThemePreference = 'light' | 'dark' | 'system';
export type Theme = 'light' | 'dark';

export const THEME_STORAGE_KEY = 'seduhan.theme';
const DARK_QUERY = '(prefers-color-scheme: dark)';

function isThemePreference(value: unknown): value is ThemePreference {
	return value === 'light' || value === 'dark' || value === 'system';
}

function readStoredPreference(): ThemePreference {
	try {
		const stored = globalThis.localStorage?.getItem(THEME_STORAGE_KEY);
		return isThemePreference(stored) ? stored : 'system';
	} catch {
		// Storage can be unavailable (privacy mode); fall back to the system theme.
		return 'system';
	}
}

let preference = $state<ThemePreference>(readStoredPreference());
let systemListener: (() => void) | undefined;

/** The theme a preference resolves to now; `system` follows `prefers-color-scheme`. */
export function resolveTheme(value: ThemePreference): Theme {
	if (value !== 'system') return value;
	return globalThis.matchMedia?.(DARK_QUERY).matches ? 'dark' : 'light';
}

function applyTheme(): void {
	if (typeof document === 'undefined') return;
	document.documentElement.dataset.theme = resolveTheme(preference);
}

/** Keeps `system` in sync when the OS theme changes while the app is open. */
function watchSystemTheme(): void {
	if (systemListener || typeof globalThis.matchMedia !== 'function') return;
	systemListener = () => {
		if (preference === 'system') applyTheme();
	};
	globalThis.matchMedia(DARK_QUERY).addEventListener('change', systemListener);
}

/** The stored preference (reactive). Defaults to `system`. */
export function getThemePreference(): ThemePreference {
	return preference;
}

/** Stores the preference and applies the resolved theme to `<html data-theme>`. */
export function setThemePreference(value: ThemePreference): void {
	preference = value;
	try {
		globalThis.localStorage?.setItem(THEME_STORAGE_KEY, value);
	} catch {
		// Not persisted when storage is unavailable; the theme still applies for this page.
	}
	applyTheme();
}

// Follow OS theme changes from the start: a stored or default `system` preference
// must react without the user picking `system` again. The listener checks the
// current preference, so it is harmless for `light` and `dark`.
watchSystemTheme();
