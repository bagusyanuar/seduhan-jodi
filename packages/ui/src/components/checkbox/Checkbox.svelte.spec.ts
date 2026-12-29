import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import Checkbox from './Checkbox.svelte';
import CheckboxDemo from './Checkbox.demo.svelte';

describe('Checkbox', () => {
	it('gives aria-checked="mixed" when indeterminate', async () => {
		const screen = await render(CheckboxDemo, { indeterminate: true });
		await expect
			.element(screen.getByRole('checkbox', { name: 'Aktif' }))
			.toHaveAttribute('aria-checked', 'mixed');
	});

	it('toggles checked on click, also through the label', async () => {
		const screen = await render(CheckboxDemo);
		const box = screen.getByRole('checkbox', { name: 'Aktif' });
		await box.click();
		await expect.element(box).toHaveAttribute('aria-checked', 'true');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('ya');
		await screen.getByText('Aktif').click();
		await expect.element(box).toHaveAttribute('aria-checked', 'false');
	});

	it('has the focus ring and does not toggle when disabled', async () => {
		const screen = await render(CheckboxDemo, { disabled: true });
		const box = screen.getByRole('checkbox');
		await expect.element(box).toHaveClass('focus-visible:ring-2');
		await box.click({ force: true });
		await expect.element(box).toHaveAttribute('aria-checked', 'false');
	});

	it('takes its name from aria-label when it has no label, and passes other attributes on', async () => {
		const screen = await render(Checkbox, { 'aria-label': 'Pilih baris', 'data-row': '7' });
		const box = screen.getByRole('checkbox', { name: 'Pilih baris' });
		await expect.element(box).toHaveAttribute('data-row', '7');
	});
});
