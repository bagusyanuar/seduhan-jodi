import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import HelperTextDemo from './HelperText.demo.svelte';

describe('HelperText', () => {
	it('renders muted hint text', async () => {
		const screen = await render(HelperTextDemo, {
			id: 'code-hint',
			text: 'Maksimal 20 karakter'
		});
		const hint = screen.container.querySelector('#code-hint');
		expect(hint?.tagName).toBe('P');
		expect(hint?.textContent).toContain('Maksimal 20 karakter');
	});

	it('renders nothing for danger when messages are empty', async () => {
		const emptyArray = await render(HelperTextDemo, {
			id: 'err-1',
			tone: 'danger',
			messages: []
		});
		expect(emptyArray.container.querySelector('#err-1')).toBeNull();

		const emptyString = await render(HelperTextDemo, {
			id: 'err-2',
			tone: 'danger',
			messages: ''
		});
		expect(emptyString.container.querySelector('#err-2')).toBeNull();
	});

	it('renders one paragraph per non-empty message with role="alert" by default', async () => {
		const screen = await render(HelperTextDemo, {
			id: 'err-multi',
			tone: 'danger',
			messages: ['Wajib diisi', '', 'Minimal 3 karakter']
		});
		const alert = screen.getByRole('alert');
		await expect.element(alert).toHaveAttribute('id', 'err-multi');
		const paragraphs = alert.element().querySelectorAll('p');
		expect(paragraphs).toHaveLength(2);
		expect(paragraphs[0]?.textContent).toBe('Wajib diisi');
		expect(paragraphs[1]?.textContent).toBe('Minimal 3 karakter');
	});

	it('omits role="alert" when live is false', async () => {
		const screen = await render(HelperTextDemo, {
			id: 'err-quiet',
			tone: 'danger',
			live: false,
			messages: 'Jumlah tidak valid'
		});
		const container = screen.container.querySelector('#err-quiet');
		expect(container).not.toBeNull();
		expect(container?.getAttribute('role')).toBeNull();
		expect(container?.textContent).toContain('Jumlah tidak valid');
	});
});
