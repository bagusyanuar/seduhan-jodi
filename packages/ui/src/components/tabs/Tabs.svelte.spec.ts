import { describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import TabsDemo from './Tabs.demo.svelte';

describe('Tabs', () => {
	it('mounts only the active panel and links aria-labelledby to its tab', async () => {
		await render(TabsDemo);
		const panels = page.getByRole('tabpanel').all();
		expect(panels).toHaveLength(1);

		const activeTab = page.getByRole('tab', { name: 'Ringkasan' }).element();
		const panel = panels[0]?.element();
		expect(panel?.getAttribute('aria-labelledby')).toBe(activeTab.id);
		await expect
			.element(page.getByTestId('tab-panel-content'))
			.toHaveTextContent('Konten untuk tab: ringkasan');
	});

	it('selects the next tab on ArrowRight and skips disabled tabs', async () => {
		await render(TabsDemo);
		const firstTab = page.getByRole('tab', { name: 'Ringkasan' });
		await firstTab.click();

		await userEvent.keyboard('{ArrowRight}');
		await expect
			.element(page.getByTestId('tab-panel-content'))
			.toHaveTextContent('Konten untuk tab: penerimaan');
		expect(page.getByRole('tabpanel').all()).toHaveLength(1);

		// Next tab is "Arsip" (disabled), so ArrowRight must skip to "Riwayat".
		await userEvent.keyboard('{ArrowRight}');
		await expect
			.element(page.getByTestId('tab-panel-content'))
			.toHaveTextContent('Konten untuk tab: riwayat');
		const riwayatTab = page.getByRole('tab', { name: /Riwayat/ }).element();
		expect(page.getByRole('tabpanel').element().getAttribute('aria-labelledby')).toBe(
			riwayatTab.id
		);
	});

	it('renders a visible focus ring class on the tabpanel', async () => {
		await render(TabsDemo);
		const panel = page.getByRole('tabpanel');
		await expect.element(panel).toHaveClass('focus-visible:ring-2');
	});

	it('falls back to the first enabled tab when value is not in items', async () => {
		await render(TabsDemo, { value: 'tidak-ada' });
		const firstTab = page.getByRole('tab', { name: 'Ringkasan' });
		await expect.element(firstTab).toHaveAttribute('tabindex', '0');
		await expect
			.element(page.getByTestId('tab-panel-content'))
			.toHaveTextContent('Konten untuk tab: ringkasan');
	});

	it('keeps bits-ui in sync when onValueChange reverts value', async () => {
		await render(TabsDemo, { rejectChange: true });
		const firstTab = page.getByRole('tab', { name: 'Ringkasan' });
		const secondTab = page.getByRole('tab', { name: /Penerimaan/ });

		await secondTab.click();
		await expect.element(firstTab).toHaveAttribute('aria-selected', 'true');
		await expect.element(secondTab).toHaveAttribute('aria-selected', 'false');
		await expect
			.element(page.getByTestId('tab-panel-content'))
			.toHaveTextContent('Konten untuk tab: ringkasan');
	});
});
