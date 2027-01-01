import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import MockBadge from './MockBadge.svelte';

describe('MockBadge', () => {
	it('renders "Data mock" when active', async () => {
		const screen = await render(MockBadge, { active: true });
		await expect.element(screen.getByText('Data mock')).toBeVisible();
	});

	it('renders nothing when inactive', async () => {
		const screen = await render(MockBadge, { active: false });
		await expect.element(screen.getByText('Data mock')).not.toBeInTheDocument();
	});
});
