import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../theme.css';
import ComboboxDemo from './Combobox.demo.svelte';

describe('Combobox', () => {
	it('opens a list as wide as the field and aligned with it', async () => {
		const screen = await render(ComboboxDemo);
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		await input.fill('kopi');
		const field = (input.element() as HTMLElement).parentElement as HTMLElement;
		const list = page.getByRole('listbox');
		await expect.element(list).toBeVisible();
		const box = (element: Element) => {
			const { left, width } = element.getBoundingClientRect();
			return { left: Math.round(left), width: Math.round(width) };
		};
		await expect.poll(() => box(list.element())).toEqual(box(field));
	});

	it('exposes combobox and listbox roles with aria-expanded', async () => {
		const screen = await render(ComboboxDemo);
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		await expect.element(input).toHaveAttribute('aria-expanded', 'false');
		await input.click();
		await userEvent.keyboard('{ArrowDown}');
		await expect.element(input).toHaveAttribute('aria-expanded', 'true');
		await expect.element(page.getByRole('listbox')).toBeVisible();
	});

	it('filters by what the user types and binds inputValue', async () => {
		const screen = await render(ComboboxDemo);
		await screen.getByRole('combobox', { name: 'Supplier' }).fill('gula');
		await expect.element(screen.getByTestId('query')).toHaveTextContent('gula');
		await expect.element(page.getByRole('option', { name: 'PT Gula Manis' })).toBeVisible();
		expect(page.getByRole('option').elements()).toHaveLength(1);
	});

	it('selects with ArrowDown and Enter', async () => {
		const screen = await render(ComboboxDemo);
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		await input.fill('susu');
		await userEvent.keyboard('{ArrowDown}');
		await userEvent.keyboard('{Enter}');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('sup-3');
		await expect.element(input).toHaveValue('UD Susu Segar');
	});

	it('shows the loading label while isLoading', async () => {
		const screen = await render(ComboboxDemo, { isLoading: true });
		await screen.getByRole('combobox', { name: 'Supplier' }).fill('kopi');
		await expect.element(page.getByRole('status')).toHaveTextContent('Memuat');
		await expect.element(page.getByRole('option')).not.toBeInTheDocument();
	});

	it('shows the empty label when nothing matches, and accepts custom labels', async () => {
		const screen = await render(ComboboxDemo, { labels: { empty: 'Supplier tidak ditemukan' } });
		await screen.getByRole('combobox', { name: 'Supplier' }).fill('teh');
		await expect.element(page.getByRole('status')).toHaveTextContent('Supplier tidak ditemukan');
	});

	it('sets aria-invalid when invalid and cannot be used when disabled', async () => {
		const invalid = await render(ComboboxDemo, { invalid: true });
		await expect
			.element(invalid.getByRole('combobox', { name: 'Supplier' }))
			.toHaveAttribute('aria-invalid', 'true');
		await invalid.unmount();
		const disabled = await render(ComboboxDemo, { disabled: true });
		await expect.element(disabled.getByRole('combobox', { name: 'Supplier' })).toBeDisabled();
	});

	it('restores the selected label when the list closes without a choice', async () => {
		const screen = await render(ComboboxDemo, { value: 'sup-1' });
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		await expect.element(input).toHaveValue('CV Kopi Nusantara');
		await input.fill('gula');
		await expect.element(page.getByRole('listbox')).toBeVisible();
		await userEvent.keyboard('{Escape}');
		await expect.element(input).toHaveValue('CV Kopi Nusantara');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('sup-1');
		await expect.element(screen.getByTestId('query')).toHaveTextContent('');
	});

	it('shows the label of a value set from outside, and clears it on reset', async () => {
		const screen = await render(ComboboxDemo);
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		await screen.getByRole('button', { name: 'Isi PT Gula Manis' }).click();
		await expect.element(input).toHaveValue('PT Gula Manis');
		await screen.getByRole('button', { name: 'Kosongkan' }).click();
		await expect.element(input).toHaveValue('');
	});

	it('keeps the value when the selected item is chosen again', async () => {
		const screen = await render(ComboboxDemo, { value: 'sup-3' });
		await screen.getByRole('button', { name: 'Tampilkan pilihan' }).click();
		await page.getByRole('option', { name: 'UD Susu Segar' }).click();
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('sup-3');
		await expect
			.element(screen.getByRole('combobox', { name: 'Supplier' }))
			.toHaveValue('UD Susu Segar');
	});

	it('keeps the chosen label when the caller replaces items with new search results', async () => {
		const screen = await render(ComboboxDemo);
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		await input.fill('susu');
		await userEvent.keyboard('{ArrowDown}');
		await userEvent.keyboard('{Enter}');
		await screen.rerender({ items: [{ value: 'sup-9', label: 'PT Lain' }] });
		await expect.element(input).toHaveValue('UD Susu Segar');
	});

	it('takes its id, label, and error state from FormField', async () => {
		const screen = await render(ComboboxDemo, { fieldError: 'Supplier wajib dipilih' });
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		await expect.element(input).toHaveAttribute('id', 'supplier');
		await expect.element(input).toHaveAttribute('aria-invalid', 'true');
		await expect.element(input).toHaveAttribute('aria-required', 'true');
		await expect.element(input).toHaveAccessibleDescription('Supplier wajib dipilih');
	});

	it('submits the value through a hidden input named name', async () => {
		const screen = await render(ComboboxDemo, { name: 'supplier', value: 'sup-2' });
		const hidden = screen.container.querySelector<HTMLInputElement>('input[name="supplier"]');
		expect(hidden?.value).toBe('sup-2');
	});

	it('clears an optional value when the user empties the text and closes the list', async () => {
		const screen = await render(ComboboxDemo, { value: 'sup-1' });
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		await input.fill('');
		await userEvent.keyboard('{Escape}');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('kosong');
		await expect.element(input).toHaveValue('');
	});

	it('keeps a required value when the user empties the text and closes the list', async () => {
		const screen = await render(ComboboxDemo, { value: 'sup-1', required: true });
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		await input.fill('');
		await userEvent.keyboard('{Escape}');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('sup-1');
		await expect.element(input).toHaveValue('CV Kopi Nusantara');
	});

	it('keeps the value when the user empties the text and chooses the same item again', async () => {
		const screen = await render(ComboboxDemo, { value: 'sup-1' });
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		await input.fill('');
		await page.getByRole('option', { name: 'CV Kopi Nusantara' }).click();
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('sup-1');
		await expect.element(input).toHaveValue('CV Kopi Nusantara');
		await input.fill('');
		await page.getByRole('option', { name: 'CV Kopi Nusantara' }).hover();
		await userEvent.keyboard('{Enter}');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('sup-1');
		await expect.element(input).toHaveValue('CV Kopi Nusantara');
	});

	it('has no clear button unless clearable, and none without a value', async () => {
		const plain = await render(ComboboxDemo, { value: 'sup-1' });
		expect(plain.getByRole('button', { name: 'Hapus pilihan' }).elements()).toHaveLength(0);
		await plain.unmount();
		const empty = await render(ComboboxDemo, { clearable: true });
		expect(empty.getByRole('button', { name: 'Hapus pilihan' }).elements()).toHaveLength(0);
	});

	it('clears the value and text, reports it, and returns focus to the input', async () => {
		const onValueChange = vi.fn();
		const screen = await render(ComboboxDemo, {
			clearable: true,
			value: 'sup-1',
			name: 'supplier',
			onValueChange
		});
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		await screen.getByRole('button', { name: 'Hapus pilihan' }).click();
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('kosong');
		await expect.element(input).toHaveValue('');
		await expect.element(input).toHaveFocus();
		expect(onValueChange.mock.calls).toEqual([['']]);
		const hidden = screen.container.querySelector<HTMLInputElement>('input[name="supplier"]');
		expect(hidden?.value ?? '').toBe('');
		expect(screen.getByRole('button', { name: 'Hapus pilihan' }).elements()).toHaveLength(0);
	});

	it('clears from the keyboard, also on a required field and with a custom label', async () => {
		const screen = await render(ComboboxDemo, {
			clearable: true,
			required: true,
			value: 'sup-2',
			labels: { clear: 'Hapus supplier' }
		});
		const clear = screen.getByRole('button', { name: 'Hapus supplier' });
		(clear.element() as HTMLElement).focus();
		await userEvent.keyboard('{Enter}');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('kosong');
		await expect.element(screen.getByRole('combobox', { name: 'Supplier' })).toHaveValue('');
	});

	it('closes an open list and resets the search when cleared', async () => {
		const screen = await render(ComboboxDemo, { clearable: true, value: 'sup-1' });
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		await input.fill('gula');
		await expect.element(page.getByRole('listbox')).toBeVisible();
		await screen.getByRole('button', { name: 'Hapus pilihan' }).click();
		await expect.element(input).toHaveAttribute('aria-expanded', 'false');
		await expect.element(input).toHaveValue('');
		await expect.element(screen.getByTestId('query')).toHaveTextContent('');
	});

	it('has no clear button when disabled or read only', async () => {
		const disabled = await render(ComboboxDemo, {
			clearable: true,
			value: 'sup-1',
			disabled: true
		});
		expect(disabled.getByRole('button', { name: 'Hapus pilihan' }).elements()).toHaveLength(0);
		await disabled.unmount();
		const readOnly = await render(ComboboxDemo, {
			clearable: true,
			value: 'sup-1',
			readonly: true
		});
		expect(readOnly.getByRole('button', { name: 'Hapus pilihan' }).elements()).toHaveLength(0);
	});

	it('shows every item from the caller when serverSearch is true, even with non-matching labels', async () => {
		const screen = await render(ComboboxDemo, {
			serverSearch: true,
			items: [
				{ value: 'loc-1', label: 'Gudang Utama' },
				{ value: 'loc-2', label: 'Cabang Selatan' }
			]
		});
		await screen.getByRole('combobox', { name: 'Supplier' }).fill('GDG-01');
		await expect.element(page.getByRole('option', { name: 'Gudang Utama' })).toBeVisible();
		await expect.element(page.getByRole('option', { name: 'Cabang Selatan' })).toBeVisible();
	});

	it('calls onOpenChange without forwarding it to the input element', async () => {
		const onOpenChange = vi.fn();
		const screen = await render(ComboboxDemo, { onOpenChange });
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		expect(input.element().getAttribute('onopenchange')).toBeNull();
		await screen.getByRole('button', { name: 'Tampilkan pilihan' }).click();
		expect(onOpenChange).toHaveBeenCalledWith(true);
		await userEvent.keyboard('{Escape}');
		expect(onOpenChange).toHaveBeenCalledWith(false);
	});

	it('shows errorMessage and retry button without items, announces it, and calls onRetry on click or reopen', async () => {
		const onRetry = vi.fn();
		const screen = await render(ComboboxDemo, {
			items: [],
			errorMessage: 'Gagal memuat data',
			onRetry
		});
		await screen.getByRole('button', { name: 'Tampilkan pilihan' }).click();
		expect(onRetry).toHaveBeenCalledTimes(1);
		await expect.element(page.getByRole('status')).toHaveTextContent('Gagal memuat data');
		await expect.element(page.getByRole('listbox').getByText('Gagal memuat data')).toBeVisible();
		await page.getByRole('button', { name: 'Coba lagi' }).click();
		expect(onRetry).toHaveBeenCalledTimes(2);
	});

	it('shows errorMessage below items when items exist, and supports custom retry label', async () => {
		const onRetry = vi.fn();
		const screen = await render(ComboboxDemo, {
			errorMessage: 'Gagal memuat halaman berikutnya',
			onRetry,
			labels: { retry: 'Ulangi' }
		});
		await screen.getByRole('button', { name: 'Tampilkan pilihan' }).click();
		await expect.element(page.getByRole('option', { name: 'CV Kopi Nusantara' })).toBeVisible();
		await expect
			.element(page.getByRole('listbox').getByText('Gagal memuat halaman berikutnya'))
			.toBeVisible();
		await page.getByRole('button', { name: 'Ulangi' }).click();
		expect(onRetry).toHaveBeenCalledTimes(2);
	});

	it('does not call onLoadMore while isLoadingMore, errored, or without hasMore', async () => {
		const onLoadMore = vi.fn();
		const manyItems = Array.from({ length: 20 }, (_, i) => ({
			value: `item-${i + 1}`,
			label: `Supplier ${i + 1}`
		}));
		const waitFrames = () =>
			new Promise<void>((resolve) =>
				requestAnimationFrame(() => requestAnimationFrame(() => resolve()))
			);

		const screen = await render(ComboboxDemo, {
			items: manyItems,
			hasMore: true,
			isLoadingMore: true,
			onLoadMore
		});
		await screen.getByRole('button', { name: 'Tampilkan pilihan' }).click();
		const listbox = page.getByRole('listbox').element() as HTMLElement;
		const scroller = listbox.querySelector<HTMLElement>('[data-combobox-viewport]') ?? listbox;
		await expect.poll(() => scroller.scrollHeight > scroller.clientHeight).toBe(true);
		scroller.scrollTop = scroller.scrollHeight;
		await waitFrames();
		expect(onLoadMore).not.toHaveBeenCalled();

		await screen.rerender({ isLoadingMore: false, errorMessage: 'Gagal' });
		scroller.scrollTop = scroller.scrollHeight;
		await waitFrames();
		expect(onLoadMore).not.toHaveBeenCalled();

		await screen.rerender({ errorMessage: undefined, hasMore: false });
		scroller.scrollTop = scroller.scrollHeight;
		await waitFrames();
		expect(onLoadMore).not.toHaveBeenCalled();
	});

	it('scrolls the list and loads more when navigating with ArrowDown', async () => {
		const onLoadMore = vi.fn();
		const manyItems = Array.from({ length: 12 }, (_, i) => ({
			value: `item-${i + 1}`,
			label: `Supplier ${i + 1}`
		}));
		const screen = await render(ComboboxDemo, {
			items: manyItems,
			hasMore: true,
			onLoadMore
		});
		await screen.getByRole('combobox', { name: 'Supplier' }).click();
		for (let i = 0; i < 12; i++) {
			await userEvent.keyboard('{ArrowDown}');
		}
		const listbox = page.getByRole('listbox').element() as HTMLElement;
		const scroller = listbox.querySelector<HTMLElement>('[data-combobox-viewport]') ?? listbox;
		expect(scroller.scrollTop).toBeGreaterThan(0);
		await expect.poll(() => onLoadMore.mock.calls.length).toBe(1);
	});

	it('returns focus to the input after clicking retry', async () => {
		const onRetry = vi.fn();
		const screen = await render(ComboboxDemo, {
			items: [],
			errorMessage: 'Gagal memuat data',
			onRetry
		});
		const input = screen.getByRole('combobox', { name: 'Supplier' });
		await screen.getByRole('button', { name: 'Tampilkan pilihan' }).click();
		await page.getByRole('button', { name: 'Coba lagi' }).click();
		expect(onRetry).toHaveBeenCalledTimes(2);
		await screen.rerender({
			items: [{ value: 'sup-1', label: 'CV Kopi Nusantara' }],
			errorMessage: undefined
		});
		await expect.element(input).toHaveFocus();
	});

	it('triggers onLoadMore again when items grow on a short page', async () => {
		const onLoadMore = vi.fn();
		const screen = await render(ComboboxDemo, {
			items: [{ value: 'p1', label: 'Page 1 Item' }],
			hasMore: true,
			onLoadMore
		});
		await screen.getByRole('button', { name: 'Tampilkan pilihan' }).click();
		await expect.poll(() => onLoadMore.mock.calls.length).toBe(1);

		await screen.rerender({
			items: [
				{ value: 'p1', label: 'Page 1 Item' },
				{ value: 'p2', label: 'Page 2 Item' }
			],
			hasMore: true
		});
		await expect.poll(() => onLoadMore.mock.calls.length).toBe(2);
	});

	it('preserves keyboard highlight and scroll position when new items are appended', async () => {
		const initialItems = Array.from({ length: 15 }, (_, i) => ({
			value: `item-${i + 1}`,
			label: `Supplier ${i + 1}`
		}));
		const screen = await render(ComboboxDemo, {
			items: initialItems,
			hasMore: true
		});
		await screen.getByRole('combobox', { name: 'Supplier' }).click();
		await userEvent.keyboard('{ArrowDown}');
		await userEvent.keyboard('{ArrowDown}');
		await userEvent.keyboard('{ArrowDown}');

		const listbox = page.getByRole('listbox').element() as HTMLElement;
		const scroller = listbox.querySelector<HTMLElement>('[data-combobox-viewport]') ?? listbox;
		scroller.scrollTop = 120;
		const highlightedBefore = page
			.getByRole('option', { name: 'Supplier 3' })
			.element()
			.getAttribute('data-highlighted');
		expect(highlightedBefore).not.toBeNull();

		await screen.rerender({
			items: [
				...initialItems,
				{ value: 'item-16', label: 'Supplier 16' },
				{ value: 'item-17', label: 'Supplier 17' }
			],
			hasMore: false
		});

		const highlightedAfter = page
			.getByRole('option', { name: 'Supplier 3' })
			.element()
			.getAttribute('data-highlighted');
		expect(highlightedAfter).not.toBeNull();
		expect(scroller.scrollTop).toBe(120);
	});
});
