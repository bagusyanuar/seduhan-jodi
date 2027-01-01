import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import RadioGroupDemo from './RadioGroup.demo.svelte';

describe('RadioGroup', () => {
	it('navigates and selects with arrow keys using a single tab stop', async () => {
		const screen = await render(RadioGroupDemo);
		const first = screen.getByRole('radio', { name: 'Tunai' });
		const second = screen.getByRole('radio', { name: 'Tempo' });
		const third = screen.getByRole('radio', { name: 'Transfer bank' });

		// Selected item has tabindex="0", others have "-1" (roving tabindex).
		await expect.element(first).toHaveAttribute('tabindex', '0');
		await expect.element(second).toHaveAttribute('tabindex', '-1');
		await expect.element(third).toHaveAttribute('tabindex', '-1');

		(first.element() as HTMLElement).focus();
		await userEvent.keyboard('{ArrowDown}');

		await expect.element(second).toBeChecked();
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('tempo');
	});

	it('wires aria-labelledby, describedby, invalid, and required from FormField', async () => {
		const screen = await render(RadioGroupDemo, {
			withFormField: true,
			required: true,
			hint: 'Pilih salah satu',
			error: 'Metode bayar wajib dipilih'
		});
		const group = screen.getByRole('radiogroup');
		await expect.element(group).toHaveAttribute('aria-labelledby', 'payment-method-label');
		await expect
			.element(group)
			.toHaveAttribute('aria-describedby', 'payment-method-hint payment-method-error');
		await expect.element(group).toHaveAttribute('aria-invalid', 'true');
		await expect.element(group).toHaveAttribute('aria-required', 'true');
	});

	it('links item description via aria-describedby', async () => {
		const screen = await render(RadioGroupDemo);
		const firstRadio = screen.getByRole('radio', { name: 'Tunai' });
		const descId = firstRadio.element().getAttribute('aria-describedby');
		expect(descId).toBeTruthy();
		const descEl = screen.container.querySelector(`#${descId}`);
		expect(descEl?.textContent).toBe('Dibayar langsung');
	});
});
