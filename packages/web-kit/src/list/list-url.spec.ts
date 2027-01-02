import { describe, expect, it, vi } from 'vitest';
import { createListUrl } from './list-url.svelte';

describe('createListUrl', () => {
	it('reads the pending URL before navigation ends, then falls back to currentUrl', async () => {
		let current = new URL('https://app.test/users?page=1');
		let resolveGoto: (() => void) | undefined;
		const goto = vi.fn(
			() =>
				new Promise<void>((resolve) => {
					resolveGoto = resolve;
				})
		);

		const adapter = createListUrl({
			currentUrl: () => current,
			pendingPathname: () => undefined,
			goto
		});

		expect(adapter.read().search).toBe('?page=1');

		const next = new URL('https://app.test/users?page=2');
		adapter.replace(next);

		expect(adapter.read().search).toBe('?page=2');
		expect(goto).toHaveBeenCalledWith(expect.objectContaining({ href: next.href }), {
			replace: true,
			reset: false
		});

		current = new URL('https://app.test/users?page=3');
		resolveGoto?.();
		await Promise.resolve();
		await Promise.resolve();

		expect(adapter.read().search).toBe('?page=3');
	});

	it('keeps the newer pending URL when an earlier replace finishes', async () => {
		let current = new URL('https://app.test/users?page=1');
		const resolvers: Array<() => void> = [];
		const goto = vi.fn(
			() =>
				new Promise<void>((resolve) => {
					resolvers.push(resolve);
				})
		);

		const adapter = createListUrl({
			currentUrl: () => current,
			pendingPathname: () => undefined,
			goto
		});

		adapter.replace(new URL('https://app.test/users?page=2'));
		adapter.replace(new URL('https://app.test/users?page=3'));

		expect(adapter.read().search).toBe('?page=3');

		resolvers[0]?.();
		await Promise.resolve();
		await Promise.resolve();

		expect(adapter.read().search).toBe('?page=3');

		current = new URL('https://app.test/users?page=4');
		resolvers[1]?.();
		await Promise.resolve();
		await Promise.resolve();

		expect(adapter.read().search).toBe('?page=4');
	});

	it('ignores replace while navigating to another pathname', () => {
		const goto = vi.fn();
		const adapter = createListUrl({
			currentUrl: () => new URL('https://app.test/users?page=1'),
			pendingPathname: () => '/settings',
			goto
		});

		adapter.replace(new URL('https://app.test/users?page=2'));

		expect(goto).not.toHaveBeenCalled();
		expect(adapter.read().search).toBe('?page=1');
	});
});
