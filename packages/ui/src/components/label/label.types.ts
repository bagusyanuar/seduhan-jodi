import type { Snippet } from 'svelte';
import type { HTMLAttributes } from 'svelte/elements';

export type LabelElement = 'label' | 'legend' | 'span';

export type LabelProps = Omit<HTMLAttributes<HTMLElement>, 'children'> & {
	for?: string;
	id?: string;
	required?: boolean;
	as?: LabelElement;
	children?: Snippet;
};
