import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import DropdownMenuDemo from './DropdownMenu.demo.svelte';

describe('DropdownMenu', () => {
	it('wires the trigger snippet as the menu button', async () => {
		const screen = await render(DropdownMenuDemo);
		const trigger = screen.getByRole('button', { name: 'Aksi' });
		await expect.element(trigger).toHaveAttribute('aria-haspopup', 'menu');
		await trigger.click();
		await expect.element(page.getByRole('menu')).toBeVisible();
		await expect.element(trigger).toHaveAttribute('aria-expanded', 'true');
	});

	it('calls onSelect of the chosen item and closes', async () => {
		const onSelect = vi.fn();
		const screen = await render(DropdownMenuDemo, { onSelect });
		await screen.getByRole('button', { name: 'Aksi' }).click();
		await page.getByRole('menuitem', { name: 'Ubah' }).click();
		expect(onSelect).toHaveBeenCalledWith('Ubah');
		await expect.element(page.getByRole('menu')).not.toBeInTheDocument();
	});

	it('selects from the keyboard', async () => {
		const onSelect = vi.fn();
		const screen = await render(DropdownMenuDemo, { onSelect });
		screen.getByRole('button', { name: 'Aksi' }).element().focus();
		await userEvent.keyboard('{Enter}');
		await expect.element(page.getByRole('menu')).toBeVisible();
		await userEvent.keyboard('{ArrowDown}');
		await userEvent.keyboard('{Enter}');
		expect(onSelect).toHaveBeenCalledOnce();
	});

	it('does not call onSelect of a disabled item', async () => {
		const onSelect = vi.fn();
		const screen = await render(DropdownMenuDemo, { onSelect, disableEdit: true });
		await screen.getByRole('button', { name: 'Aksi' }).click();
		const edit = page.getByRole('menuitem', { name: 'Ubah' });
		await expect.element(edit).toHaveAttribute('aria-disabled', 'true');
		await edit.click({ force: true });
		expect(onSelect).not.toHaveBeenCalled();
	});

	it('gives a danger item the danger text tone', async () => {
		const screen = await render(DropdownMenuDemo);
		await screen.getByRole('button', { name: 'Aksi' }).click();
		await expect
			.element(page.getByRole('menuitem', { name: 'Hapus' }))
			.toHaveClass('text-danger-text');
	});

	it('renders the header above the items without making it a menu item', async () => {
		const screen = await render(DropdownMenuDemo, { withHeader: true });
		await screen.getByRole('button', { name: 'Aksi' }).click();
		await expect.element(page.getByText('Yuli Mock')).toBeVisible();
		await expect.element(page.getByRole('menuitem', { name: 'Yuli Mock' })).not.toBeInTheDocument();
	});
});
