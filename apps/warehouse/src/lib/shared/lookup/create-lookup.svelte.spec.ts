import { NetworkError, err, ok, type PaginatedResult, type Result } from '@seduhan/web-core';
import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '@seduhan/ui/theme.css';
import CreateLookupDemo from './create-lookup.demo.svelte';
import type { LookupRow } from './LookupInner.demo.svelte';

function makePage(
	items: LookupRow[],
	pageNumber: number,
	totalPages: number,
	perPage = 2
): Result<PaginatedResult<LookupRow>> {
	return ok({
		items,
		meta: {
			page: pageNumber,
			perPage,
			totalData: totalPages * perPage,
			totalPages
		}
	});
}

describe('createLookup', () => {
	it('sends no request before the list is opened', async () => {
		const fetchPage = vi.fn(() => Promise.resolve(makePage([], 1, 1)));
		const screen = await render(CreateLookupDemo, { fetchPage });
		await expect.element(screen.getByRole('combobox', { name: 'Lokasi' })).toBeVisible();
		expect(fetchPage).not.toHaveBeenCalled();
	});

	it('shows the selected label without a request on an edit form', async () => {
		const fetchPage = vi.fn(() => Promise.resolve(makePage([], 1, 1)));
		const screen = await render(CreateLookupDemo, {
			value: 'loc-9',
			selected: { value: 'loc-9', label: 'GDG-09 - Gudang Lama' },
			fetchPage
		});
		await expect
			.element(screen.getByRole('combobox', { name: 'Lokasi' }))
			.toHaveValue('GDG-09 - Gudang Lama');
		expect(fetchPage).not.toHaveBeenCalled();
	});

	it('debounces typing into one request and caps search at 100 characters', async () => {
		const fetchPage = vi.fn(({ search }: { search: string; page: number; perPage: number }) =>
			Promise.resolve(makePage([{ id: 'loc-1', code: 'GDG-01', name: `Match ${search}` }], 1, 1))
		);
		const screen = await render(CreateLookupDemo, { fetchPage, debounceMs: 120 });
		await screen.getByRole('button', { name: 'Tampilkan pilihan' }).click();
		await expect.element(page.getByRole('option', { name: 'GDG-01 - Match ' })).toBeVisible();

		const inputEl = screen.getByRole('combobox', { name: 'Lokasi' }).element() as HTMLInputElement;
		for (const next of ['g', 'gd', 'gdg']) {
			inputEl.value = next;
			inputEl.dispatchEvent(new Event('input', { bubbles: true }));
		}

		await expect.poll(() => fetchPage.mock.calls.length).toBe(2);
		expect(fetchPage).toHaveBeenLastCalledWith({ search: 'gdg', page: 1, perPage: 2 });

		const longQuery = 'a'.repeat(120);
		inputEl.value = longQuery;
		inputEl.dispatchEvent(new Event('input', { bubbles: true }));
		await expect.poll(() => fetchPage.mock.calls.length).toBe(3);
		expect(fetchPage.mock.calls[2]?.[0].search).toHaveLength(100);
	});

	it('appends page 2 when scrolled to the end and deduplicates by value', async () => {
		const page1Rows = Array.from({ length: 12 }, (_, i) => ({
			id: `loc-${i + 1}`,
			code: `GDG-${i + 1}`,
			name: `Gudang ${i + 1}`
		}));
		const page2Rows = [
			{ id: 'loc-12', code: 'GDG-12', name: 'Gudang 12' }, // duplicate from page 1
			{ id: 'loc-13', code: 'GDG-13', name: 'Gudang 13' }
		];
		const fetchPage = vi.fn(({ page: p }: { search: string; page: number; perPage: number }) =>
			Promise.resolve(p === 1 ? makePage(page1Rows, 1, 2, 12) : makePage(page2Rows, 2, 2, 12))
		);

		const screen = await render(CreateLookupDemo, { fetchPage, perPage: 12 });
		await screen.getByRole('button', { name: 'Tampilkan pilihan' }).click();
		await expect.element(page.getByRole('option', { name: 'GDG-1 - Gudang 1' })).toBeVisible();

		const listbox = page.getByRole('listbox').element() as HTMLElement;
		const scroller = listbox.querySelector<HTMLElement>('[data-combobox-viewport]') ?? listbox;
		await expect.poll(() => scroller.scrollHeight > scroller.clientHeight).toBe(true);
		scroller.scrollTop = scroller.scrollHeight;

		await expect.element(page.getByRole('option', { name: 'GDG-13 - Gudang 13' })).toBeVisible();
		expect(fetchPage).toHaveBeenCalledTimes(2);
		expect(page.getByRole('option').elements()).toHaveLength(13);
	});

	it('keeps page 1 when page 2 fails and retries only page 2', async () => {
		let failPage2 = true;
		const page1Rows = Array.from({ length: 12 }, (_, i) => ({
			id: `loc-${i + 1}`,
			code: `GDG-${i + 1}`,
			name: `Gudang ${i + 1}`
		}));
		const fetchPage = vi.fn(({ page: p }: { search: string; page: number; perPage: number }) => {
			if (p === 1) return Promise.resolve(makePage(page1Rows, 1, 2, 12));
			if (failPage2) {
				return Promise.resolve(
					err(new NetworkError({ code: 'NETWORK_ERROR', message: 'Koneksi terputus' }))
				);
			}
			return Promise.resolve(
				makePage([{ id: 'loc-13', code: 'GDG-13', name: 'Gudang 13' }], 2, 2, 12)
			);
		});

		const screen = await render(CreateLookupDemo, { fetchPage, perPage: 12 });
		await screen.getByRole('button', { name: 'Tampilkan pilihan' }).click();
		await expect.element(page.getByRole('option', { name: 'GDG-1 - Gudang 1' })).toBeVisible();

		const listbox = page.getByRole('listbox').element() as HTMLElement;
		const scroller = listbox.querySelector<HTMLElement>('[data-combobox-viewport]') ?? listbox;
		await expect.poll(() => scroller.scrollHeight > scroller.clientHeight).toBe(true);
		scroller.scrollTop = scroller.scrollHeight;

		await expect.poll(() => fetchPage.mock.calls.length).toBe(2);
		await expect.element(page.getByRole('listbox').getByText('Koneksi terputus')).toBeVisible();
		await expect.element(page.getByRole('option', { name: 'GDG-1 - Gudang 1' })).toBeVisible();
		expect(fetchPage).toHaveBeenCalledTimes(2);

		failPage2 = false;
		await page.getByRole('button', { name: 'Coba lagi' }).click();

		await expect.element(page.getByRole('option', { name: 'GDG-13 - Gudang 13' })).toBeVisible();
		expect(fetchPage).toHaveBeenCalledTimes(3);
		expect(fetchPage).toHaveBeenLastCalledWith({ search: '', page: 2, perPage: 12 });
	});

	it('keeps the query key search when refetching multiple pages and search changes mid-flight', async () => {
		let resolvePage1Refetch: ((v: Result<PaginatedResult<LookupRow>>) => void) | undefined;
		let callCount = 0;
		const calls: Array<{ search: string; page: number }> = [];

		const fetchPage = vi.fn(
			({ search, page: p }: { search: string; page: number; perPage: number }) => {
				callCount++;
				calls.push({ search, page: p });
				if (callCount <= 2) {
					return Promise.resolve(
						makePage(
							Array.from({ length: 12 }, (_, i) => ({
								id: `loc-${p}-${i}`,
								code: `GDG-${p}-${i}`,
								name: `Gudang ${p}-${i}`
							})),
							p,
							2,
							12
						)
					);
				}
				if (callCount === 3) {
					return new Promise<Result<PaginatedResult<LookupRow>>>((resolve) => {
						resolvePage1Refetch = resolve;
					});
				}
				return Promise.resolve(
					makePage([{ id: `loc-${search}-${p}`, code: search, name: `Match ${search}` }], p, 2, 12)
				);
			}
		);

		const screen = await render(CreateLookupDemo, { fetchPage, perPage: 12, debounceMs: 30 });
		await screen.getByRole('button', { name: 'Tampilkan pilihan' }).click();
		await expect.element(page.getByRole('option', { name: 'GDG-1-0 - Gudang 1-0' })).toBeVisible();

		const listbox = page.getByRole('listbox').element() as HTMLElement;
		const scroller = listbox.querySelector<HTMLElement>('[data-combobox-viewport]') ?? listbox;
		scroller.scrollTop = scroller.scrollHeight;
		await expect.element(page.getByRole('option', { name: 'GDG-2-0 - Gudang 2-0' })).toBeVisible();

		// Trigger a background refetch of the 2-page query
		await screen.getByRole('button', { name: 'Invalidate' }).click();
		await expect.poll(() => callCount).toBe(3);

		// While page 1 of '' refetch is in flight, type 'gdg'
		const input = screen.getByRole('combobox', { name: 'Lokasi' });
		await input.fill('gdg');
		await new Promise((r) => setTimeout(r, 60));

		// Resolve the in-flight page 1 refetch of '' — page 2 refetch must still use search: ''
		resolvePage1Refetch?.(
			makePage([{ id: 'loc-1-0', code: 'GDG-1-0', name: 'Gudang 1-0' }], 1, 2, 12)
		);
		await expect
			.poll(() => calls.some((c, idx) => idx > 2 && c.search === '' && c.page === 2))
			.toBe(true);
	});
});
