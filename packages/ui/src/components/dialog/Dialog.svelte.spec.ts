import { describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import DialogDemo from './Dialog.demo.svelte';
import { overlay, press } from '../../test/pointer';
import DialogWithToasterDemo from './DialogWithToaster.demo.svelte';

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

	it('closes on a click on the overlay', async () => {
		const screen = await render(DialogDemo, { open: true });
		await press(overlay());
		await expect.element(screen.getByTestId('state')).toHaveTextContent('tertutup');
	});

	it('stays open when the user closes a toast shown over it', async () => {
		const screen = await render(DialogWithToasterDemo);
		await page.getByRole('button', { name: 'Simpan' }).click();
		await expect.element(page.getByRole('alert')).toHaveTextContent('Gudang gagal disimpan');
		await press(
			page
				.getByRole('region', { name: 'Notifikasi' })
				.getByRole('button', { name: 'Tutup' })
				.element()
		);
		await expect.element(page.getByRole('alert')).not.toBeInTheDocument();
		await expect.element(screen.getByTestId('state')).toHaveTextContent('terbuka');
	});

	it('disables the close button with closeDisabled', async () => {
		await render(DialogDemo, { open: true, closeDisabled: true });
		await expect.element(page.getByRole('button', { name: 'Tutup' })).toBeDisabled();
	});

	it('ignores Escape and overlay clicks while closeDisabled is true', async () => {
		const screen = await render(DialogDemo, { open: true, closeDisabled: true });
		await userEvent.keyboard('{Escape}');
		await expect.element(page.getByRole('dialog')).toBeVisible();
		await press(overlay());
		await expect.element(page.getByRole('dialog')).toBeVisible();
		await expect.element(screen.getByTestId('state')).toHaveTextContent('terbuka');
	});

	it('respects caller escapeKeydownBehavior when closeDisabled is false', async () => {
		const screen = await render(DialogDemo, {
			open: true,
			escapeKeydownBehavior: 'ignore'
		});
		await userEvent.keyboard('{Escape}');
		await expect.element(page.getByRole('dialog')).toBeVisible();
		await expect.element(screen.getByTestId('state')).toHaveTextContent('terbuka');
	});

	it('respects caller interactOutsideBehavior when closeDisabled is false', async () => {
		const screen = await render(DialogDemo, {
			open: true,
			interactOutsideBehavior: 'ignore'
		});
		await press(overlay());
		await expect.element(page.getByRole('dialog')).toBeVisible();
		await expect.element(screen.getByTestId('state')).toHaveTextContent('terbuka');
	});
});
