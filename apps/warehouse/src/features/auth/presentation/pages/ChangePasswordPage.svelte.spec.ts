import { err, ok, UnprocessableError, type SessionProfile } from '@seduhan/web-core';
import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { CredentialUseCases } from '../../application/credential.use-cases';
import ChangePasswordPageDemo from './ChangePasswordPage.demo.svelte';

const PROFILE: SessionProfile = {
	user: {
		id: '0195a1b2-0000-7000-8000-000000000001',
		name: 'User Baru',
		username: 'baru',
		email: 'baru@yuli.example',
		mustChangePassword: false
	},
	company: { id: '0195a1b2-0000-7000-8000-000000000002', name: 'PT Yuli' },
	isOwner: false,
	permissions: new Set()
};

describe('ChangePasswordPage', () => {
	it('renders CURRENT_PASSWORD_WRONG on the current password field', async () => {
		const useCases: CredentialUseCases = {
			login: () => Promise.resolve(ok({ accessToken: 'tok' })),
			changePassword: () =>
				Promise.resolve(
					err(
						new UnprocessableError({
							code: 'CURRENT_PASSWORD_WRONG',
							message: 'Password saat ini salah.',
							status: 422
						})
					)
				)
		};

		const screen = await render(ChangePasswordPageDemo, {
			useCases,
			isForced: () => true,
			onReloadProfile: () => Promise.resolve(ok(PROFILE))
		});

		const currentInput = page.elementLocator(screen.container.querySelector('#current-password')!);
		await currentInput.fill('Salah#2027');
		await page
			.elementLocator(screen.container.querySelector('#new-password')!)
			.fill('RahasiaBaru#2027');
		await page
			.elementLocator(screen.container.querySelector('#confirm-password')!)
			.fill('RahasiaBaru#2027');
		await screen.getByRole('button', { name: 'Simpan' }).click();

		await expect.element(screen.getByText('Password saat ini salah.')).toBeVisible();
		await expect.element(currentInput).toHaveAttribute('aria-invalid', 'true');
	});

	it('clears all three fields after voluntary password change (M1)', async () => {
		const useCases: CredentialUseCases = {
			login: () => Promise.resolve(ok({ accessToken: 'tok' })),
			changePassword: () => Promise.resolve(ok(undefined))
		};

		const screen = await render(ChangePasswordPageDemo, {
			useCases,
			isForced: () => false,
			onReloadProfile: () => Promise.resolve(ok(PROFILE))
		});

		const currentInput = page.elementLocator(screen.container.querySelector('#current-password')!);
		const newInput = page.elementLocator(screen.container.querySelector('#new-password')!);
		const confirmInput = page.elementLocator(screen.container.querySelector('#confirm-password')!);

		await currentInput.fill('Rahasia#2027');
		await newInput.fill('Gudang#2027');
		await confirmInput.fill('Gudang#2027');
		await screen.getByRole('button', { name: 'Simpan' }).click();

		await expect.element(currentInput).toHaveValue('');
		await expect.element(newInput).toHaveValue('');
		await expect.element(confirmInput).toHaveValue('');
	});

	it('keeps user on page and offers profile reload when reloadProfile fails (M2)', async () => {
		let changeCalls = 0;
		let reloadCalls = 0;
		let navigated = false;
		const useCases: CredentialUseCases = {
			login: () => Promise.resolve(ok({ accessToken: 'tok' })),
			changePassword: () => {
				changeCalls += 1;
				return Promise.resolve(ok(undefined));
			}
		};

		const screen = await render(ChangePasswordPageDemo, {
			useCases,
			isForced: () => true,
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
				return Promise.resolve(ok(PROFILE));
			},
			onSuccess: () => {
				navigated = true;
			}
		});

		await page
			.elementLocator(screen.container.querySelector('#current-password')!)
			.fill('Sementara#2027');
		await page.elementLocator(screen.container.querySelector('#new-password')!).fill('Gudang#2027');
		await page
			.elementLocator(screen.container.querySelector('#confirm-password')!)
			.fill('Gudang#2027');
		await screen.getByRole('button', { name: 'Simpan' }).click();

		await expect
			.element(
				screen.getByText(
					'Password sudah tersimpan, tetapi profil gagal dimuat ulang. Muat ulang profil tanpa mengirim ulang password.'
				)
			)
			.toBeVisible();
		await expect.element(screen.getByRole('button', { name: 'Simpan' })).toBeDisabled();
		expect(navigated).toBe(false);
		expect(changeCalls).toBe(1);

		await screen.getByRole('button', { name: 'Muat ulang profil' }).click();
		expect(changeCalls).toBe(1);
		expect(reloadCalls).toBe(2);
		expect(navigated).toBe(true);
	});

	it('keeps Simpan disabled after a failed profile reload retry', async () => {
		let changeCalls = 0;
		const useCases: CredentialUseCases = {
			login: () => Promise.resolve(ok({ accessToken: 'tok' })),
			changePassword: () => {
				changeCalls += 1;
				return Promise.resolve(ok(undefined));
			}
		};

		const screen = await render(ChangePasswordPageDemo, {
			useCases,
			isForced: () => true,
			onReloadProfile: () =>
				Promise.resolve(
					err(
						new UnprocessableError({
							code: 'INTERNAL_ERROR',
							message: 'Gagal memuat profil.',
							status: 500
						})
					)
				)
		});

		await page
			.elementLocator(screen.container.querySelector('#current-password')!)
			.fill('Sementara#2027');
		await page.elementLocator(screen.container.querySelector('#new-password')!).fill('Gudang#2027');
		await page
			.elementLocator(screen.container.querySelector('#confirm-password')!)
			.fill('Gudang#2027');
		await screen.getByRole('button', { name: 'Simpan' }).click();

		const submitBtn = screen.getByRole('button', { name: 'Simpan' });
		await expect.element(submitBtn).toBeDisabled();

		await screen.getByRole('button', { name: 'Muat ulang profil' }).click();
		await expect.element(submitBtn).toBeDisabled();
		expect(changeCalls).toBe(1);
	});
});
