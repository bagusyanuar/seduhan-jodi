import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { overlay, press } from '../../test/pointer';
import ConfirmDialogDemo from './ConfirmDialog.demo.svelte';

const CONSEQUENCE = 'Barang "Kopi Arabika 1 kg" dihapus dan tidak bisa dipakai di dokumen baru.';

describe('ConfirmDialog', () => {
	it('shows the consequence as the dialog description', async () => {
		await render(ConfirmDialogDemo, { open: true });
		const dialog = page.getByRole('dialog', { name: 'Hapus barang?' });
		await expect.element(dialog).toHaveAccessibleDescription(CONSEQUENCE);
	});

	it('calls onConfirm and closes', async () => {
		const onConfirm = vi.fn();
		const screen = await render(ConfirmDialogDemo, { open: true, onConfirm });
		await page.getByRole('button', { name: 'Hapus', exact: true }).click();
		expect(onConfirm).toHaveBeenCalledOnce();
		await expect.element(screen.getByTestId('state')).toHaveTextContent('tertutup');
	});

	it('disables the confirm button with aria-busy while isLoading', async () => {
		await render(ConfirmDialogDemo, { open: true, isLoading: true });
		const confirm = page.getByRole('button', { name: 'Hapus', exact: true });
		await expect.element(confirm).toBeDisabled();
		await expect.element(confirm).toHaveAttribute('aria-busy', 'true');
	});

	it('stays open when an async onConfirm rejects', async () => {
		const onConfirm = vi.fn(() => Promise.reject(new Error('gagal')));
		const screen = await render(ConfirmDialogDemo, { open: true, onConfirm });
		const confirm = page.getByRole('button', { name: 'Hapus', exact: true });
		await confirm.click();
		expect(onConfirm).toHaveBeenCalledOnce();
		await expect.element(confirm).toBeEnabled();
		await expect.element(screen.getByTestId('state')).toHaveTextContent('terbuka');
	});

	it('is busy while an async onConfirm runs and closes after it resolves', async () => {
		let resolve: () => void = () => {};
		const onConfirm = vi.fn(() => new Promise<void>((done) => (resolve = done)));
		const screen = await render(ConfirmDialogDemo, { open: true, onConfirm });
		const confirm = page.getByRole('button', { name: 'Hapus', exact: true });
		await confirm.click();
		await expect.element(confirm).toHaveAttribute('aria-busy', 'true');
		await expect.element(page.getByRole('button', { name: 'Batal' })).toBeDisabled();
		resolve();
		await expect.element(screen.getByTestId('state')).toHaveTextContent('tertutup');
	});

	it('uses the danger button for tone danger and closes on cancel', async () => {
		const screen = await render(ConfirmDialogDemo, { open: true, tone: 'danger' });
		await expect
			.element(page.getByRole('button', { name: 'Hapus', exact: true }))
			.toHaveClass('bg-danger-solid');
		await page.getByRole('button', { name: 'Batal' }).click();
		await expect.element(screen.getByTestId('state')).toHaveTextContent('tertutup');
	});

	it('cannot be closed by the close button, Escape, or the overlay while onConfirm runs', async () => {
		let resolve: () => void = () => {};
		const onConfirm = vi.fn(() => new Promise<void>((done) => (resolve = done)));
		const screen = await render(ConfirmDialogDemo, { open: true, onConfirm });
		await page.getByRole('button', { name: 'Hapus', exact: true }).click();
		await expect.element(page.getByRole('button', { name: 'Tutup' })).toBeDisabled();
		await userEvent.keyboard('{Escape}');
		await press(overlay());
		await expect.element(screen.getByTestId('state')).toHaveTextContent('terbuka');
		resolve();
		await expect.element(screen.getByTestId('state')).toHaveTextContent('tertutup');
	});

	it('passes class and other attributes on to the dialog panel', async () => {
		await render(ConfirmDialogDemo, { open: true, class: 'mt-4', 'data-row': '7' });
		const dialog = page.getByRole('dialog');
		await expect.element(dialog).toHaveClass('mt-4');
		await expect.element(dialog).toHaveAttribute('data-row', '7');
	});
});
