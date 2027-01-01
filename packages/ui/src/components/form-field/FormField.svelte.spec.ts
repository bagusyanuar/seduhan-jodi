import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import FormFieldDemo from './FormField.demo.svelte';
import FormFieldLabelIdDemo from './FormFieldLabelId.demo.svelte';

describe('FormField', () => {
	it('links the control to the label, hint, and error', async () => {
		const screen = await render(FormFieldDemo, {
			label: 'Nama barang',
			for: 'item-name',
			hint: 'Maksimal 100 karakter',
			error: 'Nama wajib diisi'
		});
		const input = screen.getByRole('textbox', { name: 'Nama barang' });
		await expect.element(input).toHaveAttribute('id', 'item-name');
		await expect
			.element(input)
			.toHaveAttribute('aria-describedby', 'item-name-hint item-name-error');
		await expect.element(input).toHaveAttribute('aria-invalid', 'true');
		await expect.element(screen.getByRole('alert')).toHaveTextContent('Nama wajib diisi');
	});

	it('renders every message of a string[] error', async () => {
		const screen = await render(FormFieldDemo, {
			label: 'Kode',
			for: 'code',
			error: ['Kode wajib diisi', 'Kode sudah dipakai']
		});
		const alert = screen.getByRole('alert');
		await expect.element(alert.getByText('Kode wajib diisi')).toBeVisible();
		await expect.element(alert.getByText('Kode sudah dipakai')).toBeVisible();
	});

	it('shows the required mark and sets aria-required', async () => {
		const screen = await render(FormFieldDemo, { label: 'Email', for: 'email', required: true });
		await expect.element(screen.getByText('*')).toBeVisible();
		await expect
			.element(screen.getByRole('textbox', { name: /Email/ }))
			.toHaveAttribute('aria-required', 'true');
	});

	it('has no describedby or alert without hint and error', async () => {
		const screen = await render(FormFieldDemo, { label: 'Catatan', for: 'note' });
		await expect.element(screen.getByRole('textbox')).not.toHaveAttribute('aria-describedby');
		expect(screen.container.querySelector('[role="alert"]')).toBeNull();
	});

	it('wires a checkbox too', async () => {
		const screen = await render(FormFieldDemo, {
			label: 'Persetujuan',
			for: 'consent',
			control: 'checkbox',
			hint: 'Wajib untuk melanjutkan'
		});
		await expect
			.element(screen.getByRole('checkbox'))
			.toHaveAttribute('aria-describedby', 'consent-hint');
	});

	it('gives a checkbox the invalid border when the field has an error', async () => {
		const screen = await render(FormFieldDemo, {
			label: 'Persetujuan',
			for: 'consent',
			control: 'checkbox',
			error: 'Wajib disetujui'
		});
		const box = screen.getByRole('checkbox');
		await expect.element(box).toHaveAttribute('aria-invalid', 'true');
		await expect.element(box).toHaveClass('border-danger-line');
		// Hover must not hide the invalid border.
		expect((box.element() as HTMLElement).className).not.toContain('hover:border-ink-subtle');
	});

	it('gives the label id "<for>-label" and exposes labelId in context', async () => {
		const screen = await render(FormFieldLabelIdDemo);
		const label = screen.container.querySelector('label');
		expect(label?.getAttribute('id')).toBe('payment-method-label');
		await expect
			.element(screen.getByTestId('context-probe'))
			.toHaveAttribute('data-label-id', 'payment-method-label');
	});
});
