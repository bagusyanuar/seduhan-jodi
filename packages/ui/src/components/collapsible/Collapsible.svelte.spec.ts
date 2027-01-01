import { describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import CollapsibleDemo from './Collapsible.demo.svelte';

describe('Collapsible', () => {
	it('omits content when closed and toggles aria-expanded with Enter and Space', async () => {
		const screen = await render(CollapsibleDemo);
		const trigger = screen.getByRole('button', { name: /Informasi tambahan/ });

		await expect.element(trigger).toHaveAttribute('aria-expanded', 'false');
		await expect.element(page.getByTestId('collapsible-body')).not.toBeInTheDocument();

		trigger.element().focus();
		await userEvent.keyboard('{Enter}');
		await expect.element(trigger).toHaveAttribute('aria-expanded', 'true');
		await expect.element(page.getByTestId('collapsible-body')).toBeVisible();

		await userEvent.keyboard(' ');
		await expect.element(trigger).toHaveAttribute('aria-expanded', 'false');
		await expect.element(page.getByTestId('collapsible-body')).not.toBeInTheDocument();
	});

	it('disables the trigger when disabled is true', async () => {
		const screen = await render(CollapsibleDemo, { disabled: true });
		const trigger = screen.getByRole('button', { name: /Informasi tambahan/ });
		await expect.element(trigger).toBeDisabled();
	});
});
