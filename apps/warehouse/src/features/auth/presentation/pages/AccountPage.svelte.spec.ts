import {
	ConflictError,
	err,
	NotFoundError,
	ok,
	UnprocessableError,
	type SessionProfile
} from '@seduhan/web-core';
import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { AccountUseCases } from '../../application/account.use-cases';
import type { AccountSession } from '../../domain/account-session.entity';
import AccountPageDemo from './AccountPage.demo.svelte';

const PROFILE: SessionProfile = {
	user: {
		id: '0195a1b2-0000-7000-8000-000000000001',
		name: 'Admin Gudang',
		username: 'admin',
		email: 'admin@yuli.example',
		mustChangePassword: false
	},
	company: { id: '0195a1b2-0000-7000-8000-000000000002', name: 'PT Yuli' },
	isOwner: true,
	permissions: new Set()
};

const SESSIONS: AccountSession[] = [
	{
		id: 'sess-tablet',
		userAgent:
			'Mozilla/5.0 (Linux; Android 14; Pixel Tablet) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36',
		ip: '10.10.1.40',
		createdAt: new Date('2027-01-01T08:00:00Z'),
		lastUsedAt: new Date('2027-01-02T10:00:00Z'),
		isCurrent: false
	},
	{
		id: 'sess-current',
		userAgent:
			'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36',
		ip: '127.0.0.1',
		createdAt: new Date('2027-01-02T08:00:00Z'),
		lastUsedAt: new Date('2027-01-02T09:00:00Z'),
		isCurrent: true
	}
];

function createFakeUseCases(overrides: Partial<AccountUseCases> = {}): AccountUseCases {
	return {
		updateName: () => Promise.resolve(ok(undefined)),
		listSessions: () => Promise.resolve(ok(SESSIONS)),
		revokeSession: () => Promise.resolve(ok(undefined)),
		logoutAll: () => Promise.resolve(ok(undefined)),
		...overrides
	};
}

describe('AccountPage - Profile', () => {
	it('reloads profile after a successful name update', async () => {
		const updateName = vi.fn().mockResolvedValue(ok(undefined));
		const onReloadProfile = vi.fn().mockResolvedValue(
			ok({
				...PROFILE,
				user: { ...PROFILE.user, name: 'Admin Baru' }
			})
		);

		const screen = await render(AccountPageDemo, {
			useCases: createFakeUseCases({ updateName }),
			profile: PROFILE,
			onReloadProfile
		});

		const nameInput = page.elementLocator(screen.container.querySelector('#profile-name')!);
		await nameInput.fill('Admin Baru');
		await screen.getByRole('button', { name: 'Simpan' }).click();

		expect(updateName).toHaveBeenCalledWith('Admin Baru');
		expect(onReloadProfile).toHaveBeenCalledOnce();
		await expect.element(nameInput).toHaveValue('Admin Baru');
	});

	it('shows alert, disables Simpan, and reloads without resending name when reload fails', async () => {
		let updateCalls = 0;
		let reloadCalls = 0;
		const useCases = createFakeUseCases({
			updateName: () => {
				updateCalls += 1;
				return Promise.resolve(ok(undefined));
			}
		});

		const screen = await render(AccountPageDemo, {
			useCases,
			profile: PROFILE,
			onReloadProfile: () => {
				reloadCalls += 1;
				if (reloadCalls === 1) {
					return Promise.resolve(
						err(
							new UnprocessableError({
								code: 'INTERNAL_ERROR',
								message: 'Gagal memuat profil.',
								status: 500
							})
						)
					);
				}
				return Promise.resolve(ok({ ...PROFILE, user: { ...PROFILE.user, name: 'Admin Baru' } }));
			}
		});

		await page.elementLocator(screen.container.querySelector('#profile-name')!).fill('Admin Baru');
		await screen.getByRole('button', { name: 'Simpan' }).click();

		await expect
			.element(screen.getByText('Nama sudah tersimpan, tetapi profil gagal dimuat ulang.'))
			.toBeVisible();
		const submitBtn = screen.getByRole('button', { name: 'Simpan' });
		await expect.element(submitBtn).toBeDisabled();
		expect(updateCalls).toBe(1);

		await screen.getByRole('button', { name: 'Muat ulang profil' }).click();
		expect(updateCalls).toBe(1);
		expect(reloadCalls).toBe(2);
		await expect.element(submitBtn).toBeEnabled();
	});

	it('refills the form when reloading after CONFLICT_STALE', async () => {
		const useCases = createFakeUseCases({
			updateName: () =>
				Promise.resolve(
					err(
						new ConflictError({
							code: 'CONFLICT_STALE',
							message: 'Profil sudah diubah di tempat lain.',
							status: 409
						})
					)
				)
		});

		const screen = await render(AccountPageDemo, {
			useCases,
			profile: PROFILE,
			onReloadProfile: () =>
				Promise.resolve(ok({ ...PROFILE, user: { ...PROFILE.user, name: 'Nama Server' } }))
		});

		const nameInput = page.elementLocator(screen.container.querySelector('#profile-name')!);
		await nameInput.fill('Nama Lokal');
		await screen.getByRole('button', { name: 'Simpan' }).click();

		await expect.element(screen.getByText('Profil sudah diubah di tempat lain.')).toBeVisible();
		await screen.getByRole('button', { name: 'Muat ulang', exact: true }).click();
		await expect.element(nameInput).toHaveValue('Nama Server');
	});
});

describe('AccountPage - Sessions', () => {
	it('shows loading state then renders current session first with badge and no Putuskan', async () => {
		let resolveList!: (
			val: ReturnType<AccountUseCases['listSessions']> extends Promise<infer R> ? R : never
		) => void;
		const listPromise = new Promise<
			ReturnType<AccountUseCases['listSessions']> extends Promise<infer R> ? R : never
		>((resolve) => {
			resolveList = resolve;
		});

		const screen = await render(AccountPageDemo, {
			useCases: createFakeUseCases({ listSessions: () => listPromise }),
			profile: PROFILE
		});

		await expect
			.element(screen.getByRole('status', { name: 'Memuat sesi aktif' }))
			.toHaveAttribute('aria-busy', 'true');

		resolveList(ok(SESSIONS));
		const rows = screen.getByRole('row');
		await expect.element(rows.nth(1).getByText('Chrome di macOS')).toBeVisible();
		await expect.element(rows.nth(1).getByText('Sesi ini')).toBeVisible();
		await expect.element(rows.nth(2).getByText('Chrome di Android')).toBeVisible();
		await expect
			.element(rows.nth(1).getByRole('button', { name: /Putuskan/ }))
			.not.toBeInTheDocument();
	});

	it('shows error state and retries loading sessions', async () => {
		let calls = 0;
		const screen = await render(AccountPageDemo, {
			useCases: createFakeUseCases({
				listSessions: () => {
					calls += 1;
					if (calls === 1) {
						return Promise.resolve(
							err(
								new UnprocessableError({
									code: 'INTERNAL_ERROR',
									message: 'Gagal memuat sesi.',
									status: 500
								})
							)
						);
					}
					return Promise.resolve(ok(SESSIONS));
				}
			}),
			profile: PROFILE
		});

		await expect.element(screen.getByText('Gagal memuat sesi.')).toBeVisible();
		await screen.getByRole('button', { name: 'Coba lagi' }).click();
		await expect.element(screen.getByText('Chrome di macOS')).toBeVisible();
	});

	it('calls revokeSession once with the right id, closes on NOT_FOUND, and keeps open on other errors', async () => {
		const revokeSession = vi
			.fn()
			.mockResolvedValueOnce(ok(undefined))
			.mockResolvedValueOnce(
				err(new NotFoundError({ code: 'NOT_FOUND', message: 'Sesi sudah berakhir.', status: 404 }))
			)
			.mockResolvedValueOnce(
				err(
					new UnprocessableError({
						code: 'INTERNAL_ERROR',
						message: 'Gagal memutus sesi.',
						status: 500
					})
				)
			);

		const screen = await render(AccountPageDemo, {
			useCases: createFakeUseCases({ revokeSession }),
			profile: PROFILE
		});

		const revokeBtn = screen.getByRole('button', {
			name: 'Putuskan sesi Chrome di Android (10.10.1.40)'
		});
		await revokeBtn.click();
		await page.getByRole('dialog').getByRole('button', { name: 'Putuskan', exact: true }).click();
		expect(revokeSession).toHaveBeenCalledTimes(1);
		expect(revokeSession).toHaveBeenCalledWith('sess-tablet');
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();

		// NOT_FOUND closes dialog and shows error toast
		await revokeBtn.click();
		await page.getByRole('dialog').getByRole('button', { name: 'Putuskan', exact: true }).click();
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
		await expect.element(page.getByText('Sesi sudah berakhir.')).toBeVisible();

		// Other error keeps dialog open and shows error toast
		await revokeBtn.click();
		await page.getByRole('dialog').getByRole('button', { name: 'Putuskan', exact: true }).click();
		await expect.element(page.getByRole('dialog')).toBeVisible();
		await expect.element(page.getByText('Gagal memutus sesi.')).toBeVisible();
	});

	it('logoutAll calls end, clear, and navigate in order on success, and none on error', async () => {
		const order: string[] = [];
		const logoutAll = vi
			.fn()
			.mockResolvedValueOnce(
				err(
					new UnprocessableError({
						code: 'INTERNAL_ERROR',
						message: 'Gagal keluar.',
						status: 500
					})
				)
			)
			.mockResolvedValueOnce(ok(undefined));

		const screen = await render(AccountPageDemo, {
			useCases: createFakeUseCases({ logoutAll }),
			profile: PROFILE,
			onEndSession: () => order.push('end'),
			onClearQuery: () => order.push('clear'),
			onNavigateLogin: () => {
				order.push('navigate');
			}
		});

		// Error: none called, dialog stays open, error toast shown
		await screen.getByRole('button', { name: 'Keluar dari semua perangkat' }).click();
		await page
			.getByRole('dialog')
			.getByRole('button', { name: 'Keluar semua', exact: true })
			.click();
		expect(order).toEqual([]);
		await expect.element(page.getByRole('dialog')).toBeVisible();
		await expect.element(page.getByText('Gagal keluar.')).toBeVisible();

		// Success: end -> clear -> navigate
		await page
			.getByRole('dialog')
			.getByRole('button', { name: 'Keluar semua', exact: true })
			.click();
		expect(order).toEqual(['end', 'clear', 'navigate']);
	});
});
