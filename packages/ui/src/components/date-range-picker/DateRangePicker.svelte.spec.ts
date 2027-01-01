import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { press } from '../../test/pointer';
import DateRangePickerDemo from './DateRangePicker.demo.svelte';

describe('DateRangePicker', () => {
	it('keeps start and leaves end empty when closing after picking only start', async () => {
		const screen = await render(DateRangePickerDemo);
		await press(screen.getByRole('button', { name: 'Buka kalender' }).element());
		const grids = page.getByRole('grid').elements();
		expect(grids).toHaveLength(2);

		const day10 = page.getByRole('button', { name: /10/ }).first();
		await press(day10.element());
		await press(screen.getByRole('button', { name: 'Buka kalender' }).element());

		const startVal = screen.getByTestId('echo-start').element().textContent?.trim() ?? '';
		expect(startVal).not.toBe('kosong');
		await expect.element(screen.getByTestId('echo-end')).toHaveTextContent('kosong');
	});

	it('fills both start and end and closes when a preset is clicked', async () => {
		const onValueChange = vi.fn();
		const presets = [
			{ label: '7 hari terakhir', start: '2026-12-24', end: '2026-12-30' },
			{ label: 'Bulan ini', start: '2026-12-01', end: '2026-12-31' }
		];
		const screen = await render(DateRangePickerDemo, { presets, onValueChange });
		await press(screen.getByRole('button', { name: 'Buka kalender' }).element());
		await press(page.getByRole('button', { name: '7 hari terakhir' }).element());

		await expect.element(screen.getByTestId('echo-start')).toHaveTextContent('2026-12-24');
		await expect.element(screen.getByTestId('echo-end')).toHaveTextContent('2026-12-30');
		expect(onValueChange).toHaveBeenCalledWith({ start: '2026-12-24', end: '2026-12-30' });
		await expect.element(page.getByRole('grid')).not.toBeInTheDocument();
	});

	it('prevents selecting end < start in the calendar', async () => {
		const screen = await render(DateRangePickerDemo, {
			start: '2026-12-15',
			end: ''
		});
		await press(screen.getByRole('button', { name: 'Buka kalender' }).element());
		const day10 = document.querySelector<HTMLElement>(
			'[data-value="2026-12-10"][data-bits-day]'
		);
		// Clicking an earlier date (2026-12-10) while start is 2026-12-15 orders the range
		// as 2026-12-10..2026-12-15 so end < start is never produced by the calendar.
		expect(day10).not.toBeNull();
		await press(day10!);
		const startVal = screen.getByTestId('echo-start').element().textContent?.trim() ?? '';
		const endVal = screen.getByTestId('echo-end').element().textContent?.trim() ?? '';
		expect(startVal).toBe('2026-12-10');
		expect(endVal).toBe('2026-12-15');
		expect(endVal >= startVal).toBe(true);
	});

	it('carries start and end in two hidden inputs', async () => {
		const screen = await render(DateRangePickerDemo, {
			startName: 'date_from',
			endName: 'date_to',
			start: '2026-12-01',
			end: '2026-12-10'
		});
		const startHidden = screen.container.querySelector<HTMLInputElement>('input[name="date_from"]');
		const endHidden = screen.container.querySelector<HTMLInputElement>('input[name="date_to"]');
		expect(startHidden?.value).toBe('2026-12-01');
		expect(endHidden?.value).toBe('2026-12-10');
	});

	it('wires FormField context without aria-required on any role="group"', async () => {
		const screen = await render(DateRangePickerDemo, {
			required: true,
			fieldHint: 'Pilih rentang tanggal',
			fieldError: 'Rentang wajib diisi'
		});
		const groups = Array.from(screen.container.querySelectorAll('[role="group"]'));
		expect(groups.length).toBeGreaterThanOrEqual(2);
		for (const group of groups) {
			expect(group.hasAttribute('aria-required')).toBe(false);
		}
		const startGroup = screen.container.querySelector('[aria-label="Tanggal mulai"]')!;
		const endGroup = screen.container.querySelector('[aria-label="Tanggal akhir"]')!;
		expect(startGroup.getAttribute('aria-describedby')).toContain('report-range-hint');
		expect(startGroup.getAttribute('aria-describedby')).toContain('report-range-error');
		expect(startGroup.getAttribute('aria-invalid')).toBe('true');
		expect(endGroup.getAttribute('aria-invalid')).toBe('true');
	});
});
