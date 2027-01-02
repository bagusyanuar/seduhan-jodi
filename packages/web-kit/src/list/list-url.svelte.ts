import type { ListUrlAdapter } from '@seduhan/web-core';
import { SvelteURL } from 'svelte/reactivity';

export interface ListUrlDeps {
	currentUrl: () => Pick<URL, 'href' | 'pathname'>;
	pendingPathname: () => string | undefined;
	goto: (url: URL, options: { replace: boolean; reset: boolean }) => unknown;
}

export function createListUrl(deps: ListUrlDeps): ListUrlAdapter {
	let pendingUrl = $state<SvelteURL | null>(null);

	return {
		read(): URL {
			return new SvelteURL((pendingUrl ?? deps.currentUrl()).href);
		},
		replace(url: URL): void {
			const pendingPath = deps.pendingPathname();
			if (pendingPath !== undefined && pendingPath !== deps.currentUrl().pathname) {
				return;
			}
			const next = new SvelteURL(url.href);
			pendingUrl = next;
			void (async () => {
				try {
					await deps.goto(next, { replace: true, reset: false });
				} finally {
					if (pendingUrl === next) {
						pendingUrl = null;
					}
				}
			})();
		}
	};
}
