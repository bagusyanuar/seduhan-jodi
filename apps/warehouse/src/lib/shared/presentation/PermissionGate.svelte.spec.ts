import type { SessionProfile } from '@seduhan/web-core';
import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import PermissionGateDemo from './PermissionGate.demo.svelte';

function profileWith(...permissions: string[]): SessionProfile {
	return {
		user: { id: 'u', name: 'N', username: 'n', email: null, mustChangePassword: false },
		company: { id: 'c', name: 'C' },
		isOwner: false,
		permissions: new Set(permissions)
	};
}

describe('PermissionGate', () => {
	it('renders children when the profile has the page permission', async () => {
		const screen = await render(PermissionGateDemo, {
			profile: profileWith('org.user.view'),
			pathname: '/settings/users'
		});

		await expect.element(screen.getByText('Konten terlindungi')).toBeVisible();
		await expect
			.element(screen.getByText('Kamu tidak punya akses ke halaman ini'))
			.not.toBeInTheDocument();
	});

	it('renders ForbiddenState and hides children when permission is missing', async () => {
		const screen = await render(PermissionGateDemo, {
			profile: profileWith('org.role.view'),
			pathname: '/settings/users'
		});

		await expect.element(screen.getByText('Kamu tidak punya akses ke halaman ini')).toBeVisible();
		await expect
			.element(screen.getByRole('link', { name: 'Ke Dashboard' }))
			.toHaveAttribute('href', '/');
		await expect.element(screen.getByText('Konten terlindungi')).not.toBeInTheDocument();
	});
});
