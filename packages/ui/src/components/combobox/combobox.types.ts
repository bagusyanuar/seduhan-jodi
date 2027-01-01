import type { HTMLInputAttributes } from 'svelte/elements';
import type { SelectItem } from '../select/select.types';

/**
 * Props of docs/architecture/web-foundation.md section 6.3, for `/lookup` endpoints. Other
 * attributes (`aria-label`, `data-*`, ...) go to the text input.
 */
export type ComboboxProps = Omit<HTMLInputAttributes, 'value' | 'children' | 'type'> & {
	/** Selected item value; empty string when nothing is selected. */
	value?: string;
	items: SelectItem[];
	/** What the user typed. Bind it to search the server; the caller debounces. */
	inputValue?: string;
	isLoading?: boolean;
	/** When true, skips local label filtering and renders all `items` from the caller. */
	serverSearch?: boolean;
	hasMore?: boolean;
	isLoadingMore?: boolean;
	onLoadMore?: () => void;
	errorMessage?: string;
	onRetry?: () => void;
	onOpenChange?: (open: boolean) => void;
	placeholder?: string;
	invalid?: boolean;
	disabled?: boolean;
	required?: boolean;
	/** Shows a button that empties the selection, also on a required field. */
	clearable?: boolean;
	id?: string;
	/** Name of the hidden input that carries the value in a form. */
	name?: string;
	onValueChange?: (value: string) => void;
	labels?: {
		empty?: string;
		loading?: string;
		loadingMore?: string;
		retry?: string;
		toggle?: string;
		clear?: string;
	};
};
