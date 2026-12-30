import { afterEach, describe, expect, it } from 'vitest';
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
		await render(ToasterDemo);
		toast.success('Barang tersimpan');
		await page.getByRole('button', { name: 'Tutup' }).click();
		await expect.element(page.getByText('Barang tersimpan')).not.toBeInTheDocument();
	});

	it('names the region "Notifikasi"', async () => {
		await render(ToasterDemo);
		await expect.element(page.getByRole('region', { name: 'Notifikasi' })).toBeInTheDocument();
	});
});
