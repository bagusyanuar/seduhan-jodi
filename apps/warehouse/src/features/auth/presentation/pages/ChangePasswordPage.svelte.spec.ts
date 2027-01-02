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
});
