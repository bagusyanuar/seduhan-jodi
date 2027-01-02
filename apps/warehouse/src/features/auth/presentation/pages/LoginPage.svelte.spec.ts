import {
	err,
	formatDateTime,
	LockedError,
	ok,
	UnauthorizedError,
	type SessionProfile
} from '@seduhan/web-core';
import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { CredentialUseCases } from '../../application/credential.use-cases';
import LoginPageDemo from './LoginPage.demo.svelte';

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

describe('LoginPage', () => {
	it('shows invalid credentials alert', async () => {
		const useCases: CredentialUseCases = {
			login: () =>
				Promise.resolve(
					err(
						new UnauthorizedError({
							code: 'INVALID_CREDENTIALS',
							message: 'Email/username atau password salah',
							status: 401
						})
					)
				),
			changePassword: () => Promise.resolve(ok(undefined))
		};

		const screen = await render(LoginPageDemo, {
			useCases,
			onSignIn: () => Promise.resolve(ok(PROFILE))
		});

		await screen.getByRole('textbox', { name: /Username atau email/ }).fill('admin');
		await page.elementLocator(screen.container.querySelector('#password')!).fill('salah');
		await screen.getByRole('button', { name: 'Masuk' }).click();

		await expect
			.element(screen.getByRole('alert'))
			.toHaveTextContent('Email/username atau password salah');
	});

	it('shows formatted locked message on ACCOUNT_LOCKED', async () => {
		const until = new Date('2027-01-02T07:30:00.000Z');
		const useCases: CredentialUseCases = {
			login: () =>
				Promise.resolve(
					err(
						new LockedError({
							code: 'ACCOUNT_LOCKED',
							message: 'Akun terkunci',
							status: 423,
							lockedUntil: until
						})
					)
				),
			changePassword: () => Promise.resolve(ok(undefined))
		};

		const screen = await render(LoginPageDemo, {
			useCases,
			onSignIn: () => Promise.resolve(ok(PROFILE))
		});

		await screen.getByRole('textbox', { name: /Username atau email/ }).fill('terkunci');
		await page.elementLocator(screen.container.querySelector('#password')!).fill('apapun');
		await screen.getByRole('button', { name: 'Masuk' }).click();

		await expect
			.element(screen.getByRole('alert'))
			.toHaveTextContent(`Akun terkunci. Coba lagi setelah ${formatDateTime(until, 'datetime')}.`);
	});

	it('signs in and calls onSuccess when credentials are valid', async () => {
		const onSignIn = vi.fn(() => Promise.resolve(ok(PROFILE)));
		const onSuccess = vi.fn();
		const useCases: CredentialUseCases = {
			login: () => Promise.resolve(ok({ accessToken: 'tok-1' })),
			changePassword: () => Promise.resolve(ok(undefined))
		};

		const screen = await render(LoginPageDemo, {
			useCases,
			onSignIn,
			onSuccess
		});

		await screen.getByRole('textbox', { name: /Username atau email/ }).fill('admin');
		await page.elementLocator(screen.container.querySelector('#password')!).fill('Rahasia#2027');
		await screen.getByRole('button', { name: 'Masuk' }).click();

		await vi.waitFor(() => expect(onSignIn).toHaveBeenCalledWith('tok-1'));
		expect(onSuccess).toHaveBeenCalledOnce();
	});
});
