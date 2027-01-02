import { ConflictError, err, ok } from '@seduhan/web-core';
import { QueryClient } from '@tanstack/svelte-query';
import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { CompanyUseCases } from '$features/company/application/company.use-cases';
import type { Warehouse } from '$features/company/domain/company.entity';
import type { UpdateWarehouseInput } from '$features/company/domain/company.schema';
import { locationLookupKeys } from '$features/company/presentation/hooks/company.query-keys';
import CompanyTestHarness from './CompanyTestHarness.svelte';

function makeWarehouse(overrides: Partial<Warehouse> = {}): Warehouse {
	return {
		id: '0195a1b2-0000-7000-8000-000000000010',
		code: 'GDG',
		name: 'Gudang Utama',
		address: 'Jl. Industri 18',
		city: 'Surabaya',
		postalCode: null,
		phone: null,
		version: 1,
		...overrides
	};
}

function makeFakeUseCases(overrides: Partial<CompanyUseCases> = {}): CompanyUseCases {
	return {
		get: vi.fn(() => Promise.reject(new Error('unused'))),
		update: vi.fn(() => Promise.reject(new Error('unused'))),
		getWarehouse: vi.fn(() => Promise.resolve(ok(makeWarehouse()))),
		updateWarehouse: vi.fn((_id: string, input: UpdateWarehouseInput) =>
			Promise.resolve(ok(makeWarehouse({ ...input, version: input.version + 1 })))
		),
		...overrides
	};
}

describe('WarehouseCard', () => {
	it('does not call updateWarehouse when code is invalid', async () => {
		const useCases = makeFakeUseCases();
		const screen = await render(CompanyTestHarness, {
			warehouse: makeWarehouse(),
			companyUseCases: useCases
		});

		await screen.getByLabelText(/Kode gudang/).fill('gdg-1');
		await screen.getByRole('button', { name: 'Simpan' }).click();

		await expect
			.element(screen.getByText('Kode harus 2 sampai 10 huruf besar atau angka'))
			.toBeVisible();
		expect(useCases.updateWarehouse).not.toHaveBeenCalled();
	});

	it('shows LOCATION_CODE_TAKEN error under code field', async () => {
		const useCases = makeFakeUseCases({
			updateWarehouse: vi.fn(() =>
				Promise.resolve(
					err(
						new ConflictError({
							code: 'LOCATION_CODE_TAKEN',
							message: 'Kode lokasi sudah digunakan.',
							status: 409
						})
					)
				)
			)
		});

		const screen = await render(CompanyTestHarness, {
			warehouse: makeWarehouse(),
			companyUseCases: useCases
		});

		await screen.getByLabelText(/Kode gudang/).fill('GDG2');
		await screen.getByRole('button', { name: 'Simpan' }).click();

		await expect.element(screen.getByText('Kode lokasi sudah digunakan.')).toBeVisible();
	});

	it('invalidates locationLookupKeys.all on save success', async () => {
		const queryClient = new QueryClient({
			defaultOptions: { queries: { retry: false }, mutations: { retry: false } }
		});
		const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries');
		const useCases = makeFakeUseCases();

		const screen = await render(CompanyTestHarness, {
			queryClient,
			warehouse: makeWarehouse(),
			companyUseCases: useCases
		});

		await screen.getByLabelText(/Nama gudang/).fill('Gudang Baru');
		await screen.getByRole('button', { name: 'Simpan' }).click();

		await expect.poll(() => invalidateSpy.mock.calls.length).toBe(1);
		expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: locationLookupKeys.all });
	});
});
