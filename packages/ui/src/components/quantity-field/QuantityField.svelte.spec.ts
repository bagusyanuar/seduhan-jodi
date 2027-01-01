import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import '../../theme.css';
import QuantityFieldDemo from './QuantityField.demo.svelte';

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

describe('QuantityField', () => {
	it('typing 1.250 gives "1.25"', async () => {
		const screen = await render(QuantityFieldDemo);
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		input.focus();
		await userEvent.keyboard('1.250');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('1.25');
	});

	it('pasting 1.250 gives "1250"', async () => {
		const screen = await render(QuantityFieldDemo);
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		dispatchPaste(input, '1.250');
		expect(input.value).toBe('1.250');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('1250');
	});

	it('keeps "2," while focused even when binding echoes "2"', async () => {
		const screen = await render(QuantityFieldDemo);
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		input.focus();
		await userEvent.keyboard('2,');

		expect(input.value).toBe('2,');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('2');

		input.blur();
		await expect.poll(() => input.value).toBe('2');
	});

	it('sets inputmode="decimal" by default', async () => {
		const screen = await render(QuantityFieldDemo);
		await expect.element(screen.getByRole('textbox')).toHaveAttribute('inputmode', 'decimal');
	});

	it('sets inputmode="text" when allowNegative is true', async () => {
		const screen = await render(QuantityFieldDemo, { allowNegative: true });
		await expect.element(screen.getByRole('textbox')).toHaveAttribute('inputmode', 'text');
	});

	it('reformats when external value changes', async () => {
		const screen = await render(QuantityFieldDemo);
		const input = screen.getByRole('textbox');
		await screen.getByRole('button', { name: 'Set1500' }).click();
		await expect.element(input).toHaveValue('1.500,25');
	});

	it('rejects invalid paste, keeps value, fills live region, and calls onReject', async () => {
		const screen = await render(QuantityFieldDemo, { value: '5' });
		const input = screen.getByRole('textbox').element() as HTMLInputElement;

		dispatchPaste(input, '0,12345');

		expect(input.value).toBe('5');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('5');
		await expect.element(screen.getByTestId('reject')).toHaveTextContent('fraction');
		const live = screen.container.querySelector('[aria-live="polite"]');
		expect(live?.textContent).toBe('Maksimal 4 angka di belakang koma');
	});

	it('wires id, describedby (including unit), invalid, and required from FormField', async () => {
		const screen = await render(QuantityFieldDemo, { withFormField: true, unit: 'kg' });
		const input = screen.getByRole('textbox', { name: /Jumlah/ });
		await expect.element(input).toHaveAttribute('id', 'qty');
		await expect
			.element(input)
			.toHaveAttribute('aria-describedby', 'qty-hint qty-error qty-unit');
		await expect.element(input).toHaveAttribute('aria-invalid', 'true');
		await expect.element(input).toHaveAttribute('aria-required', 'true');
		await expect.element(screen.getByText('kg')).toHaveAttribute('id', 'qty-unit');
	});
});
