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

	it('shows the focus ring on the wrapper while the input has focus', async () => {
		const screen = await render(TextFieldDemo);
		const input = screen.getByRole('textbox').element() as HTMLInputElement;
		const wrapper = input.parentElement as HTMLElement;
		expect(wrapper.className).toContain('has-[input:focus]:ring-2');
		expect(getComputedStyle(wrapper).boxShadow).toBe('none');
		input.focus();
		await expect.poll(() => getComputedStyle(wrapper).boxShadow).not.toBe('none');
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
