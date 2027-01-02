import { goto } from '$app/navigation';
import { navigating, page } from '$app/state';
import type { ListUrlAdapter } from '@seduhan/web-core';
import { SvelteURL } from 'svelte/reactivity';

export function createSvelteKitListUrl(): ListUrlAdapter {
	let pendingUrl = $state<SvelteURL | null>(null);

	return {
		read(): URL {
			return new SvelteURL((pendingUrl ?? page.url).href);
		},
		replace(url: URL): void {
			if (navigating.to && navigating.to.url.pathname !== page.url.pathname) {
				return;
			}
			const next = new SvelteURL(url.href);
			pendingUrl = next;
			// Updates query params on the current route URL; base path comes from page.url.
			// eslint-disable-next-line svelte/no-navigation-without-resolve
			void goto(next, { replace: true, reset: false }).finally(() => {
				if (pendingUrl === next) {
					pendingUrl = null;
				}
			});
		}
	};
}
