import type { ListUrlAdapter } from '../list/list-state.svelte';

export interface FakeListUrl extends ListUrlAdapter {
	readonly replaceCount: number;
	readonly history: readonly string[];
	/** Simulates an external navigation (e.g. sidebar click or browser back). */
	set(next: string | URL): void;
}

class FakeListUrlImpl implements FakeListUrl {
	#url = $state<URL>(new URL('http://localhost/'));
	#replaceCount = 0;
	#history: string[] = [];

	constructor(initial: string | URL = 'http://localhost/') {
		this.#url =
			typeof initial === 'string' ? new URL(initial, 'http://localhost') : new URL(initial.href);
	}

	get replaceCount(): number {
		return this.#replaceCount;
	}

	get history(): readonly string[] {
		return this.#history;
	}

	read(): URL {
		return new URL(this.#url.href);
	}

	replace(url: URL): void {
		this.#url = new URL(url.href);
		this.#replaceCount += 1;
		this.#history.push(url.href);
	}

	set(next: string | URL): void {
		this.#url = typeof next === 'string' ? new URL(next, 'http://localhost') : new URL(next.href);
	}
}

export function createFakeListUrl(initial: string | URL = 'http://localhost/'): FakeListUrl {
	return new FakeListUrlImpl(initial);
}
