import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import TableDemo from './Table.demo.svelte';

describe('Table primitives', () => {
	it('renders column heads with scope="col"', async () => {
		const screen = await render(TableDemo);
		await expect
			.element(screen.getByRole('columnheader', { name: 'Kode' }))
			.toHaveAttribute('scope', 'col');
	});

	it('right-aligns numeric heads and cells with tabular-nums', async () => {
		const screen = await render(TableDemo);
		await expect
			.element(screen.getByRole('columnheader', { name: 'Stok' }))
			.toHaveClass('text-right', 'tabular-nums');
		await expect
			.element(screen.getByRole('cell', { name: '1.250' }))
			.toHaveClass('text-right', 'tabular-nums');
		await expect.element(screen.getByRole('cell', { name: 'Gula pasir' })).toHaveClass('text-left');
	});

	it('passes attributes to the table element', async () => {
		const screen = await render(TableDemo);
		await expect.element(screen.getByRole('table', { name: 'Stok gudang' })).toBeInTheDocument();
	});

	it('makes the header sticky when asked', async () => {
		const screen = await render(TableDemo, { stickyHeader: true });
		const thead = screen.getByRole('table').element().querySelector('thead');
		expect(thead?.classList.contains('sticky')).toBe(true);
	});
});
