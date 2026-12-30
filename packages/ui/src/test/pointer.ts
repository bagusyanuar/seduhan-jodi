/**
 * Presses and releases the pointer on an element by dispatching events directly, with the
 * pause of a real click between pointerdown and click. Client tests
 * run without the theme CSS, so `pointer-events-auto` and the overlay's size do not apply and a
 * real click cannot reach the element.
 */
export async function press(element: Element): Promise<void> {
	const init = { bubbles: true, cancelable: true, composed: true, pointerType: 'mouse' };
	element.dispatchEvent(new PointerEvent('pointerdown', init));
	// bits-ui handles an outside pointerdown after a 10 ms debounce, then waits for the click.
	await new Promise((resolve) => setTimeout(resolve, 50));
	element.dispatchEvent(new PointerEvent('pointerup', init));
	element.dispatchEvent(new MouseEvent('click', init));
}

/** The dialog overlay rendered by bits-ui. */
export function overlay(): Element {
	const element = document.querySelector('[data-dialog-overlay]');
	if (!element) throw new Error('no dialog overlay');
	return element;
}
