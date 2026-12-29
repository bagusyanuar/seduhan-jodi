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
 * Ring on a text field's wrapper while its input has focus. It follows the input only, so a
 * button inside the field (password toggle) shows its own ring instead of a second one.
 */
export const FIELD_FOCUS_RING =
	'has-[input:focus]:ring-2 has-[input:focus]:ring-focus-ring has-[input:focus]:ring-offset-2 has-[input:focus]:ring-offset-canvas';

export const DISABLED_STATE = 'disabled:cursor-not-allowed disabled:opacity-50';
