import type { Checkbox as CheckboxPrimitive } from 'bits-ui';
import type { Snippet } from 'svelte';

/**
 * Every bits-ui Checkbox.Root prop (aria-label, data-*, onblur, form, ...) except the render
 * props; `children` is the visible label instead. A checkbox without a label (row selection)
 * needs `aria-label`.
 */
export type CheckboxProps = Omit<CheckboxPrimitive.RootProps, 'children' | 'child'> & {
	children?: Snippet;
};
