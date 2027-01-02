import { describe, expect, it } from 'vitest';
import { userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import SidebarDemo from './Sidebar.demo.svelte';

describe('Sidebar', () => {
	it('is a navigation landmark named "Navigasi utama"', async () => {
		const screen = await render(SidebarDemo);
		await expect
			.element(screen.getByRole('navigation', { name: 'Navigasi utama', exact: true }))
			.toBeVisible();
	});

	it('marks only the current item with aria-current="page"', async () => {
		const screen = await render(SidebarDemo, { currentPath: '/' });
		await expect
			.element(screen.getByRole('link', { name: 'Dashboard' }))
			.toHaveAttribute('aria-current', 'page');
		await expect
			.element(screen.getByRole('link', { name: 'Dashboard' }))
			.toHaveClass('font-semibold');
		await expect
			.element(screen.getByRole('link', { name: 'Pengaturan' }))
			.not.toHaveAttribute('aria-current');
		await expect
			.element(screen.getByRole('link', { name: 'Pengaturan' }))
			.toHaveClass('font-medium');
	});

	it('keeps a parent item current on a child path', async () => {
		const screen = await render(SidebarDemo, { currentPath: '/settings/users' });
		await expect
			.element(screen.getByRole('link', { name: 'Pengaturan' }))
			.toHaveAttribute('aria-current', 'page');
		await expect
			.element(screen.getByRole('link', { name: 'Dashboard' }))
			.not.toHaveAttribute('aria-current');
	});

	it('renders the group label and the brand', async () => {
		const screen = await render(SidebarDemo);
		await expect.element(screen.getByText('Sistem', { exact: true })).toBeVisible();
		await expect.element(screen.getByText('Yuli')).toBeVisible();
	});

	it('names the group list after its label', async () => {
		const screen = await render(SidebarDemo);
		await expect.element(screen.getByRole('list', { name: 'Sistem' })).toBeVisible();
	});

	it('keeps accessible names, group list name, and aria-current in rail mode', async () => {
		const screen = await render(SidebarDemo, { collapsed: true, currentPath: '/' });
		await expect
			.element(screen.getByRole('link', { name: 'Dashboard' }))
			.toHaveAttribute('aria-current', 'page');
		await expect
			.element(screen.getByRole('link', { name: 'Pengaturan' }))
			.not.toHaveAttribute('aria-current');
		await expect.element(screen.getByRole('list', { name: 'Sistem' })).toBeVisible();
		await expect.element(screen.getByText('Sistem', { exact: true })).toHaveClass('sr-only');
	});

	it('shows a tooltip when a rail link receives keyboard focus', async () => {
		const screen = await render(SidebarDemo, { collapsed: true });
		await userEvent.tab();
		const dashboardLink = screen.getByRole('link', { name: 'Dashboard' });
		await expect.element(dashboardLink).toHaveFocus();
		await expect.element(dashboardLink).toHaveAccessibleDescription('Dashboard');
		expect(document.querySelector('[data-tooltip-content]')?.textContent?.trim()).toBe('Dashboard');
	});
});
