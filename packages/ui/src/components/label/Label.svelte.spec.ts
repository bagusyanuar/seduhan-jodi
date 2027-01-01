import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import LabelDemo from './Label.demo.svelte';

describe('Label', () => {
	it('renders a label element by default with optional required mark hidden from screen readers', async () => {
		const screen = await render(LabelDemo, { for: 'item-name', required: true });
		const label = screen.container.querySelector('label');
		expect(label).not.toBeNull();
		expect(label?.getAttribute('for')).toBe('item-name');
		const mark = screen.getByText('*');
		await expect.element(mark).toBeVisible();
		await expect.element(mark).toHaveAttribute('aria-hidden', 'true');
	});

	it('renders a legend inside a fieldset when as="legend"', async () => {
		const screen = await render(LabelDemo, {
			as: 'legend',
			inFieldset: true,
			text: 'Hak akses'
		});
		const legend = screen.container.querySelector('fieldset > legend');
		expect(legend).not.toBeNull();
		expect(legend?.textContent?.trim()).toBe('Hak akses');
	});

	it('renders a span with id when as="span"', async () => {
		const screen = await render(LabelDemo, {
			as: 'span',
			id: 'range-label',
			text: 'Rentang harga'
		});
		const span = screen.container.querySelector('span#range-label');
		expect(span).not.toBeNull();
		expect(span?.textContent?.trim()).toBe('Rentang harga');
	});
});
