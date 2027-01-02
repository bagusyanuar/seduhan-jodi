import { ForbiddenError, ok, ServerError, err } from '@seduhan/web-core';
import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { CompanyUseCases } from '$features/company/application/company.use-cases';
import type { Company, Warehouse } from '$features/company/domain/company.entity';
import CompanySettingsPageDemo from './CompanySettingsPage.demo.svelte';

function makeCompany(): Company {
	return {
		id: '0195a1b2-0000-7000-8000-000000000002',
		name: 'PT Yuli Distribusi',
		legalName: null,
		address: null,
		city: null,
		postalCode: null,
		phone: null,
		email: null,
		npwp: null,
		tax: { isPkp: false, pkpSince: null, locked: true },
		timezone: 'Asia/Jakarta',
		currency: 'IDR',
		version: 1
	};
}

function makeWarehouse(): Warehouse {
	return {
		id: '0195a1b2-0000-7000-8000-000000000010',
		code: 'GDG',
		name: 'Gudang Utama',
		address: null,
		city: null,
		postalCode: null,
		phone: null,
		version: 1
	};
}

function makeUseCases(overrides: Partial<CompanyUseCases> = {}): CompanyUseCases {
	return {
		get: vi.fn(() => Promise.resolve(ok(makeCompany()))),
		update: vi.fn(() => Promise.resolve(ok(makeCompany()))),
		getWarehouse: vi.fn(() => Promise.resolve(ok(makeWarehouse()))),
		updateWarehouse: vi.fn(() => Promise.resolve(ok(makeWarehouse()))),
		...overrides
	};
}

describe('CompanySettingsPage', () => {
	it('renders ForbiddenState and hides all four cards when get returns FORBIDDEN', async () => {
		const useCases = makeUseCases({
			get: vi.fn(() =>
				Promise.resolve(
					err(new ForbiddenError({ code: 'FORBIDDEN', message: 'Dilarang', status: 403 }))
				)
			)
		});

		const screen = await render(CompanySettingsPageDemo, { useCases });

		await expect.element(screen.getByText('Kamu tidak punya akses ke halaman ini')).toBeVisible();
		await expect.element(screen.getByRole('heading', { name: 'Profil' })).not.toBeInTheDocument();
		await expect.element(screen.getByRole('heading', { name: 'Gudang' })).not.toBeInTheDocument();
		await expect.element(screen.getByRole('heading', { name: 'Pajak' })).not.toBeInTheDocument();
		await expect
			.element(screen.getByRole('heading', { name: 'Info sistem' }))
			.not.toBeInTheDocument();
	});

	it('renders per-card error states with "Coba lagi" that refetches when get fails', async () => {
		let attempt = 0;
		const get = vi.fn(() => {
			attempt += 1;
			if (attempt === 1) {
				return Promise.resolve(
					err(
						new ServerError({ code: 'INTERNAL_ERROR', message: 'Server bermasalah', status: 500 })
					)
				);
			}
			return Promise.resolve(ok(makeCompany()));
		});

		const screen = await render(CompanySettingsPageDemo, {
			useCases: makeUseCases({ get })
		});

		await expect.element(screen.getByText('Profil gagal dimuat')).toBeVisible();
		await expect.element(screen.getByText('Status pajak gagal dimuat')).toBeVisible();
		await expect.element(screen.getByText('Info sistem gagal dimuat')).toBeVisible();

		await screen.getByRole('button', { name: 'Coba lagi' }).first().click();

		await expect.poll(() => get.mock.calls.length).toBe(2);
		await expect.element(screen.getByLabelText(/Nama company/)).toBeVisible();
	});

	it('renders empty state when warehouse is null', async () => {
		const useCases = makeUseCases({
			getWarehouse: vi.fn(() => Promise.resolve(ok(null)))
		});

		const screen = await render(CompanySettingsPageDemo, { useCases });

		await expect.element(screen.getByText('Gudang tidak ditemukan')).toBeVisible();
	});

	it('renders skeleton placeholders while queries are pending', async () => {
		const never = new Promise<never>(() => {});
		const useCases = makeUseCases({
			get: vi.fn(() => never),
			getWarehouse: vi.fn(() => never)
		});

		const screen = await render(CompanySettingsPageDemo, { useCases });

		await expect.element(screen.getByRole('heading', { name: 'Profil' })).toBeVisible();
		await expect.element(screen.getByRole('heading', { name: 'Gudang' })).toBeVisible();
		await expect.element(screen.getByLabelText(/Nama company/)).not.toBeInTheDocument();
		await expect.element(screen.getByLabelText(/Kode gudang/)).not.toBeInTheDocument();
	});
});
