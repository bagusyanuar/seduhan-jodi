import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import '../../theme.css';
import MoneyFieldDemo from './MoneyField.demo.svelte';

function dispatchPaste(input: HTMLInputElement, text: string) {
	const dataTransfer = new DataTransfer();
	dataTransfer.setData('text/plain', text);
	const event = new InputEvent('beforeinput', {
		inputType: 'insertFromPaste',
		data: null,
		dataTransfer,
		bubbles: true,
		cancelable: true
	});
	input.dispatchEvent(event);
}

describe('MoneyField', () => {
	it('keeps caret after the typed digit when typing in the middle', async () => {
		const screen = await render(MoneyFieldDemo, { value: 1250000 });
		const input = screen.getByRole('textbox', { name: 'Harga' }).element() as HTMLInputElement;
		expect(input.value).toBe('1.250.000');

		input.focus();
		input.setSelectionRange(5, 5); // 1.250|.000
		await userEvent.keyboard('9');

		expect(input.value).toBe('12.509.000');
		expect(input.selectionStart).toBe(6);
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('12509000');
	});

	it('deletes the digit to the left when Backspace is pressed right after a dot', async () => {
		const screen = await render(MoneyFieldDemo, { value: 12345 });
		const input = screen.getByRole('textbox', { name: 'Harga' }).element() as HTMLInputElement;
		expect(input.value).toBe('12.345');

		input.focus();
		input.setSelectionRange(3, 3); // 12.|345
		await userEvent.keyboard('{Backspace}');

		expect(input.value).toBe('1.345');
		expect(input.selectionStart).toBe(1);
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('1345');
	});

	it('rejects invalid paste, keeps value, fills live region, and calls onReject', async () => {
		const screen = await render(MoneyFieldDemo, { value: 25000 });
		const input = screen.getByRole('textbox', { name: 'Harga' }).element() as HTMLInputElement;

		dispatchPaste(input, '1.250,50');

		expect(input.value).toBe('25.000');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('25000');
		await expect.element(screen.getByTestId('reject')).toHaveTextContent('fraction');
		const live = screen.container.querySelector('[aria-live="polite"]');
		expect(live?.textContent).toBe('Nominal harus rupiah bulat');
	});

	it('accepts valid paste and reformats', async () => {
		const screen = await render(MoneyFieldDemo);
		const input = screen.getByRole('textbox', { name: 'Harga' }).element() as HTMLInputElement;

		dispatchPaste(input, 'Rp 1.250.000');

		expect(input.value).toBe('1.250.000');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('1250000');
	});

	it('sets inputmode="numeric" by default', async () => {
		const screen = await render(MoneyFieldDemo);
		await expect.element(screen.getByRole('textbox')).toHaveAttribute('inputmode', 'numeric');
	});

	it('sets inputmode="text" when allowNegative is true', async () => {
		const screen = await render(MoneyFieldDemo, { allowNegative: true });
		await expect.element(screen.getByRole('textbox')).toHaveAttribute('inputmode', 'text');
	});

	it('reformats when external value changes', async () => {
		const screen = await render(MoneyFieldDemo);
		const input = screen.getByRole('textbox');
		await screen.getByRole('button', { name: 'Set50k' }).click();
		await expect.element(input).toHaveValue('50.000');
	});

	it('wires id, describedby, invalid, and required from FormField', async () => {
		const screen = await render(MoneyFieldDemo, { withFormField: true });
		const input = screen.getByRole('textbox', { name: /Harga/ });
		await expect.element(input).toHaveAttribute('id', 'price');
		await expect.element(input).toHaveAttribute('aria-describedby', 'price-hint price-error');
		await expect.element(input).toHaveAttribute('aria-invalid', 'true');
		await expect.element(input).toHaveAttribute('aria-required', 'true');
	});
});
