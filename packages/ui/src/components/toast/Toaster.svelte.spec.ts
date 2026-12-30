import { afterEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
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
});
