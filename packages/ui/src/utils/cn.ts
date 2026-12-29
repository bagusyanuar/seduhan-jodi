import { clsx, type ClassValue } from 'clsx';
import { extendTailwindMerge } from 'tailwind-merge';

/**
 * Density tokens of the theme. Without them tailwind-merge does not know that
 * `p-surface` and `p-4` conflict, and a caller override would lose.
 * Add every new spacing token here (docs/architecture/web-foundation.md section 6.1).
 */
const SPACING_TOKENS = ['tight', 'cozy', 'loose', 'control-x', 'control-y', 'compact', 'surface'];

const twMerge = extendTailwindMerge({
	extend: { theme: { spacing: SPACING_TOKENS } }
});

/** Joins class values and resolves Tailwind conflicts, the last class winning. */
export function cn(...inputs: ClassValue[]): string {
	return twMerge(clsx(inputs));
}
