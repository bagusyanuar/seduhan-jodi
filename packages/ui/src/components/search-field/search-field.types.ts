import type { HTMLInputAttributes } from 'svelte/elements';

export interface SearchFieldLabels {
	label?: string;
	clear?: string;
}

export type SearchFieldProps = Omit<
	HTMLInputAttributes,
	'value' | 'type' | 'prefix' | 'suffix' | 'children'
> & {
	value?: string;
	debounceMs?: number;
	onDebouncedChange?: (value: string) => void;
	labels?: SearchFieldLabels;
};
