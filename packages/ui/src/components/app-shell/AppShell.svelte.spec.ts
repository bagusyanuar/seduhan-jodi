import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../theme.css';
import AppShellDemo from './AppShell.demo.svelte';

describe('AppShell', () => {
	beforeEach(() => {
		window.localStorage.removeItem('seduhan.sidebar');
	});

	afterEach(() => {
		window.localStorage.removeItem('seduhan.sidebar');
	});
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

	it('toggles between expanded and rail on header button click and survives a remount', async () => {
		await page.viewport(1280, 720);
		const first = await render(AppShellDemo);
		const collapseBtn = first.getByRole('button', { name: 'Ciutkan sidebar' });
		await expect.element(collapseBtn).toHaveAttribute('aria-expanded', 'true');

		await collapseBtn.click();
		const expandBtn = first.getByRole('button', { name: 'Lebarkan sidebar' });
		await expect.element(expandBtn).toHaveAttribute('aria-expanded', 'false');
		expect(window.localStorage.getItem('seduhan.sidebar')).toBe('collapsed');
		await first.unmount();

		const second = await render(AppShellDemo);
		await expect
			.element(second.getByRole('button', { name: 'Lebarkan sidebar' }))
			.toHaveAttribute('aria-expanded', 'false');
	});

	it('falls back to expanded when storage has a broken value', async () => {
		await page.viewport(1280, 720);
		window.localStorage.setItem('seduhan.sidebar', 'broken');
		const screen = await render(AppShellDemo);
		await expect
			.element(screen.getByRole('button', { name: 'Ciutkan sidebar' }))
			.toHaveAttribute('aria-expanded', 'true');
	});

	it('toggles with [ at lg and ignores [ in an input, in a dialog, or with modifiers', async () => {
		await page.viewport(1280, 720);
		const screen = await render(AppShellDemo);
		const input = document.createElement('input');
		const dialog = document.createElement('div');
		dialog.setAttribute('role', 'dialog');
		document.body.append(input);

		try {
			// Ignored when typing in an input
			input.focus();
			await userEvent.keyboard('[[');
			await expect
				.element(screen.getByRole('button', { name: 'Ciutkan sidebar' }))
				.toHaveAttribute('aria-expanded', 'true');

			// Ignored with Ctrl, Alt, or Meta
			input.blur();
			window.dispatchEvent(new KeyboardEvent('keydown', { key: '[', ctrlKey: true }));
			window.dispatchEvent(new KeyboardEvent('keydown', { key: '[', altKey: true }));
			window.dispatchEvent(new KeyboardEvent('keydown', { key: '[', metaKey: true }));
			await expect
				.element(screen.getByRole('button', { name: 'Ciutkan sidebar' }))
				.toHaveAttribute('aria-expanded', 'true');

			// Ignored while a dialog is open
			document.body.append(dialog);
			await userEvent.keyboard('[[');
			await expect
				.element(screen.getByRole('button', { name: 'Ciutkan sidebar' }))
				.toHaveAttribute('aria-expanded', 'true');
			dialog.remove();

			// Toggles when none of the guards match
			await userEvent.keyboard('[[');
			await expect
				.element(screen.getByRole('button', { name: 'Lebarkan sidebar' }))
				.toHaveAttribute('aria-expanded', 'false');
		} finally {
			input.remove();
			dialog.remove();
		}
	});

	it('opens the mobile sheet expanded even when desktop is collapsed', async () => {
		await page.viewport(1280, 720);
		const screen = await render(AppShellDemo);
		await screen.getByRole('button', { name: 'Ciutkan sidebar' }).click();
		await expect
			.element(screen.getByRole('button', { name: 'Lebarkan sidebar' }))
			.toHaveAttribute('aria-expanded', 'false');

		await page.viewport(500, 800);
		await screen.getByRole('button', { name: 'Buka menu' }).click();
		const sheet = page.getByRole('dialog', { name: 'Menu' });
		await expect.element(sheet).toBeVisible();
		await expect.element(sheet.getByText('Yuli')).toBeVisible();
	});

	it('keeps focus on a sidebar link when [ toggles rail mode', async () => {
		await page.viewport(1280, 720);
		const screen = await render(AppShellDemo);
		const dashboardLink = screen.getByRole('link', { name: 'Dashboard' });
		(dashboardLink.element() as HTMLElement).focus();
		await expect.element(dashboardLink).toHaveFocus();

		await userEvent.keyboard('[[');
		await expect
			.element(screen.getByRole('button', { name: 'Lebarkan sidebar' }))
			.toHaveAttribute('aria-expanded', 'false');
		await expect.element(dashboardLink).toHaveFocus();
	});

	it('ignores repeated [ keydown events when holding the key', async () => {
		await page.viewport(1280, 720);
		const screen = await render(AppShellDemo);
		window.dispatchEvent(new KeyboardEvent('keydown', { key: '[', repeat: true }));
		await expect
			.element(screen.getByRole('button', { name: 'Ciutkan sidebar' }))
			.toHaveAttribute('aria-expanded', 'true');
	});
});
