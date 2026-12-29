/**
 * Class lists every interactive element shares (docs/architecture/web-foundation.md section 6.1).
 * Kept in one place so the focus ring and the disabled look never drift between components.
 */
export const FOCUS_RING =
	'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-focus-ring focus-visible:ring-offset-2 focus-visible:ring-offset-canvas';

/** The same ring for a wrapper whose inner control has focus (text inputs). */
export const FOCUS_WITHIN_RING =
	'focus-within:ring-2 focus-within:ring-focus-ring focus-within:ring-offset-2 focus-within:ring-offset-canvas';

export const DISABLED_STATE = 'disabled:cursor-not-allowed disabled:opacity-50';
