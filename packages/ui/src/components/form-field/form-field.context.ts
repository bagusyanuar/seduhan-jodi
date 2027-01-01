import { getContext, setContext } from 'svelte';

/**
 * What a FormField tells the control inside it, so the control can wire
 * `aria-describedby`, `aria-invalid`, and `aria-required` without the caller repeating them.
 * Properties are getters, so they stay reactive.
 */
export interface FormFieldContext {
	readonly id: string;
	readonly labelId: string;
	readonly describedBy: string | undefined;
	readonly invalid: boolean;
	readonly required: boolean;
}

const KEY = Symbol('seduhan-form-field');

export function setFormFieldContext(context: FormFieldContext): void {
	setContext(KEY, context);
}

/** The surrounding FormField, or undefined when the control is used on its own. */
export function getFormFieldContext(): FormFieldContext | undefined {
	return getContext<FormFieldContext | undefined>(KEY);
}

/** Joins id lists for `aria-describedby`, dropping empty parts. */
export function joinIds(...ids: (string | null | undefined)[]): string | undefined {
	const joined = ids
		.flatMap((value) => (value ? value.split(/\s+/) : []))
		.filter(Boolean)
		.join(' ');
	return joined === '' ? undefined : joined;
}
