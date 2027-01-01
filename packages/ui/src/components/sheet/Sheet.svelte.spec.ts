import { describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { overlay, press } from '../../test/pointer';
import SheetDemo from './Sheet.demo.svelte';
import SheetWithToasterDemo from './SheetWithToaster.demo.svelte';

describe('Sheet', () => {
	it('moves focus inside on open and traps Tab inside the panel', async () => {
		const screen = await render(SheetDemo);
		await screen.getByRole('button', { name: 'Buka panel' }).click();
		const sheet = page.getByRole('dialog', { name: 'Filter Pesanan' });
		await expect.element(sheet).toBeVisible();
		const panel = sheet.element();
		expect(panel.contains(document.activeElement)).toBe(true);
		for (let step = 0; step < 6; step++) {
			await userEvent.tab();
			expect(panel.contains(document.activeElement)).toBe(true);
		}
	});

	it('closes on Escape and returns focus to its trigger', async () => {
		const screen = await render(SheetDemo);
		const trigger = screen.getByRole('button', { name: 'Buka panel' });
		await trigger.click();
		await expect.element(page.getByRole('dialog')).toBeVisible();
		await userEvent.keyboard('{Escape}');
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
		await expect.element(screen.getByTestId('state')).toHaveTextContent('tertutup');
		await expect.element(trigger).toHaveFocus();
	});

	it('disables the close button and ignores Escape and overlay clicks with closeDisabled', async () => {
		const screen = await render(SheetDemo, { open: true, closeDisabled: true });
		await expect.element(page.getByRole('button', { name: 'Tutup' })).toBeDisabled();

		await userEvent.keyboard('{Escape}');
		await expect.element(screen.getByTestId('state')).toHaveTextContent('terbuka');

		await press(overlay());
		await expect.element(screen.getByTestId('state')).toHaveTextContent('terbuka');
	});

	it('applies side and size variants', async () => {
		await render(SheetDemo, { open: true, side: 'left', size: 'lg' });
		const panel = page.getByRole('dialog');
		await expect.element(panel).toHaveClass('left-0');
		await expect.element(panel).toHaveClass('border-r');
		await expect.element(panel).toHaveClass('max-w-[40rem]');
	});

	it('closes on a click on the overlay', async () => {
		const screen = await render(SheetDemo, { open: true });
		await press(overlay());
		await expect.element(screen.getByTestId('state')).toHaveTextContent('tertutup');
	});

	it('stays open when the user closes a toast shown over it', async () => {
		const screen = await render(SheetWithToasterDemo);
		await page.getByRole('button', { name: 'Terapkan' }).click();
		await expect.element(page.getByRole('alert')).toHaveTextContent('Gagal menerapkan filter');
		await press(
			page
				.getByRole('region', { name: 'Notifikasi' })
				.getByRole('button', { name: 'Tutup' })
				.element()
		);
		await expect.element(page.getByRole('alert')).not.toBeInTheDocument();
		await expect.element(screen.getByTestId('state')).toHaveTextContent('terbuka');
	});
});
