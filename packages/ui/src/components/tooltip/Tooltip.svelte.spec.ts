import { describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import TooltipDemo from './Tooltip.demo.svelte';

describe('Tooltip', () => {
	it('appears on focus of its trigger after the delay', async () => {
		await render(TooltipDemo);
		await userEvent.tab();
		const trigger = page.getByRole('button', { name: 'Info stok' });
		await expect.element(trigger).toHaveFocus();
		await expect.element(page.getByText('Stok dihitung dari semua lokasi')).toBeVisible();
		await expect.element(trigger).toHaveAccessibleDescription('Stok dihitung dari semua lokasi');
	});

	it('waits for the delay before opening on hover', async () => {
		await render(TooltipDemo);
		const started = performance.now();
		await page.getByRole('button', { name: 'Info stok' }).hover();
		await expect.element(page.getByText('Stok dihitung dari semua lokasi')).toBeVisible();
		expect(performance.now() - started).toBeGreaterThanOrEqual(300);
	});

	it('closes on Escape', async () => {
		await render(TooltipDemo);
		await userEvent.tab();
		await expect.element(page.getByText('Stok dihitung dari semua lokasi')).toBeVisible();
		await userEvent.keyboard('{Escape}');
		await expect.element(page.getByText('Stok dihitung dari semua lokasi')).not.toBeInTheDocument();
	});
});
