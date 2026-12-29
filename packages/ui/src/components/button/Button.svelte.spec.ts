import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import '../../theme.css';
import ButtonDemo from './Button.demo.svelte';

describe('Button', () => {
	it('is a type="button" by default', async () => {
		const screen = await render(ButtonDemo);
		await expect
			.element(screen.getByRole('button', { name: 'Simpan' }))
			.toHaveAttribute('type', 'button');
	});

	it('isLoading disables it, sets aria-busy, and renders the spinner', async () => {
		const screen = await render(ButtonDemo, { isLoading: true });
		const button = screen.getByRole('button', { name: /Simpan/ });
		await expect.element(button).toBeDisabled();
		await expect.element(button).toHaveAttribute('aria-busy', 'true');
		await expect.element(screen.getByRole('status')).toHaveTextContent('Memuat');
	});

	it('does not call onclick when disabled', async () => {
		const onclick = vi.fn();
		const screen = await render(ButtonDemo, { disabled: true, onclick });
		await screen.getByRole('button').click({ force: true });
		expect(onclick).not.toHaveBeenCalled();
	});

	it('calls onclick when enabled', async () => {
		const onclick = vi.fn();
		const screen = await render(ButtonDemo, { onclick });
		await screen.getByRole('button').click();
		expect(onclick).toHaveBeenCalledOnce();
	});

	it('renders a link for href', async () => {
		const screen = await render(ButtonDemo, { href: '/items', label: 'Barang' });
		await expect
			.element(screen.getByRole('link', { name: 'Barang' }))
			.toHaveAttribute('href', '/items');
	});

	it('has the focus-visible ring classes', async () => {
		const screen = await render(ButtonDemo, { variant: 'primary' });
		const button = screen.getByRole('button');
		await expect
			.element(button)
			.toHaveClass('focus-visible:ring-2', 'focus-visible:ring-focus-ring');
	});

	it('looks receded when disabled', async () => {
		const screen = await render(ButtonDemo, { variant: 'primary', disabled: true });
		const button = screen.getByRole('button');
		await expect.element(button).toHaveClass('disabled:opacity-50');
		expect(getComputedStyle(button.element()).opacity).toBe('0.5');
	});

	it('keeps its state attributes over caller attributes', async () => {
		const screen = await render(ButtonDemo, {
			href: '/items',
			isLoading: true,
			tabindex: 0,
			'aria-busy': false
		});
		// Without href an anchor has no link role, so find the element itself.
		const link = screen.container.querySelector('a');
		expect(link?.getAttribute('tabindex')).toBe('-1');
		expect(link?.getAttribute('aria-busy')).toBe('true');
		expect(link?.hasAttribute('href')).toBe(false);
	});

	it('lets the caller set type="submit"', async () => {
		const screen = await render(ButtonDemo, { type: 'submit' });
		await expect.element(screen.getByRole('button')).toHaveAttribute('type', 'submit');
	});
});
