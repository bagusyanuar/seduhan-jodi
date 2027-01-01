/** Updates the splash screen status text; no-op after the splash is removed. */
export function setSplashStatus(text: string): void {
	if (typeof document === 'undefined') return;
	const status = document.querySelector('#splash [data-status]');
	if (status) {
		status.textContent = text;
	}
}

/** Removes the initial splash screen from the DOM; safe to call multiple times. */
export function removeSplash(): void {
	if (typeof document === 'undefined') return;
	document.getElementById('splash')?.remove();
}
