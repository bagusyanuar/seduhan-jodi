import type { SelectItem } from '../select/select.types';

/**
 * Items whose label contains the query, ignoring case and surrounding spaces. For server search
 * the caller replaces `items` with results that already match, so this filter changes nothing.
 */
export function filterComboboxItems<T extends SelectItem>(items: readonly T[], query: string): T[] {
	const needle = query.trim().toLocaleLowerCase('id-ID');
	if (needle === '') return [...items];
	return items.filter((item) => item.label.toLocaleLowerCase('id-ID').includes(needle));
}
