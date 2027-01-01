import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import TextareaDemo from './Textarea.demo.svelte';

describe('Textarea', () => {
	it('wires id, describedby, invalid, and required from FormField', async () => {
		const screen = await render(TextareaDemo, {
			withFormField: true,
			required: true,
			hint: 'Maksimal 200 karakter',
			error: 'Catatan wajib diisi'
		});
		const textarea = screen.getByRole('textbox', { name: /Catatan/ });
		await expect.element(textarea).toHaveAttribute('id', 'note-field');
		await expect
			.element(textarea)
			.toHaveAttribute('aria-describedby', 'note-field-hint note-field-error');
		await expect.element(textarea).toHaveAttribute('aria-invalid', 'true');
		await expect.element(textarea).toHaveAttribute('aria-required', 'true');
	});

	it('renders the character counter with aria-hidden when showCount and maxlength are set', async () => {
		const screen = await render(TextareaDemo, {
			value: '123456789012',
			maxlength: 200,
			showCount: true
		});
		const counter = screen.getByText('12/200');
		await expect.element(counter).toBeVisible();
		await expect.element(counter).toHaveAttribute('aria-hidden', 'true');
	});

	it('binds value both ways', async () => {
		const screen = await render(TextareaDemo);
		const textarea = screen.getByRole('textbox');
		await textarea.fill('Barang rusak');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('Barang rusak');
	});

	it('supports disabled state', async () => {
		const disabledScreen = await render(TextareaDemo, { disabled: true, value: 'Terkunci' });
		await expect.element(disabledScreen.getByRole('textbox')).toBeDisabled();
	});
});
