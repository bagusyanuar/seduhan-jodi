import type { HTMLTextareaAttributes } from 'svelte/elements';

export type TextareaProps = Omit<HTMLTextareaAttributes, 'value' | 'children'> & {
	value?: string;
	/** Sets `aria-invalid` and the danger border; defaults to the surrounding FormField's error state. */
	invalid?: boolean;
	/** Shows `<length>/<maxlength>` below the textarea when `maxlength` is set. */
	showCount?: boolean;
};
