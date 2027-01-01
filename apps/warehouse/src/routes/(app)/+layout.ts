import { requireAuth } from '@seduhan/web-core';
import { redirect } from '@sveltejs/kit';
import { session } from '$lib/shared/infrastructure/api';
import type { LayoutLoad } from './$types';

// Guard only (UX): the API checks every permission again. A status that stayed `unknown` with a
// boot error passes, so the layout can offer "Coba lagi" instead of a login page.
export const load: LayoutLoad = async ({ url }) => {
	const decision = await requireAuth(session, url);
	if (!decision.allow) redirect(307, decision.redirect);
};
