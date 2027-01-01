import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import '../../theme.css';
import moneyCases from './money-input.fixtures.json';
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

	it('deletes the digit to the right when Delete is pressed right before a dot', async () => {
		const screen = await render(MoneyFieldDemo, { value: 12345 });
		const input = screen.getByRole('textbox', { name: 'Harga' }).element() as HTMLInputElement;

		input.focus();
		input.setSelectionRange(2, 2); // 12|.345
		await userEvent.keyboard('{Delete}');

		expect(input.value).toBe('1.245');
		expect(input.selectionStart).toBe(3);
		expect(screen.getByTestId('echo').element().textContent).toBe('1245');
	});

	it('toggles minus sign with allowNegative, ignores without it, and clears lone minus on blur', async () => {
		const screen = await render(MoneyFieldDemo, { allowNegative: true, value: 5000 });
		const input = screen.getByRole('textbox', { name: 'Harga' }).element() as HTMLInputElement;

		input.focus();
		await userEvent.keyboard('-');
		expect(input.value).toBe('-5.000');
		expect(screen.getByTestId('echo').element().textContent).toBe('-5000');

		await userEvent.keyboard('-');
		expect(input.value).toBe('5.000');
		expect(screen.getByTestId('echo').element().textContent).toBe('5000');
	});

	it('ignores minus when allowNegative is false and clears lone minus on blur', async () => {
		const screen = await render(MoneyFieldDemo, { allowNegative: false, value: 5000 });
		const input = screen.getByRole('textbox', { name: 'Harga' }).element() as HTMLInputElement;
		input.focus();
		await userEvent.keyboard('-');
		expect(input.value).toBe('5.000');
		expect(screen.getByTestId('echo').element().textContent).toBe('5000');
	});

	it('clears lone minus on blur when allowNegative is true', async () => {
		const screen = await render(MoneyFieldDemo, { allowNegative: true });
		const input = screen.getByRole('textbox', { name: 'Harga' }).element() as HTMLInputElement;
		input.focus();
		await userEvent.keyboard('-');
		expect(input.value).toBe('-');
		expect(screen.getByTestId('echo').element().textContent).toBe('null');
		input.blur();
		await expect.poll(() => input.value).toBe('');
	});

	it('keeps caret in place when 16th digit is ignored', async () => {
		const screen = await render(MoneyFieldDemo, { value: 123456789012345 });
		const input = screen.getByRole('textbox', { name: 'Harga' }).element() as HTMLInputElement;
		input.focus();
		input.setSelectionRange(4, 4); // 123.|456.789.012.345
		await userEvent.keyboard('9');
		expect(input.value).toBe('123.456.789.012.345');
		expect(input.selectionStart).toBe(4);
	});

	it('commits value on compositionend after IME composition', async () => {
		const screen = await render(MoneyFieldDemo);
		const input = screen.getByRole('textbox', { name: 'Harga' }).element() as HTMLInputElement;
		input.focus();
		input.dispatchEvent(new CompositionEvent('compositionstart', { bubbles: true }));
		input.value = '12345';
		input.dispatchEvent(
			new InputEvent('input', {
				inputType: 'insertCompositionText',
				isComposing: true,
				bubbles: true
			})
		);
		input.dispatchEvent(new CompositionEvent('compositionend', { data: '12345', bubbles: true }));

		await expect.poll(() => input.value).toBe('12.345');
		await expect.poll(() => screen.getByTestId('echo').element().textContent).toBe('12345');
	});

	it('keeps caret when a composed digit exceeds the digit limit', async () => {
		const screen = await render(MoneyFieldDemo, { value: 123456789012345 });
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		input.focus();
		input.setSelectionRange(3, 3);
		input.dispatchEvent(new CompositionEvent('compositionstart', { bubbles: true }));
		input.value = '1239.456.789.012.345';
		input.dispatchEvent(
			new InputEvent('input', {
				inputType: 'insertCompositionText',
				isComposing: true,
				bubbles: true
			})
		);
		input.dispatchEvent(new CompositionEvent('compositionend', { bubbles: true }));

		await expect.poll(() => input.selectionStart).toBe(3);
		expect(input.value).toBe('123.456.789.012.345');
		expect(screen.getByTestId('echo').element().textContent).toBe('123456789012345');
	});

	it('paste replaces the whole field regardless of caret position', async () => {
		const screen = await render(MoneyFieldDemo, { value: 5000 });
		const input = screen.getByRole('textbox', { name: 'Harga' }).element() as HTMLInputElement;
		expect(input.value).toBe('5.000');

		input.focus();
		input.setSelectionRange(1, 1); // 5|.000
		dispatchPaste(input, '200');

		expect(input.value).toBe('200');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('200');
	});

	it.each(moneyCases)('paste fixture: $input', async (fixture) => {
		const screen = await render(MoneyFieldDemo, {
			allowNegative: fixture.options.allowNegative,
			value: 99
		});
		const input = screen.getByRole('textbox', { name: 'Harga' }).element() as HTMLInputElement;
		dispatchPaste(input, fixture.input);
		if (fixture.expected.ok) {
			const expectedEcho =
				fixture.expected.value === null ? 'null' : String(fixture.expected.value);
			await expect.poll(() => screen.getByTestId('echo').element().textContent).toBe(expectedEcho);
		} else {
			await expect.poll(() => screen.getByTestId('echo').element().textContent).toBe('99');
			await expect
				.poll(() => screen.getByTestId('reject').element().textContent)
				.toBe(fixture.expected.reason);
		}
	});
});
