import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import PasswordField from './PasswordField.svelte';

describe('PasswordField', () => {
	it('toggles visibility with aria-pressed and the label', async () => {
		const screen = await render(PasswordField, { id: 'password', 'aria-label': 'Password' });
		const input = screen.container.querySelector('#password');
		expect(input?.getAttribute('type')).toBe('password');

		const toggle = screen.getByRole('button', { name: 'Tampilkan password' });
		await expect.element(toggle).toHaveAttribute('aria-pressed', 'false');
		await toggle.click();

		const hide = screen.getByRole('button', { name: 'Sembunyikan password' });
		await expect.element(hide).toHaveAttribute('aria-pressed', 'true');
		expect(input?.getAttribute('type')).toBe('text');
	});

	it('uses the given labels', async () => {
		const screen = await render(PasswordField, {
			id: 'password',
			labels: { show: 'Lihat', hide: 'Tutup' }
		});
		await expect.element(screen.getByRole('button', { name: 'Lihat' })).toBeVisible();
	});
});
