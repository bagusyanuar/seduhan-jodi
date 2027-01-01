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
		const day10 = document.querySelector<HTMLElement>('[data-value="2026-12-10"][data-bits-day]');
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
		const startGroup = screen.getByRole('group', { name: 'Tanggal mulai' });
		const endGroup = screen.getByRole('group', { name: 'Tanggal akhir' });
		await expect.element(startGroup).toBeVisible();
		await expect.element(endGroup).toBeVisible();
		expect(startGroup.element().getAttribute('aria-describedby')).toContain('report-range-hint');
		expect(startGroup.element().getAttribute('aria-describedby')).toContain('report-range-error');
		expect(startGroup.element().getAttribute('aria-invalid')).toBe('true');
		expect(endGroup.element().getAttribute('aria-invalid')).toBe('true');
	});

	it('clears both start and end when clear button is clicked while the calendar is open', async () => {
		const onValueChange = vi.fn();
		const screen = await render(DateRangePickerDemo, {
			start: '2026-12-10',
			end: '2026-12-20',
			onValueChange
		});
		await press(screen.getByRole('button', { name: 'Buka kalender' }).element());
		await expect.element(page.getByRole('grid').first()).toBeVisible();
		await screen.getByRole('button', { name: 'Hapus tanggal' }).click();
		await expect.element(screen.getByTestId('echo-start')).toHaveTextContent('kosong');
		await expect.element(screen.getByTestId('echo-end')).toHaveTextContent('kosong');
		expect(onValueChange).toHaveBeenLastCalledWith({ start: '', end: '' });
		const startGroup = screen.getByRole('group', { name: 'Tanggal mulai' }).element();
		const firstSeg = startGroup.querySelector<HTMLElement>('[data-segment="day"]')!;
		await expect.element(firstSeg).toHaveFocus();
	});

	it('clears start segment display when start is emptied externally while end remains set', async () => {
		const screen = await render(DateRangePickerDemo, {
			start: '2026-12-10',
			end: '2026-12-20'
		});
		await screen.rerender({ start: '', end: '2026-12-20' });
		const startGroup = screen.getByRole('group', { name: 'Tanggal mulai' }).element();
		const endGroup = screen.getByRole('group', { name: 'Tanggal akhir' }).element();
		expect(startGroup.querySelector('[data-segment="day"]')?.textContent?.trim()).toBe('hh');
		expect(endGroup.querySelector('[data-segment="day"]')?.textContent?.trim()).toBe('20');
	});

	it('updates display when a preset sets empty start and non-empty end', async () => {
		const presets = [{ label: 'Sampai 25 Des', start: '', end: '2026-12-25' }];
		const screen = await render(DateRangePickerDemo, {
			start: '2026-12-10',
			end: '2026-12-20',
			presets
		});
		await press(screen.getByRole('button', { name: 'Buka kalender' }).element());
		await press(page.getByRole('button', { name: 'Sampai 25 Des' }).element());
		await expect.element(screen.getByTestId('echo-start')).toHaveTextContent('kosong');
		await expect.element(screen.getByTestId('echo-end')).toHaveTextContent('2026-12-25');
		const startGroup = screen.getByRole('group', { name: 'Tanggal mulai' }).element();
		const endGroup = screen.getByRole('group', { name: 'Tanggal akhir' }).element();
		expect(startGroup.querySelector('[data-segment="day"]')?.textContent?.trim()).toBe('hh');
		expect(endGroup.querySelector('[data-segment="day"]')?.textContent?.trim()).toBe('25');
		await expect.element(screen.getByRole('button', { name: 'Buka kalender' })).toHaveFocus();
	});

	it('exposes accessible group name from aria-label outside FormField', async () => {
		const screen = await render(DateRangePickerDemo);
		await expect.element(screen.getByRole('group', { name: 'Periode Laporan' })).toBeVisible();
	});
});
