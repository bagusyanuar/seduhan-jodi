/**
 * Shared looks of floating surfaces (docs/architecture/web-foundation.md section 6.3). Floating
 * surfaces are the only ones with a shadow (design-system.md section 2).
 */
export const FLOATING_SURFACE =
	'bg-surface-overlay border-line text-ink rounded-lg border shadow-lg';

/** A row inside a floating list (select option, combobox option, menu item). */
export const FLOATING_ITEM =
	'gap-cozy flex cursor-pointer items-center rounded-md px-2 py-1.5 text-sm outline-none select-none data-disabled:cursor-not-allowed data-disabled:opacity-50 data-highlighted:bg-surface-muted';

/** Attribute on the Toaster region. Clicks inside it do not count as outside a dialog. */
export const TOASTER_ATTRIBUTE = 'data-seduhan-toaster';

/** True when the event target sits inside the Toaster region. */
export function isInsideToaster(target: EventTarget | null): boolean {
	return target instanceof Element && target.closest(`[${TOASTER_ATTRIBUTE}]`) !== null;
}

/**
 * Builds an `onInteractOutside` handler that prevents a click inside the Toaster
 * region from closing a dialog or sheet underneath, then forwards to `onInteractOutside`.
 */
export function guardToasterInteractOutside(
	onInteractOutside?: (event: PointerEvent) => void
): (event: PointerEvent) => void {
	return (event) => {
		if (isInsideToaster(event.target)) event.preventDefault();
		onInteractOutside?.(event);
	};
}
