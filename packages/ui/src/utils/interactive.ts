/**
 * Class lists every interactive element shares (docs/architecture/web-foundation.md section 6.1).
 * Kept in one place so the focus ring and the disabled look never drift between components.
 */
export const FOCUS_RING =
	'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-focus-ring focus-visible:ring-offset-2 focus-visible:ring-offset-canvas';

/** Ring for a small control inside a field (no offset, so it stays inside the field). */
export const INSET_FOCUS_RING =
	'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-focus-ring';

/**
 * Focus and invalid border/glow classes for a form field wrapper around an `<input>`.
 * Follows the input only, so a button inside the field (password toggle, search clear)
 * shows its own `INSET_FOCUS_RING` instead of a second ring on the wrapper.
 */
export const FIELD_FOCUS_RING =
	'has-[input:focus]:border-focus-ring has-[input:focus]:ring-3 has-[input:focus]:ring-focus-ring/25';

export const FIELD_INVALID =
	'border-danger-line has-[input:focus]:border-danger-solid has-[input:focus]:ring-danger-solid/25';

/**
 * Focus and invalid border/glow classes for a segmented date field wrapper (`[data-segment]`).
 * Same values as `FIELD_FOCUS_RING`, so buttons inside the field (clear, calendar trigger)
 * show their own `INSET_FOCUS_RING` instead of a second ring on the wrapper.
 */
export const SEGMENT_FIELD_FOCUS_RING =
	'has-[[data-segment]:focus]:border-focus-ring has-[[data-segment]:focus]:ring-3 has-[[data-segment]:focus]:ring-focus-ring/25';

export const SEGMENT_FIELD_INVALID =
	'border-danger-line has-[[data-segment]:focus]:border-danger-solid has-[[data-segment]:focus]:ring-danger-solid/25';

/** Focus and invalid border/glow classes for a standalone form control (Textarea, Select). */
export const CONTROL_FIELD_FOCUS_RING =
	'focus-visible:outline-none focus-visible:border-focus-ring focus-visible:ring-3 focus-visible:ring-focus-ring/25';

export const CONTROL_FIELD_INVALID =
	'border-danger-line focus-visible:border-danger-solid focus-visible:ring-danger-solid/25';

export const DISABLED_STATE = 'disabled:cursor-not-allowed disabled:opacity-50';
