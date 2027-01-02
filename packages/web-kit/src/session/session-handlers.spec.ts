import type { SessionStatus } from '@seduhan/web-core';
import { describe, expect, it, vi } from 'vitest';
import { createSessionHandlers } from './session-handlers';

function setup(
	status: SessionStatus,
	path = '/settings/users?page=2',
	retryResult: SessionStatus = 'unknown'
) {
	const calls: string[] = [];
	const session = {
		status,
		end: vi.fn(() => calls.push('end')),
		reloadProfile: vi.fn(() => {
			calls.push('reloadProfile');
			return Promise.resolve({
				success: true as const,
				data: {
					user: {
						id: '1',
						name: 'Admin',
						username: 'admin',
						email: null,
						mustChangePassword: true
					},
					company: { id: '2', name: 'PT Yuli' },
					isOwner: true,
					permissions: new Set<string>()
				}
			});
		}),
		retryInit: vi.fn(() => {
			calls.push('retryInit');
			return Promise.resolve(retryResult);
		}),
		signOut: vi.fn(() => {
			calls.push('signOut');
			return Promise.resolve();
		})
	};
	const navigate = vi.fn((url: string) => {
		calls.push(`navigate ${url}`);
	});
	const queryClient = { clear: vi.fn(() => calls.push('clear')) };
	const handlers = createSessionHandlers({
		session,
		navigate,
		currentPath: () => path,
		queryClient
	});
	return { handlers, session, navigate, queryClient, calls };
}

describe('onSessionEnded', () => {
	it.each<SessionStatus>(['anonymous', 'unknown'])(
		'does nothing while the status is %s',
		(status) => {
			const { handlers, session, navigate } = setup(status);
			handlers.onSessionEnded('session_invalid');
			expect(session.end).not.toHaveBeenCalled();
			expect(navigate).not.toHaveBeenCalled();
		}
	);

	it('ends the session and navigates once to login with the encoded current path', () => {
		const { handlers, session, navigate } = setup('authenticated');
		handlers.onSessionEnded('session_invalid');
		expect(session.end).toHaveBeenCalledOnce();
		expect(navigate).toHaveBeenCalledOnce();
		expect(navigate).toHaveBeenCalledWith('/login?redirectTo=%2Fsettings%2Fusers%3Fpage%3D2', {
			replaceState: true
		});
	});

	it('ends the session before it navigates', () => {
		const { handlers, calls } = setup('authenticated');
		handlers.onSessionEnded('session_invalid');
		expect(calls[0]).toBe('end');
		expect(calls.at(-1)).toMatch(/^navigate /);
	});

	it('clears cached queries so the next user never sees them', () => {
		const { handlers, queryClient } = setup('authenticated');
		handlers.onSessionEnded('session_invalid');
		expect(queryClient.clear).toHaveBeenCalledOnce();
	});
});

describe('onPasswordChangeRequired', () => {
	it('reloads profile then goes to the change password page', async () => {
		const { handlers, session, navigate, calls } = setup('authenticated');
		await handlers.onPasswordChangeRequired();
		expect(session.reloadProfile).toHaveBeenCalledOnce();
		expect(navigate).toHaveBeenCalledExactlyOnceWith('/account/password');
		expect(calls).toEqual(['reloadProfile', 'navigate /account/password']);
	});
});

describe('retrySession', () => {
	it('navigates to login with redirectTo when retryInit resolves to anonymous', async () => {
		const { handlers, session, navigate } = setup('unknown', '/settings/users?page=2', 'anonymous');
		const result = await handlers.retrySession();
		expect(result).toBe('anonymous');
		expect(session.retryInit).toHaveBeenCalledOnce();
		expect(navigate).toHaveBeenCalledWith('/login?redirectTo=%2Fsettings%2Fusers%3Fpage%3D2', {
			replaceState: true
		});
	});

	it.each<SessionStatus>(['authenticated', 'unknown'])(
		'does not navigate when retryInit resolves to %s',
		async (retryResult) => {
			const { handlers, navigate } = setup('unknown', '/settings', retryResult);
			const result = await handlers.retrySession();
			expect(result).toBe(retryResult);
			expect(navigate).not.toHaveBeenCalled();
		}
	);
});

describe('signOutAndRedirect', () => {
	it('signs out, clears the query client, then ends at /login', async () => {
		const { handlers, navigate, calls } = setup('authenticated');
		await handlers.signOutAndRedirect();
		expect(calls).toEqual(['signOut', 'clear', 'navigate /login']);
		expect(navigate).toHaveBeenCalledWith('/login', { replaceState: true });
	});
});
