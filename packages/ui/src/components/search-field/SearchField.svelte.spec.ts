import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import '../../theme.css';
import SearchFieldDemo from './SearchField.demo.svelte';

describe('SearchField', () => {
	beforeEach(() => {
		vi.useFakeTimers();
	});

	afterEach(() => {
		vi.useRealTimers();
	});

	it('calls onDebouncedChange once after 300 ms with trimmed value', async () => {
		const onDebouncedChange = vi.fn();
		const screen = await render(SearchFieldDemo, { onDebouncedChange });
		const input = screen.getByRole('searchbox', { name: 'Cari' });
		const el = input.element() as HTMLInputElement;

		el.value = '  kopi  ';
		el.dispatchEvent(new Event('input', { bubbles: true }));
		expect(onDebouncedChange).not.toHaveBeenCalled();

		await vi.advanceTimersByTimeAsync(299);
		expect(onDebouncedChange).not.toHaveBeenCalled();

		await vi.advanceTimersByTimeAsync(1);
		expect(onDebouncedChange).toHaveBeenCalledTimes(1);
		expect(onDebouncedChange).toHaveBeenCalledWith('kopi');
	});

	it('fires immediately on Enter without a second debounced call, and on clear button click refocusing input', async () => {
		const onDebouncedChange = vi.fn();
		const screen = await render(SearchFieldDemo, { onDebouncedChange });
		const input = screen.getByRole('searchbox', { name: 'Cari' });

		// Locator actions advance fake timers while they wait, so a slow `fill` can fire the debounce.
		const el = input.element() as HTMLInputElement;
		el.value = 'teh';
		el.dispatchEvent(new Event('input', { bubbles: true }));
		el.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
		expect(onDebouncedChange).toHaveBeenCalledTimes(1);
		expect(onDebouncedChange).toHaveBeenLastCalledWith('teh');

		await vi.advanceTimersByTimeAsync(300);
		expect(onDebouncedChange).toHaveBeenCalledTimes(1);

		const clearButton = screen.getByRole('button', { name: 'Hapus pencarian' });
		await clearButton.click();
		expect(onDebouncedChange).toHaveBeenCalledTimes(2);
		expect(onDebouncedChange).toHaveBeenLastCalledWith('');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('');
		expect(document.activeElement).toBe(input.element());
	});

	it('wires id, accessible name, describedby, invalid, and required from FormField', async () => {
		const screen = await render(SearchFieldDemo, {
			withFormField: true,
			required: true,
			hint: 'Ketik minimal 2 huruf',
			error: 'Pelanggan wajib dipilih'
		});
		const input = screen.getByRole('searchbox', { name: /Nama pelanggan/ });
		await expect.element(input).toHaveAttribute('id', 'cust');
		await expect.element(input).toHaveAttribute('aria-describedby', 'cust-hint cust-error');
		await expect.element(input).toHaveAttribute('aria-invalid', 'true');
		await expect.element(input).toHaveAttribute('aria-required', 'true');
	});

	it('does not show clear button or clear on Escape when readonly', async () => {
		const onDebouncedChange = vi.fn();
		const screen = await render(SearchFieldDemo, {
			value: 'kopi',
			readonly: true,
			onDebouncedChange
		});
		expect(screen.container.querySelector('button[aria-label="Hapus pencarian"]')).toBeNull();
		const input = screen.getByRole('searchbox', { name: 'Cari' });
		(input.element() as HTMLElement).focus();
		await userEvent.keyboard('{Escape}');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('kopi');
		expect(onDebouncedChange).not.toHaveBeenCalled();
	});

	it('clears and stops propagation on Escape when non-empty, but lets Escape close Dialog when empty', async () => {
		const onDebouncedChange = vi.fn();
		const screen = await render(SearchFieldDemo, {
			inDialog: true,
			value: 'susu',
			onDebouncedChange
		});
		const input = screen.getByRole('searchbox', { name: 'Cari' });
		(input.element() as HTMLElement).focus();

		await userEvent.keyboard('{Escape}');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('');
		await expect.element(screen.getByTestId('dialog-state')).toHaveTextContent('open');
		expect(onDebouncedChange).toHaveBeenCalledWith('');

		await userEvent.keyboard('{Escape}');
		await expect.element(screen.getByTestId('dialog-state')).toHaveTextContent('closed');
	});

	it('gives the clear button a 32px target without changing the field height', async () => {
		const screen = await render(SearchFieldDemo);
		const input = screen.getByRole('searchbox', { name: 'Cari' });
		const el = input.element() as HTMLInputElement;
		const fieldEl = el.parentElement as HTMLElement;
		const heightWithoutValue = fieldEl.getBoundingClientRect().height;

		el.value = 'kopi';
		el.dispatchEvent(new Event('input', { bubbles: true }));

		const clearButton = screen.getByRole('button', { name: 'Hapus pencarian' });
		await expect.element(clearButton).toBeVisible();

		const buttonRect = clearButton.element().getBoundingClientRect();
		expect(buttonRect.width).toBe(32);
		expect(buttonRect.height).toBe(32);
		expect(fieldEl.getBoundingClientRect().height).toBe(heightWithoutValue);
	});
});
