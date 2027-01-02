import { createFakeAdapter, createFakeAuthRepository } from '@seduhan/web-core/testing';
import { describe, expect, it, vi } from 'vitest';
import { createAppSession } from './app-session';

describe('createAppSession', () => {
	it('clears query cache and navigates to login with redirectTo when session ends while authenticated', async () => {
		const fake = createFakeAdapter({
			'GET /users': () => ({
				status: 401,
				data: { success: false, data: null, error: { code: 'UNAUTHENTICATED', message: 'Expired' } }
			}),
			'POST /auth/refresh': () => ({
				status: 401,
				data: {
					success: false,
					data: null,
					error: { code: 'SESSION_INVALID', message: 'Session invalid' }
				}
			})
		});
		const queryClient = { clear: vi.fn() };
		const navigate = vi.fn();

		const { apiClient, session } = createAppSession({
			baseURL: 'https://api.example.test',
			createAuthRepository: () => createFakeAuthRepository(),
			selectRefresher: (real) => real,
			queryClient,
			navigate,
			currentPath: () => '/settings/users?page=2'
		});
		apiClient.http.defaults.adapter = fake.adapter;

		await session.signIn('token-1');
		expect(session.status).toBe('authenticated');

		await expect(apiClient.http.get('/users')).rejects.toBeDefined();

		expect(session.status).toBe('anonymous');
		expect(queryClient.clear).toHaveBeenCalledOnce();
		expect(navigate).toHaveBeenCalledWith('/login?redirectTo=%2Fsettings%2Fusers%3Fpage%3D2', {
			replaceState: true
		});
	});

	it('navigates to /account/password when password change is required', async () => {
		const fake = createFakeAdapter({
			'GET /users': () => ({
				status: 403,
				data: {
					success: false,
					data: null,
					error: { code: 'PASSWORD_CHANGE_REQUIRED', message: 'Ganti password' }
				}
			})
		});
		const queryClient = { clear: vi.fn() };
		const navigate = vi.fn();

		const { apiClient, session } = createAppSession({
			baseURL: 'https://api.example.test',
			createAuthRepository: () => createFakeAuthRepository(),
			selectRefresher: (real) => real,
			queryClient,
			navigate,
			currentPath: () => '/users'
		});
		apiClient.http.defaults.adapter = fake.adapter;

		await session.signIn('token-1');
		await expect(apiClient.http.get('/users')).rejects.toBeDefined();

		expect(navigate).toHaveBeenCalledWith('/account/password');
	});
});
