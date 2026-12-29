import { createRawSnippet } from 'svelte';
import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import Badge from './badge/Badge.svelte';
import EmptyState from './empty-state/EmptyState.svelte';
import Skeleton from './skeleton/Skeleton.svelte';
import Spinner from './spinner/Spinner.svelte';
import Typography from './typography/Typography.svelte';

const text = (value: string) => createRawSnippet(() => ({ render: () => `<span>${value}</span>` }));

describe('Spinner', () => {
	it('is a status with hidden text "Memuat" by default', async () => {
		const screen = await render(Spinner);
		await expect.element(screen.getByRole('status')).toHaveTextContent('Memuat');
	});

	it('uses the given label', async () => {
		const screen = await render(Spinner, { label: 'Menyimpan' });
		await expect.element(screen.getByRole('status')).toHaveTextContent('Menyimpan');
	});
});

describe('Skeleton', () => {
	it('is hidden from assistive technology', async () => {
		const screen = await render(Skeleton, { class: 'h-9 w-full' });
		const element = screen.container.firstElementChild;
		expect(element?.getAttribute('aria-hidden')).toBe('true');
		expect(element?.classList.contains('animate-pulse')).toBe(true);
	});
});

describe('EmptyState', () => {
	it('renders title, description, icon, and action', async () => {
		const screen = await render(EmptyState, {
			title: 'Belum ada barang',
			description: text('Tambahkan barang pertama.'),
			icon: text('ikon'),
			action: text('Tambah')
		});
		await expect.element(screen.getByText('Belum ada barang')).toBeVisible();
		await expect.element(screen.getByText('Tambahkan barang pertama.')).toBeVisible();
		await expect.element(screen.getByText('ikon')).toBeVisible();
		await expect.element(screen.getByText('Tambah')).toBeVisible();
	});
});

describe('Badge', () => {
	it.each([
		['neutral', 'bg-surface-muted'],
		['success', 'bg-success-surface'],
		['warning', 'bg-warning-surface'],
		['danger', 'bg-danger-surface'],
		['info', 'bg-info-surface']
	] as const)('tone %s uses %s', async (tone, surface) => {
		const screen = await render(Badge, { tone, children: text('Status') });
		const badge = screen.container.firstElementChild;
		expect(badge?.classList.contains(surface)).toBe(true);
		expect(badge?.classList.contains('font-mono')).toBe(false);
		await expect.element(screen.getByText('Status')).toBeVisible();
	});
});

describe('Typography', () => {
	it('picks the element from as and the classes from variant', async () => {
		const screen = await render(Typography, {
			as: 'h2',
			variant: 'title',
			children: text('Judul')
		});
		const element = screen.container.firstElementChild;
		expect(element?.tagName).toBe('H2');
		expect(element?.classList.contains('text-2xl')).toBe(true);
	});

	it('defaults the element per variant', async () => {
		const screen = await render(Typography, { variant: 'muted', children: text('Catatan') });
		const element = screen.container.firstElementChild;
		expect(element?.tagName).toBe('P');
		expect(element?.classList.contains('text-ink-muted')).toBe(true);
	});
});
