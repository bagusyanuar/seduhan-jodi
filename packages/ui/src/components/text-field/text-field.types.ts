import type { Snippet } from 'svelte';
import type { HTMLInputAttributes } from 'svelte/elements';

export type TextFieldProps = Omit<HTMLInputAttributes, 'value' | 'prefix' | 'children'> & {
	value?: string | number | null;
	/** Sets `aria-invalid` and the danger border; defaults to the surrounding FormField's error state. */
	invalid?: boolean;
	prefix?: Snippet;
	suffix?: Snippet;
};
