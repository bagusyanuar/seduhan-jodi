import { goto } from '$app/navigation';
import { navigating, page } from '$app/state';
import type { ListUrlAdapter } from '@seduhan/web-core';
import { createListUrl } from '@seduhan/web-kit';

export function createSvelteKitListUrl(): ListUrlAdapter {
	return createListUrl({
		currentUrl: () => page.url,
		pendingPathname: () => navigating.to?.url.pathname,
		// Updates query params on the current route URL; base path comes from page.url.
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		goto: (url, options) => goto(url, options)
	});
}
