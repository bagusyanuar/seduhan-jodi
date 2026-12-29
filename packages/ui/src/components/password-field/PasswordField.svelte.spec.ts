import { describe, expect, it } from 'vitest';
import { userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../theme.css';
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

	it('gives the toggle its own focus ring and no second ring on the field', async () => {
		const screen = await render(PasswordField, { id: 'password', 'aria-label': 'Password' });
		const toggle = screen
			.getByRole('button', { name: 'Tampilkan password' })
			.element() as HTMLElement;
		const wrapper = toggle.closest('div') as HTMLElement;
		// :focus-visible needs keyboard focus: tab from the input to the toggle.
		(screen.container.querySelector('#password') as HTMLInputElement).focus();
		await userEvent.tab();
		expect(document.activeElement).toBe(toggle);
		await expect.poll(() => getComputedStyle(toggle).boxShadow).not.toBe('none');
		expect(getComputedStyle(wrapper).boxShadow).toBe('none');
		expect(toggle.classList.contains('size-8')).toBe(true);
	});

	it('disables the toggle when disabled', async () => {
		const screen = await render(PasswordField, { id: 'password', disabled: true });
		await expect.element(screen.getByRole('button', { name: 'Tampilkan password' })).toBeDisabled();
	});
});
