import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import AlertDemo from './Alert.demo.svelte';

describe('Alert', () => {
	it('sets role="alert" for danger when live is true', async () => {
		const dangerLive = await render(AlertDemo, { tone: 'danger', live: true });
		await expect.element(dangerLive.getByRole('alert')).toBeVisible();
	});

	it('sets role="alert" for warning when live is true', async () => {
		const warningLive = await render(AlertDemo, { tone: 'warning', live: true });
		await expect.element(warningLive.getByRole('alert')).toBeVisible();
	});

	it('sets role="status" for info when live is true', async () => {
		const infoLive = await render(AlertDemo, { tone: 'info', live: true });
		await expect.element(infoLive.getByRole('status')).toBeVisible();
	});

	it('sets role="status" for success when live is true', async () => {
		const successLive = await render(AlertDemo, { tone: 'success', live: true });
		await expect.element(successLive.getByRole('status')).toBeVisible();
	});

	it('sets no role when live is false', async () => {
		const screen = await render(AlertDemo, { tone: 'danger', live: false });
		expect(screen.container.querySelector('[role="alert"]')).toBeNull();
		expect(screen.container.querySelector('[role="status"]')).toBeNull();
	});

	it('calls onDismiss when clicking the dismiss button with Indonesian label "Tutup"', async () => {
		const onDismiss = vi.fn();
		const screen = await render(AlertDemo, { dismissible: true, onDismiss });
		const button = screen.getByRole('button', { name: 'Tutup' });
		await expect.element(button).toBeVisible();
		await button.click();
		expect(onDismiss).toHaveBeenCalledTimes(1);
	});
});
