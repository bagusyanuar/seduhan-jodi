import { ConflictError, err, ok, type SessionProfile } from '@seduhan/web-core';
import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { CompanyUseCases } from '$features/company/application/company.use-cases';
import type { Company } from '$features/company/domain/company.entity';
import type { UpdateCompanyInput } from '$features/company/domain/company.schema';
import CompanyTestHarness from './CompanyTestHarness.svelte';

function makeCompany(overrides: Partial<Company> = {}): Company {
	return {
		id: '0195a1b2-0000-7000-8000-000000000002',
		name: 'PT Yuli Distribusi',
		legalName: null,
		address: 'Jl. Industri 18',
		city: 'Surabaya',
		postalCode: null,
		phone: '031-5550199',
		email: null,
		npwp: null,
		tax: { isPkp: false, pkpSince: null, locked: true },
		timezone: 'Asia/Jakarta',
		currency: 'IDR',
		version: 1,
		...overrides
	};
}

function makeFakeUseCases(overrides: Partial<CompanyUseCases> = {}): CompanyUseCases {
	return {
		get: vi.fn(() => Promise.resolve(ok(makeCompany()))),
		update: vi.fn((input: UpdateCompanyInput) =>
			Promise.resolve(ok(makeCompany({ ...input, version: input.version + 1 })))
		),
		getWarehouse: vi.fn(() => Promise.resolve(ok(null))),
		updateWarehouse: vi.fn(() => Promise.reject(new Error('unused'))),
		...overrides
	};
}

function makeProfile(name = 'PT Yuli Distribusi'): SessionProfile {
	return {
		user: { id: 'u1', name: 'Admin', username: 'admin', email: null, mustChangePassword: false },
		company: { id: 'c1', name },
		isOwner: true,
		permissions: new Set(['org.company.manage'])
	};
}

describe('CompanyProfileCard', () => {
	it('shows "Belum diisi" for empty optional fields and sends all fields on submit, reloading profile', async () => {
		const useCases = makeFakeUseCases();
		const onReloadProfile = vi.fn(() => Promise.resolve(ok(makeProfile('PT Yuli Jaya'))));

		const screen = await render(CompanyTestHarness, {
			company: makeCompany(),
			companyUseCases: useCases,
			onReloadProfile
		});

		await expect.element(screen.getByText('Belum diisi').first()).toBeVisible();

		await screen.getByLabelText(/Nama company/).fill('PT Yuli Jaya');
		await screen.getByRole('button', { name: 'Simpan' }).click();

		await expect
			.poll(() => (useCases.update as ReturnType<typeof vi.fn>).mock.calls.length)
			.toBe(1);
		expect(useCases.update).toHaveBeenCalledWith({
			name: 'PT Yuli Jaya',
			legalName: '',
			address: 'Jl. Industri 18',
			city: 'Surabaya',
			postalCode: '',
			phone: '031-5550199',
			email: '',
			npwp: '',
			version: 1
		});
		await expect.poll(() => onReloadProfile.mock.calls.length).toBe(1);
	});

	it('updates version across consecutive saves', async () => {
		const useCases = makeFakeUseCases();
		const onReloadProfile = vi.fn(() => Promise.resolve(ok(makeProfile('PT Yuli Jaya'))));

		const screen = await render(CompanyTestHarness, {
			company: makeCompany({ version: 1 }),
			companyUseCases: useCases,
			onReloadProfile
		});

		await screen.getByLabelText(/Nama company/).fill('PT Yuli Satu');
		await screen.getByRole('button', { name: 'Simpan' }).click();
		await expect
			.poll(() => (useCases.update as ReturnType<typeof vi.fn>).mock.calls.length)
			.toBe(1);

		await screen.getByLabelText(/Nama company/).fill('PT Yuli Dua');
		await screen.getByRole('button', { name: 'Simpan' }).click();
		await expect
			.poll(() => (useCases.update as ReturnType<typeof vi.fn>).mock.calls.length)
			.toBe(2);

		expect(useCases.update).toHaveBeenNthCalledWith(
			2,
			expect.objectContaining({ name: 'PT Yuli Dua', version: 2 })
		);
	});

	it('handles CONFLICT_STALE, refills form and version on "Muat ulang", and sends new version on next save', async () => {
		const freshCompany = makeCompany({ name: 'PT Yuli Terbaru', version: 3 });
		let updateCalls = 0;
		const useCases = makeFakeUseCases({
			update: vi.fn((input: UpdateCompanyInput) => {
				updateCalls += 1;
				if (updateCalls === 1) {
					return Promise.resolve(
						err(
							new ConflictError({
								code: 'CONFLICT_STALE',
								message: 'Data sudah diubah orang lain.',
								status: 409
							})
						)
					);
				}
				return Promise.resolve(ok(makeCompany({ ...input, version: input.version + 1 })));
			}),
			get: vi.fn(() => Promise.resolve(ok(freshCompany)))
		});
		const onReloadProfile = vi.fn(() => Promise.resolve(ok(makeProfile('PT Yuli Terbaru'))));

		const screen = await render(CompanyTestHarness, {
			company: makeCompany({ version: 1 }),
			companyUseCases: useCases,
			onReloadProfile,
			onRefetchCompany: () => useCases.get()
		});

		await screen.getByLabelText(/Nama company/).fill('PT Yuli Lama');
		await screen.getByRole('button', { name: 'Simpan' }).click();

		await expect.element(screen.getByText('Data sudah diubah orang lain.')).toBeVisible();
		await screen.getByRole('button', { name: 'Muat ulang' }).click();

		await expect.element(screen.getByLabelText(/Nama company/)).toHaveValue('PT Yuli Terbaru');

		await screen.getByRole('button', { name: 'Simpan' }).click();
		await expect
			.poll(() => (useCases.update as ReturnType<typeof vi.fn>).mock.calls.length)
			.toBe(2);
		expect(useCases.update).toHaveBeenNthCalledWith(
			2,
			expect.objectContaining({ name: 'PT Yuli Terbaru', version: 3 })
		);
	});

	it('makes NPWP readonly when company is PKP and sends it unchanged on submit', async () => {
		const useCases = makeFakeUseCases();
		const onReloadProfile = vi.fn(() => Promise.resolve(ok(makeProfile())));

		const screen = await render(CompanyTestHarness, {
			company: makeCompany({
				npwp: '012345678901000',
				tax: { isPkp: true, pkpSince: '2026-01-01', locked: true }
			}),
			companyUseCases: useCases,
			onReloadProfile
		});

		await expect.element(screen.getByLabelText('NPWP')).toHaveAttribute('readonly');
		await screen.getByRole('button', { name: 'Simpan' }).click();

		await expect
			.poll(() => (useCases.update as ReturnType<typeof vi.fn>).mock.calls.length)
			.toBe(1);
		expect(useCases.update).toHaveBeenCalledWith(
			expect.objectContaining({ npwp: '012345678901000' })
		);
	});
});
