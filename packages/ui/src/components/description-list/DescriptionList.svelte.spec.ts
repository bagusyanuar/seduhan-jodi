import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import DescriptionListDemo from './DescriptionList.demo.svelte';

describe('DescriptionList', () => {
	it('renders the empty label for null, undefined, and empty string values', async () => {
		const screen = await render(DescriptionListDemo, {
			items: [
				{ label: 'Nilai Null', value: null },
				{ label: 'Nilai Undefined', value: undefined },
				{ label: 'Nilai Kosong', value: '' },
				{ label: 'Nilai Nol', value: 0 }
			]
		});

		const terms = screen.container.querySelectorAll('dt');
		const descriptions = screen.container.querySelectorAll('dd');
		expect(terms).toHaveLength(4);
		expect(descriptions[0]?.textContent?.trim()).toBe('-');
		expect(descriptions[1]?.textContent?.trim()).toBe('-');
		expect(descriptions[2]?.textContent?.trim()).toBe('-');
		expect(descriptions[3]?.textContent?.trim()).toBe('0');
	});

	it('renders content snippet instead of value and applies numeric and wrap classes', async () => {
		const screen = await render(DescriptionListDemo);
		await expect.element(screen.getByText('Disetujui')).toBeVisible();
		expect(screen.container.textContent).not.toContain('ignored-when-content-present');

		const totalDd = screen.getByText('Rp 12.500.000').element();
		expect(totalDd.classList.contains('tabular-nums')).toBe(true);
		expect(totalDd.classList.contains('break-words')).toBe(true);
	});

	it('renders items with duplicate labels without throwing', async () => {
		const screen = await render(DescriptionListDemo, {
			items: [
				{ label: 'Kontak', value: '0811-1111-1111' },
				{ label: 'Kontak', value: '0822-2222-2222' }
			]
		});
		const terms = screen.container.querySelectorAll('dt');
		expect(terms).toHaveLength(2);
		await expect.element(screen.getByText('0811-1111-1111')).toBeVisible();
		await expect.element(screen.getByText('0822-2222-2222')).toBeVisible();
	});
});
