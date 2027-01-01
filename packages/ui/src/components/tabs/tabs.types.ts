import type { Tabs as TabsPrimitive } from 'bits-ui';
import type { Snippet } from 'svelte';

export interface TabsItem {
	value: string;
	label: string;
	disabled?: boolean;
	count?: number;
}

export type TabsProps = Omit<
	TabsPrimitive.RootProps,
	'children' | 'child' | 'value' | 'onValueChange' | 'activationMode'
> & {
	value: string;
	items: TabsItem[];
	children: Snippet<[value: string]>;
	onValueChange?: (value: string) => void;
	labels?: { list?: string };
};
