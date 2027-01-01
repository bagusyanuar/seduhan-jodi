import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import '../../theme.css';
import quantityCases from './quantity-input.fixtures.json';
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
		await expect.poll(() => screen.getByTestId('echo').element().textContent).toBe('1.25');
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
		await expect.element(input).toHaveAttribute('aria-describedby', 'qty-hint qty-error qty-unit');
		await expect.element(input).toHaveAttribute('aria-invalid', 'true');
		await expect.element(input).toHaveAttribute('aria-required', 'true');
		await expect.element(screen.getByText('kg')).toHaveAttribute('id', 'qty-unit');
	});

	it('B1: typing ,5 on empty field gives "0.5"', async () => {
		const screen = await render(QuantityFieldDemo);
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		input.focus();
		await userEvent.keyboard(',5');
		expect(screen.getByTestId('echo').element().textContent).toBe('0.5');
	});

	it('B1: deleting 2 from 2,5 then typing 3 gives "3.5"', async () => {
		const screen = await render(QuantityFieldDemo, { value: '2.5' });
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		input.focus();
		input.setSelectionRange(1, 1); // 2|,5
		await userEvent.keyboard('{Backspace}3');
		expect(screen.getByTestId('echo').element().textContent).toBe('3.5');
	});

	it('B1: typing 2, then ignored space then 5 gives "2.5"', async () => {
		const screen = await render(QuantityFieldDemo);
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		input.focus();
		await userEvent.keyboard('2,a5');
		expect(screen.getByTestId('echo').element().textContent).toBe('2.5');
	});

	it('B1: with allowNegative, typing 2, then - then 5 gives "-2.5"', async () => {
		const screen = await render(QuantityFieldDemo, { allowNegative: true });
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		input.focus();
		await userEvent.keyboard('2,-5');
		expect(screen.getByTestId('echo').element().textContent).toBe('-2.5');
	});

	it('M2: keeps caret in place when fraction digit limit is exceeded', async () => {
		const screen = await render(QuantityFieldDemo, { value: '12.3456' });
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		input.focus();
		input.setSelectionRange(3, 3); // 12,|3456
		await userEvent.keyboard('9');
		expect(input.value).toBe('12,3456');
		expect(input.selectionStart).toBe(3);
	});

	it('B2: commits value on compositionend after IME composition', async () => {
		const screen = await render(QuantityFieldDemo);
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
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

	it('M4: converts dot in IME compositionend data to decimal comma without touching existing thousand dots', async () => {
		const screen = await render(QuantityFieldDemo);
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		input.focus();
		input.dispatchEvent(new CompositionEvent('compositionstart', { bubbles: true }));
		input.value = '2.5';
		input.setSelectionRange(3, 3);
		input.dispatchEvent(
			new InputEvent('input', {
				inputType: 'insertCompositionText',
				isComposing: true,
				bubbles: true
			})
		);
		input.dispatchEvent(new CompositionEvent('compositionend', { data: '2.5', bubbles: true }));

		await expect.poll(() => input.value).toBe('2,5');
		await expect.poll(() => screen.getByTestId('echo').element().textContent).toBe('2.5');
	});

	it.each([
		{ name: 'appending a digit', composed: '1.2503', display: '12.503', value: '12503' },
		{ name: 'appending a decimal', composed: '1.250.5', display: '1.250,5', value: '1250.5' },
		{ name: 'deleting the last digit', composed: '1.25', display: '125', value: '125' },
		{ name: 'inserting a digit', composed: '19.250', display: '19.250', value: '19250' },
		{ name: 'replacing the last digit', composed: '1.259', display: '1.259', value: '1259' }
	])('M5: keeps thousand dots when an IME recomposes 1.250 by $name', async (testCase) => {
		const screen = await render(QuantityFieldDemo, { value: '1250' });
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		expect(input.value).toBe('1.250');

		input.focus();
		input.dispatchEvent(new CompositionEvent('compositionstart', { data: '1.250', bubbles: true }));
		input.value = testCase.composed;
		input.dispatchEvent(
			new InputEvent('input', {
				inputType: 'insertCompositionText',
				isComposing: true,
				bubbles: true
			})
		);
		input.dispatchEvent(
			new CompositionEvent('compositionend', { data: testCase.composed, bubbles: true })
		);

		await expect.poll(() => input.value).toBe(testCase.display);
		await expect.poll(() => screen.getByTestId('echo').element().textContent).toBe(testCase.value);
	});

	it('keeps caret when a composed digit exceeds the fraction limit', async () => {
		const screen = await render(QuantityFieldDemo, { value: '1.2345' });
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		input.focus();
		input.setSelectionRange(3, 3);
		input.dispatchEvent(new CompositionEvent('compositionstart', { bubbles: true }));
		input.value = '1,26345';
		input.dispatchEvent(
			new InputEvent('input', {
				inputType: 'insertCompositionText',
				isComposing: true,
				bubbles: true
			})
		);
		input.dispatchEvent(new CompositionEvent('compositionend', { bubbles: true }));

		await expect.poll(() => input.selectionStart).toBe(3);
		expect(input.value).toBe('1,2345');
		expect(screen.getByTestId('echo').element().textContent).toBe('1.2345');
	});

	it('ignores a composed decimal separator when maxFractionDigits is 0', async () => {
		const screen = await render(QuantityFieldDemo, { maxFractionDigits: 0 });
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		input.focus();
		input.dispatchEvent(new CompositionEvent('compositionstart', { bubbles: true }));
		input.value = '2,5';
		input.dispatchEvent(new CompositionEvent('compositionend', { data: '2,5', bubbles: true }));

		await expect.poll(() => input.value).toBe('25');
		expect(screen.getByTestId('echo').element().textContent).toBe('25');
	});

	it('paste replaces the whole field regardless of caret position', async () => {
		const screen = await render(QuantityFieldDemo, { value: '5000' });
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		expect(input.value).toBe('5.000');

		input.focus();
		input.setSelectionRange(1, 1); // 5|.000
		dispatchPaste(input, '200');

		expect(input.value).toBe('200');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('200');
	});

	it('shows stored fraction longer than maxFractionDigits without rounding and allows editing', async () => {
		const screen = await render(QuantityFieldDemo, { value: '2.5', maxFractionDigits: 0 });
		const input = screen.getByRole('textbox').element() as HTMLInputElement;

		expect(input.value).toBe('2,5');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('2.5');

		input.focus();
		await expect.poll(() => input.value).toBe('2,5');
		expect(screen.getByTestId('echo').element().textContent).toBe('2.5');

		input.blur();
		await expect.poll(() => input.value).toBe('2,5');
		expect(screen.getByTestId('echo').element().textContent).toBe('2.5');

		// Typing 7 at the end of 2,5 is ignored
		input.focus();
		input.setSelectionRange(3, 3);
		await userEvent.keyboard('7');
		expect(input.value).toBe('2,5');
		expect(screen.getByTestId('echo').element().textContent).toBe('2.5');

		// Typing 3 before the comma gives '23.5'
		input.setSelectionRange(1, 1); // 2|,5
		await userEvent.keyboard('3');
		expect(input.value).toBe('23,5');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('23.5');

		// Backspace at the end of 23,5 gives 23, then 23
		input.setSelectionRange(4, 4);
		await userEvent.keyboard('{Backspace}');
		expect(input.value).toBe('23,');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('23');

		await userEvent.keyboard('{Backspace}');
		expect(input.value).toBe('23');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('23');
	});

	it('allows deleting stored fraction digits one by one when longer than maxFractionDigits', async () => {
		const screen = await render(QuantityFieldDemo, { value: '2.5555', maxFractionDigits: 2 });
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		expect(input.value).toBe('2,5555');

		input.focus();
		input.setSelectionRange(6, 6);
		await userEvent.keyboard('{Backspace}{Backspace}');

		expect(input.value).toBe('2,55');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('2.55');
	});

	it('keeps stored fraction when editing before comma via IME with maxFractionDigits 0', async () => {
		const screen = await render(QuantityFieldDemo, { value: '2.5', maxFractionDigits: 0 });
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		expect(input.value).toBe('2,5');

		input.focus();
		input.dispatchEvent(new CompositionEvent('compositionstart', { data: '2,5', bubbles: true }));
		input.value = '23,5';
		input.dispatchEvent(
			new InputEvent('input', {
				inputType: 'insertCompositionText',
				isComposing: true,
				bubbles: true
			})
		);
		input.dispatchEvent(new CompositionEvent('compositionend', { data: '23,5', bubbles: true }));

		await expect.poll(() => input.value).toBe('23,5');
		await expect.poll(() => screen.getByTestId('echo').element().textContent).toBe('23.5');
	});

	it('keeps trailing zero in display after one Backspace on stored 2.5505 with maxFractionDigits 2', async () => {
		const screen = await render(QuantityFieldDemo, { value: '2.5505', maxFractionDigits: 2 });
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		expect(input.value).toBe('2,5505');

		input.focus();
		input.setSelectionRange(6, 6);
		await userEvent.keyboard('{Backspace}');

		expect(input.value).toBe('2,550');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('2.55');
	});

	it.each([
		{ value: '2.5555', maxFractionDigits: 4, display: '2,5555' },
		{ value: '2.5', maxFractionDigits: 0, display: '2,5' }
	])(
		'Backspace after the comma of $display moves the caret, then deletes the integer digit',
		async ({ value, maxFractionDigits, display }) => {
			const screen = await render(QuantityFieldDemo, { value, maxFractionDigits });
			const input = screen.getByRole('textbox').element() as HTMLInputElement;

			input.focus();
			input.setSelectionRange(2, 2); // 2,|5
			await userEvent.keyboard('{Backspace}');
			expect(input.value).toBe(display);
			expect(input.selectionStart).toBe(1);
			expect(screen.getByTestId('echo').element().textContent).toBe(value);

			await userEvent.keyboard('{Backspace}');
			await expect.poll(() => input.value).toBe(display.replace('2', '0'));
			await expect.element(screen.getByTestId('echo')).toHaveTextContent(value.replace('2', '0'));
		}
	);

	it('Delete before the comma moves the caret, then deletes the fraction digit', async () => {
		const screen = await render(QuantityFieldDemo, { value: '1250.57' });
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		expect(input.value).toBe('1.250,57');

		input.focus();
		input.setSelectionRange(5, 5); // 1.250|,57
		await userEvent.keyboard('{Delete}');
		expect(input.value).toBe('1.250,57');
		expect(input.selectionStart).toBe(6);
		expect(screen.getByTestId('echo').element().textContent).toBe('1250.57');

		await userEvent.keyboard('{Delete}');
		await expect.poll(() => input.value).toBe('1.250,7');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('1250.7');
	});

	it.each([
		{ value: '2.5555', maxFractionDigits: 4, caret: 2, display: '0,5555', next: '0.5555' },
		{ value: '2.5', maxFractionDigits: 0, caret: 2, display: '0,5', next: '0.5' },
		{ value: '1250.57', maxFractionDigits: 4, caret: 7, display: '0,7', next: '0.7' }
	])(
		'word deletion to the left in $value at $caret keeps the remaining fraction',
		async ({ value, maxFractionDigits, caret, display, next }) => {
			const screen = await render(QuantityFieldDemo, { value, maxFractionDigits });
			const input = screen.getByRole('textbox').element() as HTMLInputElement;
			const modifier = navigator.platform.startsWith('Mac') ? 'Alt' : 'Control';

			input.focus();
			input.setSelectionRange(caret, caret);
			await userEvent.keyboard(`{${modifier}>}{Backspace}{/${modifier}}`);

			await expect.poll(() => input.value).toBe(display);
			await expect.element(screen.getByTestId('echo')).toHaveTextContent(next);
			await expect.poll(() => input.selectionStart).toBe(1);
		}
	);

	it.each(quantityCases)('paste fixture: $input', async (fixture) => {
		const screen = await render(QuantityFieldDemo, {
			allowNegative: fixture.options.allowNegative,
			maxFractionDigits: fixture.options.maxFractionDigits,
			value: '99'
		});
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		dispatchPaste(input, fixture.input);
		if (fixture.expected.ok) {
			await expect
				.poll(() => screen.getByTestId('echo').element().textContent)
				.toBe(fixture.expected.value);
		} else {
			await expect.poll(() => screen.getByTestId('echo').element().textContent).toBe('99');
			await expect
				.poll(() => screen.getByTestId('reject').element().textContent)
				.toBe(fixture.expected.reason);
		}
	});
});
