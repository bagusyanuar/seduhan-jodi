import { afterEach, describe, expect, it } from 'vitest';
import { removeSplash, setSplashStatus } from './splash';

function mountSplash(): void {
	const splash = document.createElement('div');
	splash.id = 'splash';
	splash.setAttribute('role', 'status');

	const status = document.createElement('p');
	status.setAttribute('data-status', '');
	status.textContent = 'Memuat aplikasi...';

	splash.appendChild(status);
	document.body.appendChild(splash);
}

describe('splash', () => {
	afterEach(() => {
		document.getElementById('splash')?.remove();
	});

	it('updates the status text while the splash is present', () => {
		mountSplash();

		setSplashStatus('Memeriksa akun...');

		expect(document.querySelector('#splash [data-status]')?.textContent).toBe('Memeriksa akun...');
	});

	it('removes the splash element from the DOM', () => {
		mountSplash();

		removeSplash();

		expect(document.getElementById('splash')).toBeNull();
	});

	it('is a safe no-op when the splash is already gone', () => {
		expect(() => {
			setSplashStatus('Memeriksa akun...');
			removeSplash();
		}).not.toThrow();
		expect(document.getElementById('splash')).toBeNull();
	});
});
