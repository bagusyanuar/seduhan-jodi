import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import '../../theme.css';
import DataTableViewDemo from './DataTableView.demo.svelte';

describe('DataTableView', () => {
	it('shows error title, message, and "Coba lagi" without table when errorMessage is set', async () => {
		const screen = await render(DataTableViewDemo, {
			errorMessage: 'Koneksi ke server terputus.',
			onRetry: vi.fn()
		});

		await expect.element(screen.getByText('Gagal memuat data')).toBeVisible();
		await expect.element(screen.getByText('Koneksi ke server terputus.')).toBeVisible();
		await expect.element(screen.getByRole('button', { name: 'Coba lagi' })).toBeVisible();
		expect(screen.getByRole('table').elements()).toHaveLength(0);
		expect(screen.getByRole('navigation').elements()).toHaveLength(0);
	});

	it('calls onRetry when clicking the retry button', async () => {
		const onRetry = vi.fn();
		const screen = await render(DataTableViewDemo, {
			errorMessage: 'Gagal mengambil data.',
			onRetry
		});

		await screen.getByRole('button', { name: 'Coba lagi' }).click();
		expect(onRetry).toHaveBeenCalledTimes(1);
	});

	it('prioritizes error over loading and empty states', async () => {
		const screen = await render(DataTableViewDemo, {
			errorMessage: 'Terjadi kesalahan server.',
			isLoading: true,
			isEmpty: true
		});

		await expect.element(screen.getByText('Gagal memuat data')).toBeVisible();
		await expect.element(screen.getByText('Terjadi kesalahan server.')).toBeVisible();
		expect(document.querySelector('[aria-busy="true"]')).toBeNull();
		expect(screen.getByText('Belum ada data').elements()).toHaveLength(0);
	});

	it('shows 6 skeleton rows with aria-busy while loading', async () => {
		const screen = await render(DataTableViewDemo, {
			isLoading: true,
			isEmpty: true
		});

		const busyRegion = document.querySelector('[aria-busy="true"]');
		expect(busyRegion).not.toBeNull();
		expect(busyRegion?.getAttribute('aria-label')).toBe('Memuat data');
		expect(busyRegion?.children).toHaveLength(6);
		expect(screen.getByRole('table').elements()).toHaveLength(0);
		expect(screen.getByRole('navigation').elements()).toHaveLength(0);
	});

	it('renders the empty snippet without table or pagination when empty', async () => {
		const screen = await render(DataTableViewDemo, {
			totalRows: 0,
			isEmpty: true,
			emptyTitle: 'Belum ada barang',
			emptyDescription: 'Tambahkan barang pertama.'
		});

		await expect.element(screen.getByText('Belum ada barang')).toBeVisible();
		await expect.element(screen.getByText('Tambahkan barang pertama.')).toBeVisible();
		expect(screen.getByRole('table').elements()).toHaveLength(0);
		expect(screen.getByRole('navigation').elements()).toHaveLength(0);
	});

	it('renders table, page size, and pagination when populated', async () => {
		const screen = await render(DataTableViewDemo, {
			totalRows: 23
		});

		await expect.element(screen.getByRole('table')).toBeVisible();
		await expect.element(screen.getByRole('combobox', { name: 'Baris per halaman' })).toBeVisible();
		await expect
			.element(screen.getByRole('navigation', { name: 'Navigasi halaman' }))
			.toBeVisible();
		await expect.element(screen.getByText('Halaman 1 dari 3')).toBeVisible();
	});

	it('renders error state even when errorMessage is an empty string', async () => {
		const screen = await render(DataTableViewDemo, {
			errorMessage: '',
			onRetry: vi.fn()
		});

		await expect.element(screen.getByText('Gagal memuat data')).toBeVisible();
		await expect.element(screen.getByRole('button', { name: 'Coba lagi' })).toBeVisible();
		expect(screen.getByRole('table').elements()).toHaveLength(0);
	});

	it('shows loading state on the retry button while retrying a failed load', async () => {
		const screen = await render(DataTableViewDemo, {
			errorMessage: 'Gagal memuat.',
			isFetching: true,
			onRetry: vi.fn()
		});

		const retryButton = screen.getByRole('button', { name: 'Coba lagi' });
		await expect.element(retryButton).toHaveAttribute('aria-busy', 'true');
		await expect.element(retryButton).toBeDisabled();
	});

	it('forwards isFetching to DataTable', async () => {
		const screen = await render(DataTableViewDemo, {
			totalRows: 15,
			isFetching: true
		});

		await expect.element(screen.getByRole('table')).toHaveAttribute('aria-busy', 'true');
	});

	it('uses custom errorTitle, retry, and loading labels when provided', async () => {
		const customLabels = {
			errorTitle: 'Gagal mengambil pengguna',
			retry: 'Muat ulang',
			loading: 'Memuat pengguna'
		};

		const errorScreen = await render(DataTableViewDemo, {
			errorMessage: 'Timeout',
			onRetry: vi.fn(),
			labels: customLabels
		});

		await expect.element(errorScreen.getByText('Gagal mengambil pengguna')).toBeVisible();
		await expect.element(errorScreen.getByRole('button', { name: 'Muat ulang' })).toBeVisible();

		await errorScreen.unmount();

		await render(DataTableViewDemo, {
			isLoading: true,
			labels: customLabels
		});

		const busyRegion = document.querySelector('[aria-busy="true"]');
		expect(busyRegion?.getAttribute('aria-label')).toBe('Memuat pengguna');
	});
});
