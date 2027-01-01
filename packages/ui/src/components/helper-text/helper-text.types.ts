import type { Snippet } from 'svelte';
import type { HTMLAttributes } from 'svelte/elements';

export type HelperTextTone = 'muted' | 'danger';

export type HelperTextProps = Omit<HTMLAttributes<HTMLElement>, 'id' | 'children'> & {
	id: string;
	tone?: HelperTextTone;
	/** Sets `role="alert"` when `tone="danger"`. Set `false` for per-cell row errors. */
	live?: boolean;
	messages?: string | string[];
	children?: Snippet;
};
