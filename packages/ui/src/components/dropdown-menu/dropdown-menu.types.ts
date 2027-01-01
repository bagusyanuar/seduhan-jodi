import type { DropdownMenu as DropdownMenuPrimitive } from 'bits-ui';
import type { Snippet } from 'svelte';

export interface DropdownMenuItem {
	label: string;
	onSelect: () => void;
	tone?: 'default' | 'danger';
	disabled?: boolean;
	icon?: Snippet;
}

/**
 * Props the trigger snippet spreads on its own focusable element (usually a `Button`), so the
 * menu wires ARIA and keyboard handling without wrapping it in a second button.
 */
export type TriggerProps = Record<string, unknown>;

/**
 * Props of docs/architecture/web-foundation.md section 6.3. `class` and other bits-ui
 * DropdownMenu.Content props (`side`, `data-*`, ...) pass through to the menu panel.
 */
export type DropdownMenuProps = Omit<DropdownMenuPrimitive.ContentProps, 'children' | 'child'> & {
	trigger: Snippet<[{ props: TriggerProps }]>;
	items: DropdownMenuItem[];
	/** Read-only content above the items (who is signed in, for example). Not focusable. */
	header?: Snippet;
	open?: boolean;
	align?: 'start' | 'center' | 'end';
};
