import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../theme.css';
import AppShellDemo from './AppShell.demo.svelte';

describe('AppShell', () => {
	it('has exactly one <main> that holds the page content', async () => {
		const screen = await render(AppShellDemo);
		expect(document.querySelectorAll('main')).toHaveLength(1);
		await expect.element(screen.getByRole('main')).toHaveTextContent('Isi halaman');
	});

	it('gives <main> the page padding', async () => {
		const screen = await render(AppShellDemo);
		await expect.element(screen.getByRole('main')).toHaveClass('p-6');
		await expect.element(screen.getByRole('main')).toHaveClass('lg:p-8');
	});

	it('renders a sticky header banner', async () => {
		const screen = await render(AppShellDemo);
		await expect.element(screen.getByRole('banner')).toHaveClass('sticky');
	});

	it('has one labelled navigation while the sheet is closed', async () => {
		await render(AppShellDemo);
		expect(document.querySelectorAll('nav[aria-label="Navigasi utama"]')).toHaveLength(1);
	});

	it('opens the sidebar as a sheet from the header button and closes it again', async () => {
		await page.viewport(500, 800);
		const screen = await render(AppShellDemo);
		await screen.getByRole('button', { name: 'Buka menu' }).click();
		await expect.element(page.getByRole('dialog', { name: 'Menu' })).toBeVisible();
		await page.getByRole('button', { name: 'Tutup menu' }).click();
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
	});

	it('closes the sheet when the viewport widens to lg', async () => {
		await page.viewport(768, 1024);
		const screen = await render(AppShellDemo);
		await screen.getByRole('button', { name: 'Buka menu' }).click();
		await expect.element(page.getByRole('dialog')).toBeVisible();
		await page.viewport(1024, 768);
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
	});

	it('offers a skip link to the main content', async () => {
		const screen = await render(AppShellDemo);
		const link = screen.getByRole('link', { name: 'Lewati ke konten' });
		const href = link.element().getAttribute('href');
		expect(document.querySelector(href ?? '#none')).toBe(screen.getByRole('main').element());
	});

	it('resets the panel scroll position when scrollKey changes', async () => {
		await page.viewport(1280, 720);
		const screen = await render(AppShellDemo, { scrollKey: '/a', tall: true });
		const main = screen.getByRole('main').element();
		const panel = main.parentElement;
		expect(panel).not.toBeNull();
		panel!.scrollTop = 300;
		expect(panel!.scrollTop).toBeGreaterThan(0);
		await screen.rerender({ scrollKey: '/b', tall: true });
		expect(panel!.scrollTop).toBe(0);
	});

	it('moves focus to <main> when scrollKey changes after mount', async () => {
		const screen = await render(AppShellDemo, { scrollKey: '/a' });
		const main = screen.getByRole('main').element();
		expect(document.activeElement).not.toBe(main);
		await screen.rerender({ scrollKey: '/b' });
		expect(document.activeElement).toBe(main);
	});
});
