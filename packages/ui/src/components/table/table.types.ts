import type { Snippet } from 'svelte';
import type {
	HTMLAttributes,
	HTMLTableAttributes,
	HTMLTdAttributes,
	HTMLThAttributes
} from 'svelte/elements';
import type { TableAlign } from './table.variants';

/** `class` goes to the scroll container (outer layout); other attributes go to `<table>`. */
export type TableProps = HTMLTableAttributes & { children?: Snippet };

export type TableHeaderProps = HTMLAttributes<HTMLTableSectionElement> & {
	/** Keeps the header row visible while the table's container scrolls. */
	sticky?: boolean;
	children?: Snippet;
};

export type TableBodyProps = HTMLAttributes<HTMLTableSectionElement> & { children?: Snippet };

export type TableRowProps = HTMLAttributes<HTMLTableRowElement> & { children?: Snippet };

type CellAlignment = {
	align?: TableAlign;
	/** Right-aligned `tabular-nums`, for money and quantities. */
	numeric?: boolean;
};

export type TableHeadProps = HTMLThAttributes & CellAlignment & { children?: Snippet };

export type TableCellProps = HTMLTdAttributes & CellAlignment & { children?: Snippet };
