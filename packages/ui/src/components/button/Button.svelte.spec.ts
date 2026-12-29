import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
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
});
