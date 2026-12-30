import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../theme.css';
import DataTableDemo from './DataTable.demo.svelte';

type Screen = Awaited<ReturnType<typeof render>>;

const pageButton = (screen: Screen, n: number) =>
	screen.getByRole('button', { name: `Halaman ${n}`, exact: true });

/** First data row's first cell, to see which page is on screen. */
const firstCode = (screen: Screen) => screen.getByRole('row').nth(1).getByRole('cell').first();

describe('DataTable', () => {
	it('stays on page 2 after the data updates (auto-reset stays off)', async () => {
		const screen = await render(DataTableDemo);
		await pageButton(screen, 2).click();
		await expect.element(firstCode(screen)).toHaveTextContent('BRG-011');

		// A new array with the same rows, as a refetch returns.
		await screen.getByRole('button', { name: 'Perbarui data' }).click();

		await expect.element(screen.getByTestId('state')).toMatchTextContent(/halaman 1,/);
		await expect.element(pageButton(screen, 2)).toHaveAttribute('aria-current', 'page');
		await expect.element(firstCode(screen)).toHaveTextContent('BRG-011');
	});

	it('stays on page 2 after the data updates with server pagination', async () => {
		const screen = await render(DataTableDemo, { manual: true, totalRows: 45 });
		await pageButton(screen, 2).click();
		await screen.getByRole('button', { name: 'Perbarui data' }).click();
		await expect.element(screen.getByTestId('state')).toMatchTextContent(/halaman 1,/);
		await expect.element(firstCode(screen)).toHaveTextContent('BRG-011');
		await expect.element(screen.getByText('Halaman 2 dari 5')).toBeInTheDocument();
	});

	it('moves to the last page that still exists when the data shrinks', async () => {
		const screen = await render(DataTableDemo);
		await pageButton(screen, 3).click();
		await expect.element(screen.getByTestId('state')).toMatchTextContent(/halaman 2,/);

		await screen.getByRole('button', { name: 'Kurangi data' }).click();

		await expect.element(screen.getByTestId('state')).toMatchTextContent(/halaman 0,/);
		await expect.element(screen.getByText('Halaman 1 dari 1')).toBeInTheDocument();
		await expect.element(firstCode(screen)).toHaveTextContent('BRG-001');
	});

	it('shows the empty label across all columns when there are no rows', async () => {
		const screen = await render(DataTableDemo, { totalRows: 0 });
		const cell = screen.getByRole('cell', { name: 'Tidak ada data' });
		await expect.element(cell).toHaveAttribute('colspan', '4');
	});

	it('takes the empty label from labels', async () => {
		const screen = await render(DataTableDemo, { totalRows: 0, emptyLabel: 'Belum ada barang' });
		await expect
			.element(screen.getByRole('cell', { name: 'Belum ada barang' }))
			.toBeInTheDocument();
	});

	it('dims the table and sets aria-busy while refetching', async () => {
		const screen = await render(DataTableDemo, { isFetching: true });
		const table = screen.getByRole('table');
		await expect.element(table).toHaveAttribute('aria-busy', 'true');
		expect(table.element().querySelector('tbody')?.classList.contains('opacity-60')).toBe(true);
	});

	it('is not busy when idle', async () => {
		const screen = await render(DataTableDemo);
		await expect.element(screen.getByRole('table')).not.toHaveAttribute('aria-busy');
	});

	it('toggles aria-sort from the header and sorts through the caller updater', async () => {
		const screen = await render(DataTableDemo);
		const head = screen.getByRole('columnheader', { name: 'Nama' });
		await expect.element(head).toHaveAttribute('aria-sort', 'none');

		await head.getByRole('button').click();
		await expect.element(head).toHaveAttribute('aria-sort', 'ascending');
		await expect.element(screen.getByTestId('state')).toMatchTextContent(/urutan name:asc/);

		await head.getByRole('button').click();
		await expect.element(head).toHaveAttribute('aria-sort', 'descending');
		await expect.element(screen.getByTestId('state')).toMatchTextContent(/urutan name:desc/);
	});

	it('has no aria-sort or sort button on a column that cannot sort', async () => {
		const screen = await render(DataTableDemo);
		const head = screen.getByRole('columnheader', { name: 'Kategori' });
		await expect.element(head).not.toHaveAttribute('aria-sort');
		expect(head.getByRole('button').elements()).toHaveLength(0);
	});

	it('right-aligns numeric heads and cells with tabular-nums', async () => {
		const screen = await render(DataTableDemo);
		const head = screen.getByRole('columnheader', { name: 'Stok' });
		await expect.element(head).toHaveClass('text-right', 'tabular-nums');
		const stockCell = screen.getByRole('row').nth(1).getByRole('cell').nth(3);
		await expect.element(stockCell).toHaveClass('text-right', 'tabular-nums');
		await expect
			.element(screen.getByRole('row').nth(1).getByRole('cell').first())
			.toHaveClass('text-left');
	});
});

describe('DataTablePagination', () => {
	it('marks the current page and disables previous on the first page', async () => {
		const screen = await render(DataTableDemo, { totalRows: 230 });
		await expect.element(pageButton(screen, 1)).toHaveAttribute('aria-current', 'page');
		await expect.element(screen.getByRole('button', { name: 'Halaman sebelumnya' })).toBeDisabled();
		await expect.element(screen.getByText('Halaman 1 dari 23')).toBeInTheDocument();
	});

	it('moves with next and previous', async () => {
		const screen = await render(DataTableDemo, { totalRows: 230 });
		await screen.getByRole('button', { name: 'Halaman berikutnya' }).click();
		await expect.element(pageButton(screen, 2)).toHaveAttribute('aria-current', 'page');
		await screen.getByRole('button', { name: 'Halaman sebelumnya' }).click();
		await expect.element(pageButton(screen, 1)).toHaveAttribute('aria-current', 'page');
	});

	it('disables next on the last page', async () => {
		const screen = await render(DataTableDemo, { totalRows: 230 });
		await pageButton(screen, 23).click();
		await expect.element(screen.getByRole('button', { name: 'Halaman berikutnya' })).toBeDisabled();
	});

	it('shows only the current page while a manual table has no row count', async () => {
		const screen = await render(DataTableDemo, {
			manual: true,
			unknownRowCount: true,
			totalRows: 45,
			initialPageIndex: 2
		});
		await expect.element(screen.getByRole('navigation')).toMatchTextContent(/^Halaman 3$/);
		await expect.element(screen.getByTestId('state')).toMatchTextContent(/halaman 2,/);
		expect(screen.getByRole('button', { name: /^Halaman \d+$/ }).elements()).toHaveLength(0);
	});
});

describe('DataTablePageSize', () => {
	it('changes the page size and goes back to page 1 through the caller updater', async () => {
		const screen = await render(DataTableDemo, { totalRows: 45 });
		await pageButton(screen, 2).click();
		await screen.getByRole('combobox', { name: 'Baris per halaman' }).click();
		await page.getByRole('option', { name: '20', exact: true }).click();

		await expect.element(screen.getByTestId('state')).toMatchTextContent(/halaman 0, ukuran 20/);
		await expect.element(screen.getByText('Halaman 1 dari 3')).toBeInTheDocument();
	});

	it('keeps no page size of its own when the caller ignores the update', async () => {
		const screen = await render(DataTableDemo, { totalRows: 45, frozenPagination: true });
		await screen.getByRole('combobox', { name: 'Baris per halaman' }).click();
		await page.getByRole('option', { name: '20', exact: true }).click();

		await expect.element(screen.getByTestId('state')).toMatchTextContent(/halaman 0, ukuran 10/);
		await expect
			.element(screen.getByRole('combobox', { name: 'Baris per halaman' }))
			.toHaveTextContent('10');
	});
});
