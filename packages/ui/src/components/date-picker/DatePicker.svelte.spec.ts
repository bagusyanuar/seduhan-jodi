import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { press } from '../../test/pointer';
import DatePickerDemo from './DatePicker.demo.svelte';

describe('DatePicker', () => {
	it('renders segments in id-ID day, month, year order', async () => {
		const screen = await render(DatePickerDemo, { value: '2026-12-30' });
		const segments = Array.from(
			screen.container.querySelectorAll(
				'[data-segment]:not([data-segment="literal"]):not([data-segment="trigger"])'
			)
		).map((el) => el.getAttribute('data-segment'));
		expect(segments).toEqual(['day', 'month', 'year']);
	});

	it('opens calendar with Monday ("Sen") as the first weekday header', async () => {
		const screen = await render(DatePickerDemo, { value: '2026-12-15' });
		await press(screen.getByRole('button', { name: 'Buka kalender' }).element());
		await expect.element(page.getByRole('grid')).toBeVisible();
		const headers = Array.from(document.querySelectorAll('th'));
		expect(headers[0]?.textContent?.trim()).toBe('Sen');
		expect(headers).toHaveLength(7);
	});

	it('selects a calendar day, writes value, and closes the popover', async () => {
		const onValueChange = vi.fn();
		const screen = await render(DatePickerDemo, {
			value: '2026-12-10',
			onValueChange
		});
		await press(screen.getByRole('button', { name: 'Buka kalender' }).element());
		const day20 = page.getByRole('button', { name: /20.*Desember.*2026/i });
		await expect.element(day20).toBeVisible();
		await press(day20.element());
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('2026-12-20');
		expect(onValueChange).toHaveBeenCalledWith('2026-12-20');
		await expect.element(page.getByRole('grid')).not.toBeInTheDocument();
	});

	it('keeps out-of-range typed date in value and marks group aria-invalid', async () => {
		const screen = await render(DatePickerDemo, {
			min: '2026-12-05',
			max: '2026-12-20'
		});
		const daySeg = screen.container.querySelector<HTMLElement>('[data-segment="day"]')!;
		daySeg.focus();
		await userEvent.keyboard('25');
		await userEvent.keyboard('12');
		await userEvent.keyboard('2026');
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('2026-12-25');
		const group = screen.container.querySelector('[role="group"]')!;
		expect(group.getAttribute('aria-invalid')).toBe('true');
	});

	it('clears value on clear button click and returns focus to the first segment', async () => {
		const onValueChange = vi.fn();
		const screen = await render(DatePickerDemo, {
			value: '2026-12-15',
			onValueChange
		});
		await press(screen.getByRole('button', { name: 'Hapus tanggal' }).element());
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('kosong');
		expect(onValueChange).toHaveBeenCalledWith('');
		const firstSeg = screen.container.querySelector<HTMLElement>(
			'[data-segment]:not([data-segment="literal"])'
		)!;
		await expect.element(firstSeg).toHaveFocus();
	});

	it('clears value when clear button is clicked while the calendar is open', async () => {
		const onValueChange = vi.fn();
		const screen = await render(DatePickerDemo, {
			value: '2026-12-15',
			onValueChange
		});
		await press(screen.getByRole('button', { name: 'Buka kalender' }).element());
		await expect.element(page.getByRole('grid')).toBeVisible();
		await screen.getByRole('button', { name: 'Hapus tanggal' }).click();
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('kosong');
		expect(onValueChange).toHaveBeenLastCalledWith('');
		const firstSeg = screen.container.querySelector<HTMLElement>('[data-segment="day"]')!;
		await expect.element(firstSeg).toHaveFocus();
	});

	it('exposes accessible group name from aria-label outside FormField', async () => {
		const screen = await render(DatePickerDemo);
		await expect.element(screen.getByRole('group', { name: 'Tanggal PO' })).toBeVisible();
	});

	it('keeps selected value when clicking the same date in calendar if required', async () => {
		const screen = await render(DatePickerDemo, {
			value: '2026-12-15',
			required: true
		});
		await press(screen.getByRole('button', { name: 'Buka kalender' }).element());
		const day15 = page.getByRole('button', { name: /15.*Desember.*2026/i });
		await expect.element(day15).toBeVisible();
		await press(day15.element());
		await expect.element(screen.getByTestId('echo')).toHaveTextContent('2026-12-15');
	});

	it('hides clear button when required, disabled, or readonly', async () => {
		const req = await render(DatePickerDemo, { value: '2026-12-15', required: true });
		expect(req.getByRole('button', { name: 'Hapus tanggal' }).elements()).toHaveLength(0);
		await req.unmount();

		const dis = await render(DatePickerDemo, { value: '2026-12-15', disabled: true });
		expect(dis.getByRole('button', { name: 'Hapus tanggal' }).elements()).toHaveLength(0);
		await dis.unmount();

		const ro = await render(DatePickerDemo, { value: '2026-12-15', readonly: true });
		expect(ro.getByRole('button', { name: 'Hapus tanggal' }).elements()).toHaveLength(0);
	});

	it('carries value in hidden input when name is set', async () => {
		const screen = await render(DatePickerDemo, { name: 'po_date', value: '2026-12-15' });
		const hidden = screen.container.querySelector<HTMLInputElement>('input[name="po_date"]');
		expect(hidden?.value).toBe('2026-12-15');
	});

	it('wires aria-labelledby, aria-describedby, and aria-invalid from FormField without aria-required on group', async () => {
		const screen = await render(DatePickerDemo, {
			required: true,
			fieldHint: 'Format tanggal lokal',
			fieldError: 'Tanggal wajib diisi'
		});
		const group = screen.container.querySelector('[role="group"]')!;
		const label = screen.container.querySelector('#po-date-label')!;
		expect(group.getAttribute('aria-labelledby')).toBe(label.id);
		expect(group.getAttribute('aria-describedby')).toContain('po-date-hint');
		expect(group.getAttribute('aria-describedby')).toContain('po-date-error');
		expect(group.getAttribute('aria-invalid')).toBe('true');
		expect(group.hasAttribute('aria-required')).toBe(false);
	});
});
