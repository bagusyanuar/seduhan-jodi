import type { Collapsible as CollapsiblePrimitive } from 'bits-ui';
import type { Snippet } from 'svelte';

export type CollapsibleProps = Omit<
	CollapsiblePrimitive.RootProps,
	'children' | 'child' | 'open' | 'onOpenChange'
> & {
	open?: boolean;
	onOpenChange?: (open: boolean) => void;
	title: string;
	description?: string;
	disabled?: boolean;
	children?: Snippet;
};
