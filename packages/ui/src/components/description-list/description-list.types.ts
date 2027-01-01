import type { Snippet } from 'svelte';
import type { HTMLAttributes } from 'svelte/elements';

export type DescriptionListColumns = 1 | 2 | 3;
export type DescriptionListSpan = 1 | 2 | 3;

export interface DescriptionListItem {
	label: string;
	value?: string | number | null;
	content?: Snippet;
	numeric?: boolean;
	span?: DescriptionListSpan;
}

export type DescriptionListProps = Omit<HTMLAttributes<HTMLDListElement>, 'children'> & {
	items: DescriptionListItem[];
	columns?: DescriptionListColumns;
	labels?: { empty?: string };
};
