import { describe, expect, it } from 'vitest';
import { hasActiveMock, mockDelay, resolveRepository } from './mock';

describe('mock helpers', () => {
	it('resolveRepository picks mock or impl based on flag', () => {
		expect(
			resolveRepository(
				true,
				() => 'mock',
				() => 'real'
			)
		).toBe('mock');
		expect(
			resolveRepository(
				false,
				() => 'mock',
				() => 'real'
			)
		).toBe('real');
	});

	it('hasActiveMock returns true when any flag is true', () => {
		expect(hasActiveMock({ auth: false, user: false })).toBe(false);
		expect(hasActiveMock({ auth: false, user: true })).toBe(true);
		expect(hasActiveMock({})).toBe(false);
	});

	it('mockDelay resolves', async () => {
		await expect(mockDelay(0)).resolves.toBeUndefined();
	});
});
