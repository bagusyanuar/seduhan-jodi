import { afterEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../theme.css';
import { toast } from './toast.svelte';
import ToasterDemo from './Toaster.demo.svelte';

describe('Toaster', () => {
	afterEach(() => toast.clear());

	it('renders toast.error as role="alert"', async () => {
		await render(ToasterDemo);
		toast.error('Barang gagal disimpan');
		await expect.element(page.getByRole('alert')).toHaveTextContent('Barang gagal disimpan');
	});

	it('renders toast.success and toast.info as role="status"', async () => {
		await render(ToasterDemo);
		toast.success('Barang tersimpan');
		toast.info('Data sedang disinkronkan');
		await expect
			.element(page.getByRole('status').filter({ hasText: 'Barang tersimpan' }))
			.toBeVisible();
		await expect
			.element(page.getByRole('status').filter({ hasText: 'Data sedang disinkronkan' }))
			.toBeVisible();
	});

	it('removes a toast from its close button', async () => {
		// Fake timers: on a slow run the toast would leave on its own before the click.
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] });
		try {
			await render(ToasterDemo);
			toast.success('Barang tersimpan');
			await page.getByRole('button', { name: 'Tutup' }).click();
			await expect.element(page.getByText('Barang tersimpan')).not.toBeInTheDocument();
		} finally {
			vi.useRealTimers();
		}
	});

	it('names the region "Notifikasi"', async () => {
		await render(ToasterDemo);
		await expect.element(page.getByRole('region', { name: 'Notifikasi' })).toBeInTheDocument();
	});

	it('announces through a live region that exists before any toast', async () => {
		await render(ToasterDemo);
		await expect
			.element(page.getByRole('region', { name: 'Notifikasi' }))
			.toHaveAttribute('aria-live', 'polite');
	});

	it('keeps a toast while the pointer is over it', async () => {
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] });
		try {
			await render(ToasterDemo);
			toast.success('Barang tersimpan');
			const item = page.getByRole('status').filter({ hasText: 'Barang tersimpan' });
			await expect.element(item).toBeVisible();
			page
				.getByRole('region', { name: 'Notifikasi' })
				.element()
				.dispatchEvent(new PointerEvent('pointerenter'));
			vi.advanceTimersByTime(10_000);
			await expect.element(item).toBeVisible();
			page
				.getByRole('region', { name: 'Notifikasi' })
				.element()
				.dispatchEvent(new PointerEvent('pointerleave'));
			vi.advanceTimersByTime(5000);
			await expect.element(item).not.toBeInTheDocument();
		} finally {
			vi.useRealTimers();
		}
	});

	it('resumes when a focused toast is removed, even without a focusout event', async () => {
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] });
		try {
			await render(ToasterDemo);
			const region = page.getByRole('region', { name: 'Notifikasi' }).element();
			toast.success('Barang tersimpan');
			toast.info('Data sedang disinkronkan');
			const first = page.getByRole('status').filter({ hasText: 'Barang tersimpan' });
			await expect.element(first).toBeVisible();
			const close = first.getByRole('button', { name: 'Tutup' }).element() as HTMLElement;
			// Firefox fires no focusout when the focused button is removed: swallow it here.
			region.addEventListener('focusout', (event) => event.stopImmediatePropagation(), {
				capture: true
			});
			close.focus();
			close.click();
			await expect.element(first).not.toBeInTheDocument();
			vi.advanceTimersByTime(5000);
			await expect.element(page.getByText('Data sedang disinkronkan')).not.toBeInTheDocument();
		} finally {
			vi.useRealTimers();
		}
	});

	it('renders toast.warning as role="alert"', async () => {
		await render(ToasterDemo);
		toast.warning('Stok menipis');
		await expect.element(page.getByRole('alert')).toHaveTextContent('Stok menipis');
	});

	it('renders description under a medium-weight title', async () => {
		await render(ToasterDemo);
		toast.success('Stok diperbarui', { description: 'Gudang utama kini mencatat 24 dus.' });
		const title = page.getByText('Stok diperbarui');
		const description = page.getByText('Gudang utama kini mencatat 24 dus.');
		await expect.element(title).toHaveClass('font-medium');
		await expect.element(description).toHaveClass('text-ink-muted');
	});

	it('runs the action once when clicked and closes the toast', async () => {
		await render(ToasterDemo);
		const onClick = vi.fn();
		toast.info('Item dihapus', { action: { label: 'Urungkan', onClick } });
		await page.getByRole('button', { name: 'Urungkan' }).click();
		expect(onClick).toHaveBeenCalledTimes(1);
		await expect.element(page.getByText('Item dihapus')).not.toBeInTheDocument();
	});

	it.each([
		['top-left', ['top-0', 'left-0', 'flex-col-reverse']],
		['top-center', ['top-0', 'left-1/2', '-translate-x-1/2', 'flex-col-reverse']],
		['top-right', ['top-0', 'right-0', 'flex-col-reverse']],
		['bottom-left', ['bottom-0', 'left-0', 'flex-col']],
		['bottom-center', ['bottom-0', 'left-1/2', '-translate-x-1/2', 'flex-col']],
		['bottom-right', ['bottom-0', 'right-0', 'flex-col']]
	] as const)('positions the region at %s', async (position, expectedClasses) => {
		await render(ToasterDemo, { position });
		const region = page.getByRole('region', { name: 'Notifikasi' });
		for (const cls of expectedClasses) {
			await expect.element(region).toHaveClass(cls);
		}
	});

	it('respects the max prop without an effect loop', async () => {
		await render(ToasterDemo, { max: 2 });
		toast.info('Satu');
		toast.info('Dua');
		toast.info('Tiga');
		await expect.element(page.getByText('Satu')).not.toBeInTheDocument();
		await expect.element(page.getByText('Dua')).toBeVisible();
		await expect.element(page.getByText('Tiga')).toBeVisible();
	});

	it('leaves padding around toast cards so box-shadow is not clipped by overflow-y-auto', async () => {
		await render(ToasterDemo);
		toast.success('Barang tersimpan');
		const status = page.getByRole('status');
		await expect.element(status).toBeVisible();
		const region = page.getByRole('region', { name: 'Notifikasi' }).element();
		const card = status.element();
		const style = getComputedStyle(region);
		expect(parseFloat(style.paddingLeft)).toBeGreaterThanOrEqual(12);
		expect(parseFloat(style.paddingBottom)).toBeGreaterThanOrEqual(12);
		const regionRect = region.getBoundingClientRect();
		const cardRect = card.getBoundingClientRect();
		expect(cardRect.left - regionRect.left).toBeGreaterThanOrEqual(12);
		expect(regionRect.right - cardRect.right).toBeGreaterThanOrEqual(12);
	});

	it.each(['bottom-right', 'top-center'] as const)(
		'scrolls the newest toast into view when persistent toasts overflow at %s',
		async (position) => {
			await render(ToasterDemo, { position });
			for (let i = 1; i <= 15; i++) {
				toast.info(`Toast ${i}`, {
					description: 'Keterangan tambahan agar tinggi daftar melebihi tinggi viewport.',
					persistent: true
				});
			}
			const newest = page.getByText('Toast 15', { exact: true });
			await expect.element(newest).toBeVisible();
			const region = page.getByRole('region', { name: 'Notifikasi' }).element();
			const regionRect = region.getBoundingClientRect();
			const newestRect = newest.element().getBoundingClientRect();
			expect(newestRect.top).toBeGreaterThanOrEqual(regionRect.top - 1);
			expect(newestRect.bottom).toBeLessThanOrEqual(regionRect.bottom + 1);
		}
	);
});
