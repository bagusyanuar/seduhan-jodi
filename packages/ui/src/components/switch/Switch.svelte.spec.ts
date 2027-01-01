import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import SwitchDemo from './Switch.demo.svelte';

describe('Switch', () => {
	it('renders role="switch" with aria-checked and toggles on Space', async () => {
		const screen = await render(SwitchDemo);
		const toggle = screen.getByRole('switch');
		await expect.element(toggle).toHaveAttribute('aria-checked', 'false');

		(toggle.element() as HTMLElement).focus();
		await userEvent.keyboard(' ');

		await expect.element(toggle).toHaveAttribute('aria-checked', 'true');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('on');
	});

	it('toggles when clicking the label text', async () => {
		const screen = await render(SwitchDemo);
		await screen.getByText('Barang aktif').click();
		await expect.element(screen.getByRole('switch')).toHaveAttribute('aria-checked', 'true');
	});

	it('wires id, describedby, invalid, and required from FormField', async () => {
		const screen = await render(SwitchDemo, {
			withFormField: true,
			required: true,
			hint: 'Berlaku untuk transaksi B2B',
			error: 'Status PKP belum dipilih'
		});
		const toggle = screen.getByRole('switch');
		await expect.element(toggle).toHaveAttribute('id', 'pkp-switch');
		await expect
			.element(toggle)
			.toHaveAttribute('aria-describedby', 'pkp-switch-hint pkp-switch-error');
		await expect.element(toggle).toHaveAttribute('aria-invalid', 'true');
		await expect.element(toggle).toHaveAttribute('aria-required', 'true');
	});
});
