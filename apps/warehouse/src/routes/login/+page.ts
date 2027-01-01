import { redirectIfAuthenticated } from '@seduhan/web-core';
import { redirect } from '@sveltejs/kit';
import { session } from '$lib/shared/infrastructure/api';
import { setSplashStatus } from '$lib/shared/splash';
import type { PageLoad } from './$types';

// A signed-in user has no business on the login page: send them where they were going.
export const load: PageLoad = async ({ url }) => {
	setSplashStatus('Memeriksa akun...');
	const decision = await redirectIfAuthenticated(session, url);
	if (!decision.allow) redirect(307, decision.redirect);
};
