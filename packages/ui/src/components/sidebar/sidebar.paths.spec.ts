import { describe, expect, it } from 'vitest';
import { isCurrentPath } from './sidebar.paths';

describe('isCurrentPath', () => {
	it('matches the same path', () => {
		expect(isCurrentPath('/settings', '/settings')).toBe(true);
	});

	it('matches a parent of the current path', () => {
		expect(isCurrentPath('/settings', '/settings/users')).toBe(true);
	});

	it('does not match a sibling that shares a prefix', () => {
		expect(isCurrentPath('/settings', '/settings-old')).toBe(false);
	});

	it('matches the root only on the root', () => {
		expect(isCurrentPath('/', '/')).toBe(true);
		expect(isCurrentPath('/', '/settings')).toBe(false);
	});

	it('ignores a trailing slash', () => {
		expect(isCurrentPath('/settings/', '/settings')).toBe(true);
		expect(isCurrentPath('/settings', '/settings/')).toBe(true);
	});
});
