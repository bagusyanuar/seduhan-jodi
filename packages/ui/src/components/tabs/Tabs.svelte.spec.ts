import { describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../theme.css';
import TabsDemo from './Tabs.demo.svelte';
import type { TabsItem } from './tabs.types';

const MANY_ITEMS: TabsItem[] = [
	{ value: 'ringkasan', label: 'Ringkasan Dokumen' },
	{ value: 'penerimaan', label: 'Penerimaan Barang', count: 4 },
	{ value: 'faktur', label: 'Faktur Pembelian' },
	{ value: 'retur', label: 'Retur Pemasok' },
	{ value: 'pembayaran', label: 'Pembayaran' },
	{ value: 'pengiriman', label: 'Pengiriman' },
	{ value: 'lampiran', label: 'Lampiran', count: 2 },
	{ value: 'riwayat', label: 'Riwayat Aktivitas' }
];

describe('Tabs', () => {
	it('mounts only the active panel and links aria-labelledby to its tab', async () => {
		await render(TabsDemo);
		const panels = page.getByRole('tabpanel').all();
		expect(panels).toHaveLength(1);

		const activeTab = page.getByRole('tab', { name: 'Ringkasan' }).element();
		const panel = panels[0]?.element();
		expect(panel?.getAttribute('aria-labelledby')).toBe(activeTab.id);
		await expect
			.element(page.getByTestId('tab-panel-content'))
			.toHaveTextContent('Konten untuk tab: ringkasan');
	});

	it('selects the next tab on ArrowRight and skips disabled tabs', async () => {
		await render(TabsDemo);
		const firstTab = page.getByRole('tab', { name: 'Ringkasan' });
		await firstTab.click();

		await userEvent.keyboard('{ArrowRight}');
		await expect
			.element(page.getByTestId('tab-panel-content'))
			.toHaveTextContent('Konten untuk tab: penerimaan');
		expect(page.getByRole('tabpanel').all()).toHaveLength(1);

		// Next tab is "Arsip" (disabled), so ArrowRight must skip to "Riwayat".
		await userEvent.keyboard('{ArrowRight}');
		await expect
			.element(page.getByTestId('tab-panel-content'))
			.toHaveTextContent('Konten untuk tab: riwayat');
		const riwayatTab = page.getByRole('tab', { name: /Riwayat/ }).element();
		expect(page.getByRole('tabpanel').element().getAttribute('aria-labelledby')).toBe(
			riwayatTab.id
		);
	});

	it('renders a visible focus ring class on the tabpanel', async () => {
		await render(TabsDemo);
		const panel = page.getByRole('tabpanel');
		await expect.element(panel).toHaveClass('focus-visible:ring-2');
	});

	it('falls back to the first enabled tab when value is not in items', async () => {
		await render(TabsDemo, { value: 'tidak-ada' });
		const firstTab = page.getByRole('tab', { name: 'Ringkasan' });
		await expect.element(firstTab).toHaveAttribute('tabindex', '0');
		await expect
			.element(page.getByTestId('tab-panel-content'))
			.toHaveTextContent('Konten untuk tab: ringkasan');
	});

	it('keeps bits-ui in sync when onValueChange reverts value', async () => {
		await render(TabsDemo, { rejectChange: true });
		const firstTab = page.getByRole('tab', { name: 'Ringkasan' });
		const secondTab = page.getByRole('tab', { name: /Penerimaan/ });

		await secondTab.click();
		await expect.element(firstTab).toHaveAttribute('aria-selected', 'true');
		await expect.element(secondTab).toHaveAttribute('aria-selected', 'false');
		await expect
			.element(page.getByTestId('tab-panel-content'))
			.toHaveTextContent('Konten untuk tab: ringkasan');
	});

	it('scrolls only the tab list horizontally when tabs overflow a 320px container', async () => {
		await render(TabsDemo, { items: MANY_ITEMS, class: 'w-80' });
		const list = page.getByRole('tablist').element() as HTMLElement;
		const container = list.parentElement as HTMLElement;

		expect(list.scrollWidth).toBeGreaterThan(list.clientWidth);
		expect(container.scrollWidth).toBeLessThanOrEqual(container.clientWidth);
	});

	it('scrolls the active tab into view on first render when it is outside the visible area', async () => {
		await render(TabsDemo, { items: MANY_ITEMS, value: 'riwayat', class: 'w-80' });
		const list = page.getByRole('tablist').element() as HTMLElement;
		const lastTab = page.getByRole('tab', { name: 'Riwayat Aktivitas' }).element() as HTMLElement;

		const listRect = list.getBoundingClientRect();
		const tabRect = lastTab.getBoundingClientRect();
		expect(tabRect.left).toBeGreaterThanOrEqual(listRect.left - 1);
		expect(tabRect.right).toBeLessThanOrEqual(listRect.right + 1);
	});

	it('scrolls a hidden tab into view when moving with arrow keys', async () => {
		await render(TabsDemo, { items: MANY_ITEMS, value: 'riwayat', class: 'w-80' });
		const list = page.getByRole('tablist').element() as HTMLElement;
		const lastTab = page.getByRole('tab', { name: 'Riwayat Aktivitas' });
		await lastTab.click();

		// ArrowRight from the last tab wraps to the first tab, which is scrolled off-screen to the left.
		await userEvent.keyboard('{ArrowRight}');
		const firstTab = page.getByRole('tab', { name: 'Ringkasan Dokumen' }).element() as HTMLElement;
		const listRect = list.getBoundingClientRect();
		const tabRect = firstTab.getBoundingClientRect();
		expect(tabRect.left).toBeGreaterThanOrEqual(listRect.left - 1);
		expect(tabRect.right).toBeLessThanOrEqual(listRect.right + 1);
		await expect
			.element(page.getByRole('tab', { name: 'Ringkasan Dokumen' }))
			.toHaveClass('focus-visible:ring-inset');
	});

	it('does not add a vertical scrollbar when tabs fit', async () => {
		await render(TabsDemo);
		const list = page.getByRole('tablist').element() as HTMLElement;
		expect(list.scrollHeight).toBe(list.clientHeight);
	});

	it('scrolls the tab list without widening a 320px flex or grid parent', async () => {
		const screen = await render(TabsDemo, { items: MANY_ITEMS });
		const host = screen.container;
		host.className = 'flex w-80';

		const list = page.getByRole('tablist').element() as HTMLElement;
		expect(list.scrollWidth).toBeGreaterThan(list.clientWidth);
		expect(host.scrollWidth).toBeLessThanOrEqual(host.clientWidth);

		host.className = 'grid w-80 grid-cols-1';
		expect(list.scrollWidth).toBeGreaterThan(list.clientWidth);
		expect(host.scrollWidth).toBeLessThanOrEqual(host.clientWidth);
	});

	it('scrolls the active tab into view when value changes from outside', async () => {
		const screen = await render(TabsDemo, {
			items: MANY_ITEMS,
			value: 'ringkasan',
			class: 'w-80'
		});
		const list = page.getByRole('tablist').element() as HTMLElement;
		expect(list.scrollLeft).toBe(0);

		await screen.rerender({ items: MANY_ITEMS, value: 'riwayat', class: 'w-80' });
		const lastTab = page.getByRole('tab', { name: 'Riwayat Aktivitas' }).element() as HTMLElement;
		const listRect = list.getBoundingClientRect();
		const tabRect = lastTab.getBoundingClientRect();
		expect(tabRect.left).toBeGreaterThanOrEqual(listRect.left - 1);
		expect(tabRect.right).toBeLessThanOrEqual(listRect.right + 1);
	});
});
