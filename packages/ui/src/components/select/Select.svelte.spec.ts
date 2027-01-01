import { describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../theme.css';
import SelectDemo from './Select.demo.svelte';

describe('Select', () => {
	it('opens from the keyboard and selects with Enter', async () => {
		const screen = await render(SelectDemo);
		const trigger = screen.getByRole('combobox', { name: 'Satuan' });
		await expect.element(trigger).toHaveTextContent('Pilih');
		trigger.element().focus();
		await userEvent.keyboard('{Enter}');
		await expect.element(page.getByRole('listbox')).toBeVisible();
		await userEvent.keyboard('{ArrowDown}');
		await userEvent.keyboard('{Enter}');
		await expect.element(screen.getByTestId('echo')).not.toHaveTextContent('kosong');
		await expect.element(page.getByRole('listbox')).not.toBeInTheDocument();
	});

	it('selects by click and shows the label', async () => {
		const screen = await render(SelectDemo);
		await screen.getByRole('combobox', { name: 'Satuan' }).click();
		await page.getByRole('option', { name: 'Liter' }).click();
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('l');
		await expect.element(screen.getByRole('combobox')).toHaveTextContent('Liter');
	});

	it('cannot choose a disabled item', async () => {
		const screen = await render(SelectDemo);
		await screen.getByRole('combobox', { name: 'Satuan' }).click();
		const box = page.getByRole('option', { name: 'Box' });
		await expect.element(box).toHaveAttribute('aria-disabled', 'true');
		await box.click({ force: true });
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('kosong');
	});

	it('sets aria-invalid and the danger border when invalid', async () => {
		const screen = await render(SelectDemo, { invalid: true });
		const trigger = screen.getByRole('combobox');
		await expect.element(trigger).toHaveAttribute('aria-invalid', 'true');
		await expect.element(trigger).toHaveClass('border-danger-line');
	});

	it('does not open when disabled', async () => {
		const screen = await render(SelectDemo, { disabled: true });
		const trigger = screen.getByRole('combobox');
		await expect.element(trigger).toBeDisabled();
		await trigger.click({ force: true });
		await expect.element(page.getByRole('listbox')).not.toBeInTheDocument();
	});

	it('takes its id, label, and error state from FormField', async () => {
		const screen = await render(SelectDemo, { fieldError: 'Satuan wajib dipilih' });
		const trigger = screen.getByRole('combobox', { name: 'Satuan' });
		await expect.element(trigger).toHaveAttribute('id', 'unit');
		await expect.element(trigger).toHaveAttribute('aria-invalid', 'true');
		await expect.element(trigger).toHaveAttribute('aria-required', 'true');
		await expect.element(trigger).toHaveAccessibleDescription('Satuan wajib dipilih');
	});

	it('submits the value through a hidden input named name', async () => {
		const screen = await render(SelectDemo, { name: 'unit', value: 'kg' });
		const hidden = screen.container.querySelector<HTMLInputElement>('input[name="unit"]');
		expect(hidden?.value).toBe('kg');
	});

	it('keeps the focus border colour when hovered and keyboard-focused', async () => {
		const screen = await render(SelectDemo);
		const trigger = screen.getByRole('combobox', { name: 'Satuan' });
		const triggerEl = trigger.element() as HTMLElement;
		await userEvent.unhover(triggerEl);
		expect(triggerEl.matches(':hover')).toBe(false);
		await Promise.all(triggerEl.getAnimations().map((animation) => animation.finished));
		const restingBorder = getComputedStyle(triggerEl).borderColor;
		await userEvent.tab();
		expect(document.activeElement).toBe(triggerEl);
		await expect.poll(() => getComputedStyle(triggerEl).boxShadow).not.toBe('none');
		await expect.poll(() => getComputedStyle(triggerEl).borderColor).not.toBe(restingBorder);
		await Promise.all(triggerEl.getAnimations().map((animation) => animation.finished));
		const focusBorder = getComputedStyle(triggerEl).borderColor;
		await trigger.hover();
		await Promise.all(triggerEl.getAnimations().map((animation) => animation.finished));
		expect(getComputedStyle(triggerEl).borderColor).toBe(focusBorder);
	});
});
