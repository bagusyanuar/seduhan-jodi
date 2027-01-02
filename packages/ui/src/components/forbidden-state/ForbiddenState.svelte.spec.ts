import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import ForbiddenState from './ForbiddenState.svelte';

describe('ForbiddenState', () => {
	it('renders the forbidden copy and uses homeHref for the dashboard link', async () => {
		const screen = await render(ForbiddenState, { homeHref: '/dashboard' });

		await expect.element(screen.getByText('Kamu tidak punya akses ke halaman ini')).toBeVisible();
		await expect
			.element(screen.getByText('Minta akses ke admin bila kamu membutuhkannya.'))
			.toBeVisible();
		await expect
			.element(screen.getByRole('link', { name: 'Ke Dashboard' }))
			.toHaveAttribute('href', '/dashboard');
	});
});
