import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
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

		await input.fill('  kopi  ');
		expect(onDebouncedChange).not.toHaveBeenCalled();

		await vi.advanceTimersByTimeAsync(299);
		expect(onDebouncedChange).not.toHaveBeenCalled();

		await vi.advanceTimersByTimeAsync(1);
		expect(onDebouncedChange).toHaveBeenCalledTimes(1);
		expect(onDebouncedChange).toHaveBeenCalledWith('kopi');
	});

	it('fires immediately on Enter and on clear button click, refocusing input on clear', async () => {
		const onDebouncedChange = vi.fn();
		const screen = await render(SearchFieldDemo, { onDebouncedChange });
		const input = screen.getByRole('searchbox', { name: 'Cari' });

		await input.fill('teh');
		await userEvent.keyboard('{Enter}');
		expect(onDebouncedChange).toHaveBeenCalledTimes(1);
		expect(onDebouncedChange).toHaveBeenLastCalledWith('teh');

		const clearButton = screen.getByRole('button', { name: 'Hapus pencarian' });
		await clearButton.click();
		expect(onDebouncedChange).toHaveBeenCalledTimes(2);
		expect(onDebouncedChange).toHaveBeenLastCalledWith('');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('');
		expect(document.activeElement).toBe(input.element());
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
});
