import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import SystemInfoCard from './SystemInfoCard.svelte';

describe('SystemInfoCard', () => {
	it('renders timezone and currency as text without inputs', async () => {
		const screen = await render(SystemInfoCard, {
			company: { timezone: 'Asia/Jakarta', currency: 'IDR' }
		});

		await expect.element(screen.getByText('Asia/Jakarta')).toBeVisible();
		await expect.element(screen.getByText('IDR')).toBeVisible();
		await expect.element(screen.getByRole('textbox')).not.toBeInTheDocument();
	});
});
