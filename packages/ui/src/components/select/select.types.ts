import type { HTMLButtonAttributes } from 'svelte/elements';

export interface SelectItem {
	value: string;
	label: string;
	disabled?: boolean;
}

/**
 * Props of docs/architecture/web-foundation.md section 6.3, for short static choices. Other
 * attributes (`aria-label`, `data-*`, ...) go to the trigger button.
 */
export type SelectProps = Omit<HTMLButtonAttributes, 'value' | 'children' | 'type'> & {
	/** Selected item value; empty string when nothing is selected. */
	value?: string;
	items: SelectItem[];
	placeholder?: string;
	/** Sets `aria-invalid` and the danger border; defaults to the surrounding FormField's error state. */
	invalid?: boolean;
	disabled?: boolean;
	required?: boolean;
	id?: string;
	/** Name of the hidden input that carries the value in a form. */
	name?: string;
	onValueChange?: (value: string) => void;
	labels?: { placeholder?: string };
};
