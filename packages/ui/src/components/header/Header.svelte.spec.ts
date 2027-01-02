import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import HeaderDemo from './Header.demo.svelte';

describe('Header', () => {
	it('renders the page title as the only h1', async () => {
		const screen = await render(HeaderDemo);
		await expect.element(screen.getByRole('heading', { level: 1, name: 'User' })).toBeVisible();
		expect(document.querySelectorAll('h1')).toHaveLength(1);
	});

	it('shows the name and the company in the profile menu', async () => {
		const screen = await render(HeaderDemo);
		await screen.getByRole('button', { name: /Menu akun/ }).click();
		await expect.element(page.getByRole('menu')).toBeVisible();
		await expect.element(page.getByText('Yuli Mock')).toBeVisible();
		await expect.element(page.getByText('PT Yuli Distribusi')).toBeVisible();
	});

	it('calls onLogout from "Keluar"', async () => {
		const onLogout = vi.fn();
		const screen = await render(HeaderDemo, { onLogout });
		await screen.getByRole('button', { name: /Menu akun/ }).click();
		await page.getByRole('menuitem', { name: 'Keluar' }).click();
		expect(onLogout).toHaveBeenCalledOnce();
	});

	it('offers "Ganti password" only when onChangePassword is given', async () => {
		const screen = await render(HeaderDemo);
		await screen.getByRole('button', { name: /Menu akun/ }).click();
		await expect
			.element(page.getByRole('menuitem', { name: 'Ganti password' }))
			.not.toBeInTheDocument();
	});

	it('calls onChangePassword from "Ganti password"', async () => {
		const onChangePassword = vi.fn();
		const screen = await render(HeaderDemo, { onChangePassword });
		await screen.getByRole('button', { name: /Menu akun/ }).click();
		await page.getByRole('menuitem', { name: 'Ganti password' }).click();
		expect(onChangePassword).toHaveBeenCalledOnce();
	});

	it('offers "Akun saya" only when onOpenProfile is given', async () => {
		const screen = await render(HeaderDemo);
		await screen.getByRole('button', { name: /Menu akun/ }).click();
		await expect.element(page.getByRole('menuitem', { name: 'Akun saya' })).not.toBeInTheDocument();
	});

	it('calls onOpenProfile from "Akun saya" and keeps menu order', async () => {
		const onOpenProfile = vi.fn();
		const onChangePassword = vi.fn();
		const screen = await render(HeaderDemo, { onOpenProfile, onChangePassword });
		await screen.getByRole('button', { name: /Menu akun/ }).click();

		const items = page.getByRole('menuitem');
		await expect.element(items.nth(0)).toHaveTextContent('Akun saya');
		await expect.element(items.nth(1)).toHaveTextContent('Ganti password');
		await expect.element(items.nth(2)).toHaveTextContent('Keluar');
		expect(items.all()).toHaveLength(3);

		await items.nth(0).click();
		expect(onOpenProfile).toHaveBeenCalledOnce();
	});

	it('renders breadcrumbs as a labelled navigation with links before the title', async () => {
		const screen = await render(HeaderDemo, { withBreadcrumbs: true });
		const nav = screen.getByRole('navigation', { name: 'Jejak halaman' });
		await expect.element(nav).toBeVisible();
		await expect
			.element(screen.getByRole('link', { name: 'Pengaturan' }))
			.toHaveAttribute('href', '/settings');
	});

	it('renders the actions snippet', async () => {
		const screen = await render(HeaderDemo);
		await expect.element(screen.getByText('Data mock')).toBeVisible();
	});
});
