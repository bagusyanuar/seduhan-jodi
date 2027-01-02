import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import TaxStatusCard from './TaxStatusCard.svelte';

describe('TaxStatusCard', () => {
	it('renders disabled PKP switch with locked explanation and empty date dash', async () => {
		const screen = await render(TaxStatusCard, {
			tax: { isPkp: false, pkpSince: null, locked: true }
		});

		await expect.element(screen.getByText('Bukan PKP')).toBeVisible();
		await expect.element(screen.getByText('-')).toBeVisible();
		await expect
			.element(screen.getByRole('switch', { name: 'Pengusaha Kena Pajak' }))
			.toBeDisabled();
		await expect
			.element(screen.getByText('Status PKP bisa diubah setelah fitur pajak tersedia.'))
			.toBeVisible();
	});

	it('renders unlocked explanation when locked is false', async () => {
		const screen = await render(TaxStatusCard, {
			tax: { isPkp: true, pkpSince: '2026-01-15', locked: false }
		});

		await expect.element(screen.getByText('PKP', { exact: true })).toBeVisible();
		await expect
			.element(screen.getByRole('switch', { name: 'Pengusaha Kena Pajak' }))
			.toBeDisabled();
		await expect
			.element(screen.getByText('Form perubahan status PKP belum tersedia.'))
			.toBeVisible();
	});
});
