import tokens from '@seduhan/design-tokens/tokens.json';
import { afterEach, describe, expect, it } from 'vitest';
import '../theme.css';

const brand = tokens.brands.warehouse;

function cssVariable(name: string): string {
	return getComputedStyle(document.documentElement).getPropertyValue(name).trim();
}

afterEach(() => {
	delete document.documentElement.dataset.theme;
});

describe('theme.css variables on :root', () => {
	it('defines every color role in light mode, used by a utility or not', () => {
		document.documentElement.dataset.theme = 'light';
		for (const [role, value] of Object.entries(brand.light)) {
			expect(cssVariable(`--color-${role}`), role).toBe(value);
		}
	});

	it('defines every color role in dark mode', () => {
		document.documentElement.dataset.theme = 'dark';
		for (const [role, value] of Object.entries(brand.dark)) {
			expect(cssVariable(`--color-${role}`), role).toBe(value);
		}
	});

	it('defines every non-color token', () => {
		for (const [name, value] of Object.entries(tokens.scale)) {
			expect(cssVariable(`--${name}`), name).toBe(value);
		}
	});
});
