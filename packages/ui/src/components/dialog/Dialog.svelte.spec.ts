import { describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import DialogDemo from './Dialog.demo.svelte';

describe('Dialog', () => {
	it('moves focus inside on open and keeps Tab inside', async () => {
		const screen = await render(DialogDemo);
		await screen.getByRole('button', { name: 'Buka dialog' }).click();
		const dialog = page.getByRole('dialog', { name: 'Ubah gudang' });
		await expect.element(dialog).toBeVisible();
		const panel = dialog.element();
		expect(panel.contains(document.activeElement)).toBe(true);
		for (let step = 0; step < 6; step++) {
			await userEvent.tab();
			expect(panel.contains(document.activeElement)).toBe(true);
		}
	});

	it('closes on Escape and returns focus to its trigger', async () => {
		const screen = await render(DialogDemo);
		const trigger = screen.getByRole('button', { name: 'Buka dialog' });
		await trigger.click();
		await expect.element(page.getByRole('dialog')).toBeVisible();
		await userEvent.keyboard('{Escape}');
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
		await expect.element(screen.getByTestId('state')).toHaveTextContent('tertutup');
		await expect.element(trigger).toHaveFocus();
	});

	it('takes its name from the title and its description from description', async () => {
		await render(DialogDemo, { open: true, description: 'Nama tampil di semua dokumen.' });
		const dialog = page.getByRole('dialog', { name: 'Ubah gudang' });
		await expect.element(dialog).toHaveAccessibleDescription('Nama tampil di semua dokumen.');
		const labelledBy = dialog.element().getAttribute('aria-labelledby');
		expect(document.getElementById(labelledBy ?? '')?.textContent).toBe('Ubah gudang');
	});

	it('closes from the close button with the overridable label', async () => {
		const screen = await render(DialogDemo, { open: true, labels: { close: 'Tutup dialog' } });
		await page.getByRole('button', { name: 'Tutup dialog' }).click();
		await expect.element(screen.getByTestId('state')).toHaveTextContent('tertutup');
	});

	it('applies the size variant', async () => {
		await render(DialogDemo, { open: true, size: 'lg' });
		await expect.element(page.getByRole('dialog')).toHaveClass('max-w-2xl');
	});
});
