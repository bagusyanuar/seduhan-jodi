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

/** Props of docs/architecture/web-foundation.md section 6.3. */
export type DropdownMenuProps = {
	trigger: Snippet<[{ props: TriggerProps }]>;
	items: DropdownMenuItem[];
	open?: boolean;
	align?: 'start' | 'center' | 'end';
	class?: string;
};
