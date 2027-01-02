import { err, ok, ServerError } from '@seduhan/web-core';
import { QueryClient } from '@tanstack/svelte-query';
import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { LocationLookupUseCases } from '$features/company/application/location-lookup.use-cases';
import { locationLookupKeys } from '$features/company/presentation/hooks/company.query-keys';
import CompanyTestHarness from './CompanyTestHarness.svelte';

describe('WorkplaceLabel', () => {
	it('renders company and warehouse name separated by middot', async () => {
		const useCases: LocationLookupUseCases = {
			listWarehouses: vi.fn(() =>
				Promise.resolve(ok([{ id: 'w1', code: 'GDG', name: 'Gudang Utama Surabaya' }]))
			)
		};

		const screen = await render(CompanyTestHarness, {
			companyName: 'PT Yuli Distribusi',
			locationLookupUseCases: useCases
		});

		await expect
			.element(screen.getByText('PT Yuli Distribusi · Gudang Utama Surabaya'))
			.toBeVisible();
	});

	it('renders only company name after lookup fails without showing an error', async () => {
		const queryClient = new QueryClient({
			defaultOptions: { queries: { retry: false } }
		});
		const useCases: LocationLookupUseCases = {
			listWarehouses: vi.fn(() =>
				Promise.resolve(
					err(new ServerError({ code: 'INTERNAL_ERROR', message: 'Gagal', status: 500 }))
				)
			)
		};

		const screen = await render(CompanyTestHarness, {
			queryClient,
			companyName: 'PT Yuli Distribusi',
			locationLookupUseCases: useCases
		});

		await expect
			.poll(() => queryClient.getQueryState(locationLookupKeys.all)?.status)
			.toBe('error');
		await expect.element(screen.getByText('PT Yuli Distribusi', { exact: true })).toBeVisible();
		await expect.element(screen.getByText('Gagal')).not.toBeInTheDocument();
	});
});
