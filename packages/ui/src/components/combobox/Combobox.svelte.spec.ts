import { describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import ComboboxDemo from './Combobox.demo.svelte';

describe('Combobox', () => {
	it('exposes combobox and listbox roles with aria-expanded', async () => {
		const screen = await render(ComboboxDemo);
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		await expect.element(input).toHaveAttribute('aria-expanded', 'false');
		await input.click();
		await userEvent.keyboard('{ArrowDown}');
		await expect.element(input).toHaveAttribute('aria-expanded', 'true');
		await expect.element(page.getByRole('listbox')).toBeVisible();
	});

	it('filters by what the user types and binds inputValue', async () => {
		const screen = await render(ComboboxDemo);
		await screen.getByRole('combobox', { name: 'Supplier' }).fill('gula');
		await expect.element(screen.getByTestId('query')).toHaveTextContent('gula');
		await expect.element(page.getByRole('option', { name: 'PT Gula Manis' })).toBeVisible();
		expect(page.getByRole('option').elements()).toHaveLength(1);
	});

	it('selects with ArrowDown and Enter', async () => {
		const screen = await render(ComboboxDemo);
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		await input.fill('susu');
		await userEvent.keyboard('{ArrowDown}');
		await userEvent.keyboard('{Enter}');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('sup-3');
		await expect.element(input).toHaveValue('UD Susu Segar');
	});

	it('shows the loading label while isLoading', async () => {
		const screen = await render(ComboboxDemo, { isLoading: true });
		await screen.getByRole('combobox', { name: 'Supplier' }).fill('kopi');
		await expect.element(page.getByRole('status')).toHaveTextContent('Memuat');
		await expect.element(page.getByRole('option')).not.toBeInTheDocument();
	});

	it('shows the empty label when nothing matches, and accepts custom labels', async () => {
		const screen = await render(ComboboxDemo, { labels: { empty: 'Supplier tidak ditemukan' } });
		await screen.getByRole('combobox', { name: 'Supplier' }).fill('teh');
		await expect.element(page.getByText('Supplier tidak ditemukan')).toBeVisible();
	});

	it('sets aria-invalid when invalid and cannot be used when disabled', async () => {
		const invalid = await render(ComboboxDemo, { invalid: true });
		await expect
			.element(invalid.getByRole('combobox', { name: 'Supplier' }))
			.toHaveAttribute('aria-invalid', 'true');
		await invalid.unmount();
		const disabled = await render(ComboboxDemo, { disabled: true });
		await expect.element(disabled.getByRole('combobox', { name: 'Supplier' })).toBeDisabled();
	});
});
