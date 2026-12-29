import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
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
});
