import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import '../../theme.css';
import TextFieldDemo from './TextField.demo.svelte';

describe('TextField', () => {
	it('sets aria-invalid when invalid', async () => {
		const screen = await render(TextFieldDemo, { invalid: true });
		await expect
			.element(screen.getByRole('textbox', { name: 'Nama' }))
			.toHaveAttribute('aria-invalid', 'true');
	});

	it('has no aria-invalid when valid', async () => {
		const screen = await render(TextFieldDemo);
		await expect.element(screen.getByRole('textbox')).not.toHaveAttribute('aria-invalid');
	});

	it('binds value both ways', async () => {
		const screen = await render(TextFieldDemo);
		const input = screen.getByRole('textbox');
		await input.fill('Kopi');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('Kopi');
		await screen.getByRole('button', { name: 'Ubah' }).click();
		await expect.element(input).toHaveValue('Diubah');
	});

	it('renders the prefix and suffix snippets', async () => {
		const screen = await render(TextFieldDemo, { withAdornments: true });
		await expect.element(screen.getByText('Rp')).toBeVisible();
		await expect.element(screen.getByText('/pcs')).toBeVisible();
	});

	it('shows the focus border and glow on the wrapper while the input has focus', async () => {
		const screen = await render(TextFieldDemo);
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		const wrapper = input.parentElement as HTMLElement;
		const restingBorder = getComputedStyle(wrapper).borderColor;
		expect(getComputedStyle(wrapper).boxShadow).toBe('none');
		input.focus();
		await expect.poll(() => getComputedStyle(wrapper).boxShadow).not.toBe('none');
		await expect.poll(() => getComputedStyle(wrapper).borderColor).not.toBe(restingBorder);
	});

	it('uses a distinct focus border colour when invalid', async () => {
		const validScreen = await render(TextFieldDemo);
		const validInput = validScreen.getByRole('textbox').element() as HTMLInputElement;
		const validWrapper = validInput.parentElement as HTMLElement;
		validInput.focus();
		await expect.poll(() => getComputedStyle(validWrapper).boxShadow).not.toBe('none');
		await Promise.all(validWrapper.getAnimations().map((animation) => animation.finished));
		const validFocusBorder = getComputedStyle(validWrapper).borderColor;
		await validScreen.unmount();

		const invalidScreen = await render(TextFieldDemo, { invalid: true });
		const invalidInput = invalidScreen.getByRole('textbox').element() as HTMLInputElement;
		const invalidWrapper = invalidInput.parentElement as HTMLElement;
		const restingInvalidBorder = getComputedStyle(invalidWrapper).borderColor;
		invalidInput.focus();
		await expect.poll(() => getComputedStyle(invalidWrapper).boxShadow).not.toBe('none');
		await expect
			.poll(() => getComputedStyle(invalidWrapper).borderColor)
			.not.toBe(restingInvalidBorder);
		await Promise.all(invalidWrapper.getAnimations().map((animation) => animation.finished));
		expect(getComputedStyle(invalidWrapper).borderColor).not.toBe(validFocusBorder);
	});

	it('is dimmed and not editable when disabled', async () => {
		const screen = await render(TextFieldDemo, { disabled: true });
		const input = screen.getByRole('textbox');
		await expect.element(input).toBeDisabled();
		const wrapper = (input.element() as HTMLElement).parentElement as HTMLElement;
		expect(getComputedStyle(wrapper).opacity).toBe('0.5');
		expect(wrapper.className).not.toContain('hover:border-line-strong');
	});
});
