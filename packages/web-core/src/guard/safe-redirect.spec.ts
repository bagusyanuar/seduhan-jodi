import { describe, expect, it } from 'vitest';
import { safeRedirectTarget } from './safe-redirect';

const ORIGIN = 'https://app.example.id';

describe('safeRedirectTarget', () => {
	it('preserves valid relative path with search and hash', () => {
		expect(safeRedirectTarget('/settings/users?page=2#x', ORIGIN)).toBe('/settings/users?page=2#x');
	});

	it.each<string | null>([
		null,
		'',
		'//evil.com',
		'/\\evil.com',
		'/\t/evil.com',
		'/\n/evil.com',
		'https://evil.com',
		'javascript:alert(1)',
		'/.//evil.com',
		'/a/..//evil.com',
		'/%2e//evil.com',
		'/%2e%2e//evil.com',
		'/login',
		'/login/',
		'/./login',
		'/a/../login',
		'/login?redirectTo=/x'
	])('rejects unsafe or looping target %j and falls back', (input) => {
		const result = safeRedirectTarget(input, ORIGIN);
		expect(result).toBe('/');
		expect(new URL(result, ORIGIN).origin).toBe(ORIGIN);
	});

	it('returns custom fallback when provided', () => {
		expect(safeRedirectTarget('https://evil.com', ORIGIN, '/dashboard')).toBe('/dashboard');
	});
});
