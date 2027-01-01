import type { Switch as SwitchPrimitive } from 'bits-ui';
import type { Snippet } from 'svelte';

/**
 * Every bits-ui Switch.Root prop (aria-label, data-*, onCheckedChange, ...) except the render
 * props; `children` is the visible label on the right. A switch without a label needs `aria-label`.
 */
export type SwitchProps = Omit<SwitchPrimitive.RootProps, 'children' | 'child'> & {
	children?: Snippet;
};
